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

const tabTransitionName = computed(() =>
  efStore.tabDirection === 'backward' ? 'tab-slide-backward' : 'tab-slide-forward',
);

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
      // User switched back to the currently mounted tab mid-leave
      efStore.commitPendingTab();
      paneVisible.value = true;
      return;
    }

    if (!paneVisible.value) {
      // Leave animation already in progress; @after-leave will commit latest pendingTab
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
