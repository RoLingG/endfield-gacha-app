<script setup lang="ts">
import { computed } from 'vue';
import { useAppStore } from '@/stores/app';
import { useMetadataStore } from '@/stores/metadata';
import { useEndFieldStore } from '@/stores/endfield';
import { wailsApi } from '@/services/wails';
import { t } from '@/i18n';
import { SNACKBAR_AUTO_CLOSE } from '@/utils/constants';
import GameSwitcher from './GameSwitcher.vue';

const appStore = useAppStore();
const metaStore = useMetadataStore();
const efStore = useEndFieldStore();

const canOperateData = computed(() => appStore.appLoaded && !appStore.isFetching);

const themeBtnText = computed(() =>
  appStore.theme === 'day' ? t('menu.modeDay') : t('menu.modeNight'),
);

const syncMetaText = computed(() => {
  if (!metaStore.isSyncing) return t('menu.syncMeta');
  const { done, total } = metaStore.syncProgress;
  if (total > 0) {
    return t('menu.syncingMeta', { done, total });
  }
  return '[ SYNCING... ]';
});

async function handleReload(): Promise<void> {
  wailsApi.offEvent('fetch-progress');
  appStore.closeDialog(false);
  appStore.closeExportCard();
  appStore.closeArchiveSwitcher();
  appStore.isFetching = false;
  await wailsApi.reloadFrontend();
}

async function handleOpenFolder(): Promise<void> {
  await wailsApi.openDataFolder();
}

function handleOpenArchives(): void {
  appStore.openArchiveSwitcher();
}

async function handleExport(): Promise<void> {
  try {
    let result: string;
    if (efStore.tempExportData) {
      result = await wailsApi.exportDataDirect(
        efStore.tempExportData.jsonData,
        efStore.tempExportData.type,
      );
    } else if (efStore.currentServerType) {
      result = await wailsApi.exportData(efStore.currentUid, efStore.currentServerType);
    } else {
      appStore.showSnackbar({
        message: t('snackbar.loadDataFirst'),
        type: 'warning',
      });
      return;
    }

    if (result === 'success') {
      appStore.showSnackbar({
        message: t('snackbar.exportSuccess'),
        type: 'success',
      });
    }
  } catch (err) {
    console.error(err);
    appStore.showSnackbar({
      message: t('snackbar.exportFailed') + String(err),
      type: 'error',
      autoCloseDelay: SNACKBAR_AUTO_CLOSE,
    });
  }
}

function handleExportCard(): void {
  if (!appStore.appLoaded || !efStore.hasActiveData) {
    appStore.showSnackbar({
      message: t('snackbar.loadDataFirst'),
      type: 'warning',
    });
    return;
  }
  appStore.openExportCard();
}

async function handleCancelFetch(): Promise<void> {
  if (!appStore.isFetching) return;
  const ok = await appStore.confirmDialog({
    headline: t('dialog.confirmCancellation'),
    description: t('dialog.cancelFetchDesc'),
    cancelText: t('dialog.cancel'),
    confirmText: t('dialog.confirm'),
  });
  if (!ok) return;
  try {
    await wailsApi.cancelCurrentOperation();
    appStore.showSnackbar({
      message: t('snackbar.operationCancelled'),
      type: 'warning',
    });
  } catch (err) {
    console.error(err);
    appStore.showSnackbar({
      message: t('snackbar.cancelFailed') + String(err),
      type: 'error',
      autoCloseDelay: SNACKBAR_AUTO_CLOSE,
    });
  } finally {
    appStore.isFetching = false;
  }
}

async function handleSyncMeta(): Promise<void> {
  if (metaStore.isSyncing) return;
  await metaStore.syncEndFieldMetadata();
}

async function handleToggleMax(): Promise<void> {
  appStore.isMaximized = await wailsApi.windowToggleMax();
}
</script>

<template>
  <header class="fake-menu">
    <div class="brand-tag" title="终末地寻访记录终端">ENDFIELD // GACHA LOG</div>
    <GameSwitcher :visible="false" />
    <span class="fake-menu-item" :title="t('menu.reloadTip')" @click="handleReload">
      {{ t('menu.reload') }}
    </span>
    <span class="fake-menu-item" :title="t('menu.dataFolderTip')" @click="handleOpenFolder">
      {{ t('menu.dataFolder') }}
    </span>
    <span
      v-if="!appStore.isFetching"
      class="fake-menu-item"
      :title="t('menu.archivesTip')"
      @click="handleOpenArchives"
    >
      {{ t('menu.archives') }}
    </span>
    <span
      v-if="canOperateData"
      class="fake-menu-item"
      :title="t('menu.exportDataTip')"
      @click="handleExport"
    >
      {{ t('menu.exportData') }}
    </span>
    <span
      v-if="canOperateData"
      class="fake-menu-item"
      :title="t('menu.exportCardTip')"
      @click="handleExportCard"
    >
      {{ t('menu.exportCard') }}
    </span>
    <span
      v-if="appStore.isFetching"
      class="fake-menu-item"
      :title="t('menu.cancelFetchTip')"
      @click="handleCancelFetch"
    >
      {{ t('menu.cancelFetch') }}
    </span>
    <span
      class="fake-menu-item"
      :class="{ 'fake-menu-item--busy': metaStore.isSyncing }"
      :title="t('menu.syncMetaTip')"
      @click="handleSyncMeta"
    >
      {{ syncMetaText }}
    </span>
    <span
      class="fake-menu-item theme-toggle"
      :title="t('menu.modeTip')"
      @click="appStore.toggleTheme()"
    >
      {{ themeBtnText }}
    </span>
    <span
      class="fake-menu-item"
      :title="t('menu.checkUpdateTip')"
      @click="appStore.checkAppUpdate(false)"
    >
      {{ t('menu.checkUpdate') }}
    </span>
    <div class="window-controls">
      <button class="win-btn" type="button" title="最小化" @click="wailsApi.windowMin()">–</button>
      <button
        class="win-btn"
        type="button"
        :title="appStore.isMaximized ? '还原窗口' : '最大化'"
        @click="handleToggleMax"
      >
        {{ appStore.isMaximized ? '❐' : '□' }}
      </button>
      <button class="win-btn close" type="button" title="关闭" @click="wailsApi.windowClose()">
        ×
      </button>
    </div>
  </header>
</template>
