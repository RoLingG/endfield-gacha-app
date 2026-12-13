<script setup lang="ts">
import { ref, onMounted, onBeforeUnmount } from 'vue';
import { useAppStore } from '@/stores/app';
import { useMetadataStore } from '@/stores/metadata';
import { useEndFieldStore } from '@/stores/endfield';
import { useKeyboard } from '@/composables/useKeyboard';
import { wailsApi } from '@/services/wails';
import { UPDATE_CHECK_DELAY } from '@/utils/constants';
import { t } from '@/i18n';
import type { EndFieldTab } from '@/types/endfield';

import TitleBar from '@/components/common/TitleBar.vue';
import StatusFooter from '@/components/common/StatusFooter.vue';
import LoadingOverlay from '@/components/common/LoadingOverlay.vue';
import EfDialog from '@/components/common/EfDialog.vue';
import EfSnackbar from '@/components/common/EfSnackbar.vue';
import AuthCard from '@/components/endfield/AuthCard.vue';
import ExportCardModal from '@/components/endfield/ExportCardModal.vue';
import ArchiveSwitcherModal from '@/components/endfield/ArchiveSwitcherModal.vue';
import EndFieldView from '@/views/EndFieldView.vue';

const appStore = useAppStore();
const metaStore = useMetadataStore();
const efStore = useEndFieldStore();

const authCardRef = ref<InstanceType<typeof AuthCard> | null>(null);
const endfieldViewRef = ref<InstanceType<typeof EndFieldView> | null>(null);
let offFetchProgress: (() => void) | null = null;
let updateTimer: number | null = null;

useKeyboard({
  onReload: () => {
    wailsApi.offEvent('fetch-progress');
    appStore.closeDialog(false);
    appStore.closeExportCard();
    appStore.closeArchiveSwitcher();
    appStore.isFetching = false;
    void wailsApi.reloadFrontend();
  },
  onCycleTab: () => {
    const tabs: EndFieldTab[] = ['char', 'weapon', 'all', 'stats'];
    const idx = tabs.indexOf(efStore.visualTab);
    efStore.switchTab(tabs[(idx + 1) % tabs.length]);
  },
  onPrevPage: () => {
    endfieldViewRef.value?.changeHistoryPage(-1);
  },
  onNextPage: () => {
    endfieldViewRef.value?.changeHistoryPage(1);
  },
  onEscape: () => {
    if (appStore.activeDialog) {
      appStore.closeDialog(false);
      return;
    }
    if (appStore.exportCardOpen) {
      appStore.closeExportCard();
      return;
    }
    if (appStore.archiveSwitcherOpen) {
      appStore.closeArchiveSwitcher();
      return;
    }
    if (!appStore.appLoaded) {
      authCardRef.value?.goBack();
      return;
    }
    endfieldViewRef.value?.closePoolMenu();
  },
  isAppLoaded: () => appStore.appLoaded,
  isModalOpen: () =>
    Boolean(appStore.activeDialog || appStore.exportCardOpen || appStore.archiveSwitcherOpen),
});

onMounted(() => {
  document.title = t('app.title');
  appStore.initTheme();
  void metaStore.loadIndex();

  // 先注销旧监听再订阅，防止前端热重载后重复绑定 Wails IPC 事件
  wailsApi.offEvent('fetch-progress');
  offFetchProgress = wailsApi.onEvent('fetch-progress', (message: unknown) => {
    if (typeof message === 'string') {
      appStore.updateLoadingText(undefined, message);
    }
  });

  // 启动后延迟静默检查应用更新，避免阻塞首屏初始化
  updateTimer = window.setTimeout(() => {
    void appStore.checkAppUpdate(true);
  }, UPDATE_CHECK_DELAY);
});

onBeforeUnmount(() => {
  if (offFetchProgress) offFetchProgress();
  if (updateTimer !== null) window.clearTimeout(updateTimer);
});
</script>

<template>
  <TitleBar />

  <AuthCard v-if="!appStore.appLoaded" ref="authCardRef" />
  <EndFieldView v-else ref="endfieldViewRef" />

  <LoadingOverlay />
  <StatusFooter />
  <ExportCardModal />
  <ArchiveSwitcherModal />
  <EfDialog />
  <EfSnackbar />
</template>
