<script setup lang="ts">
import { ref, computed, watch, onBeforeUnmount } from 'vue';
import { useEndFieldStore } from '@/stores/endfield';
import CurrencyBar from '@/components/endfield/CurrencyBar.vue';
import TypeSwitcher from '@/components/endfield/TypeSwitcher.vue';
import PoolSelector from '@/components/endfield/PoolSelector.vue';
import PoolBannerHeader from '@/components/endfield/PoolBannerHeader.vue';
import SummaryStrip from '@/components/endfield/SummaryStrip.vue';
import DashboardPanel from '@/components/endfield/DashboardPanel.vue';
import StatsPanel from '@/components/endfield/StatsPanel.vue';
import HistoryTable from '@/components/endfield/HistoryTable.vue';

const efStore = useEndFieldStore();

const poolSelectorRef = ref<InstanceType<typeof PoolSelector> | null>(null);
const historyTableRef = ref<InstanceType<typeof HistoryTable> | null>(null);

const paneVisible = ref(true);

const tabTransitionName = computed(() => {
  if (efStore.tabTransitionMode === 'fade') return 'tab-fade';
  return efStore.tabDirection === 'backward' ? 'tab-slide-backward' : 'tab-slide-forward';
});

/** 离场过渡结束后提交待切换页签并重新挂载目标面板 */
function finalizePendingTab(): void {
  efStore.commitPendingTab();
  paneVisible.value = true;
}

watch(
  () => efStore.pendingTab,
  (next) => {
    if (!next) {
      if (!paneVisible.value) {
        paneVisible.value = true;
      }
      return;
    }

    if (next === efStore.currentTab) {
      // 离场中途切回当前已挂载页签，直接取消待切换并恢复可见
      efStore.commitPendingTab();
      paneVisible.value = true;
      return;
    }

    if (!paneVisible.value) {
      // 离场动画进行中，待 @after-leave 统一提交最新的 pendingTab
      return;
    }

    paneVisible.value = false;
  },
);

onBeforeUnmount(() => {
  efStore.commitPendingTab();
});

function closePoolMenu(): void {
  poolSelectorRef.value?.closeMenu();
}

function changeHistoryPage(delta: number): void {
  if (efStore.currentTab === 'stats') return;
  historyTableRef.value?.changePage(delta);
}

defineExpose({
  closePoolMenu,
  changeHistoryPage,
});
</script>

<template>
  <div class="main-content-wrapper">
    <CurrencyBar />
    <TypeSwitcher />
    <PoolSelector ref="poolSelectorRef" />
    <PoolBannerHeader />

    <div class="tab-stage">
      <Transition
        :name="tabTransitionName"
        mode="out-in"
        :duration="{ enter: 240, leave: 120 }"
        @after-leave="finalizePendingTab"
      >
        <div v-if="paneVisible" :key="efStore.currentTab" class="tab-page-pane">
          <template v-if="efStore.currentTab === 'stats'">
            <StatsPanel />
          </template>
          <template v-else>
            <SummaryStrip />
            <DashboardPanel />
            <HistoryTable ref="historyTableRef" />
          </template>
        </div>
      </Transition>
    </div>
  </div>
</template>
