<script setup lang="ts">
import { ref, computed, watch, onMounted, onBeforeUnmount, nextTick } from 'vue';
import Chart from 'chart.js/auto';
import { useAppStore } from '@/stores/app';
import { useEndFieldStore } from '@/stores/endfield';
import { useMetadataStore } from '@/stores/metadata';
import { useChart } from '@/composables/useChart';
import {
  calculateSixStarDetails,
  formatPoolLabel,
  isDraw,
  parsePoolKey,
} from '@/utils/endfieldStats';
import type { SixStarDetail } from '@/types/endfield';
import { t } from '@/i18n';
import AssetIcon from '@/components/common/AssetIcon.vue';

const appStore = useAppStore();
const efStore = useEndFieldStore();
const metaStore = useMetadataStore();

const canvasRef = ref<HTMLCanvasElement | null>(null);
const { chart, render, destroy } = useChart<'doughnut'>(canvasRef);

// Teleported 6★ chip hover popover state (prevents overflow clipping & z-index stacking bugs)
const hoveredItem = ref<SixStarDetail | null>(null);
const hoveredAnchor = ref<HTMLElement | null>(null);
const popoverRef = ref<HTMLElement | null>(null);
const popoverStyle = ref<Record<string, string>>({});

const isAll = computed(() => efStore.currentTab === 'all');
const dataType = computed(() => efStore.activeDataType);
const hasData = computed(() => efStore.hasActiveData);
const items = computed(() => efStore.activeItems);

const sixStarDetails = computed<SixStarDetail[]>(() => {
  if (!hasData.value) return [];
  if (isAll.value) {
    return calculateSixStarDetails(items.value, true);
  }
  const allItems = Object.values(efStore.activeDataMap).flat();
  return calculateSixStarDetails(items.value, true, allItems);
});

const headerText = computed(() =>
  isAll.value ? t('rare.allPoolsAnalysis') : t('rare.targetPoolIdentified'),
);

const titleText = computed(() =>
  isAll.value
    ? t('rare.allPoolsTitle')
    : formatPoolLabel(efStore.currentPoolKey || ''),
);

const countLabel = computed(() =>
  isAll.value ? t('rare.total6Records') : t('rare.totalRecords'),
);

const countValue = computed(() =>
  isAll.value
    ? sixStarDetails.value.length
    : items.value.filter(isDraw).length,
);

const labelText = computed(() => {
  if (isAll.value) {
    return dataType.value === 'char' ? t('rare.all6Char') : t('rare.all6Weapon');
  }
  return dataType.value === 'char' ? t('rare.recent6Char') : t('rare.recent6Weapon');
});

function isUpItem(item: SixStarDetail): boolean {
  const poolKey = isAll.value ? item.poolName : efStore.currentPoolKey || item.poolName;
  if (!poolKey) return false;
  const baseName = parsePoolKey(poolKey).name;
  const upName = efStore.poolConfig[baseName];
  return Boolean(upName && item.name === upName);
}

function chipClasses(item: SixStarDetail): string[] {
  const up = isUpItem(item);
  const classes = ['rare-chip'];
  if (item.inheritedPity) {
    classes.push('rare-chip--split');
  }
  if (up) {
    classes.push('rare-chip--up');
    if (item.isNew) classes.push('glow-up-new');
  } else if (item.isNew) {
    classes.push('rare-chip--new');
  } else {
    classes.push('rare-chip--muted');
  }
  return classes;
}

function getIconUrl(item: SixStarDetail): string {
  return metaStore.getItemIconUrl(dataType.value, item.id, item.name);
}

function positionPopover(): void {
  const anchor = hoveredAnchor.value;
  const pop = popoverRef.value;
  if (!anchor || !pop) return;

  const rect = anchor.getBoundingClientRect();
  const popRect = pop.getBoundingClientRect();
  const margin = 10;
  const gap = 8;

  // Prefer above chip; flip below if near top edge (e.g. TitleBar at 40px)
  let top = rect.top - popRect.height - gap;
  if (top < 46) {
    top = rect.bottom + gap;
  }

  let left = rect.left + rect.width / 2 - popRect.width / 2;
  if (left < margin) left = margin;
  if (left + popRect.width > window.innerWidth - margin) {
    left = Math.max(margin, window.innerWidth - popRect.width - margin);
  }

  popoverStyle.value = {
    top: `${Math.round(top)}px`,
    left: `${Math.round(left)}px`,
    visibility: 'visible',
  };
}

async function onChipEnter(item: SixStarDetail, e: MouseEvent): Promise<void> {
  hoveredItem.value = item;
  hoveredAnchor.value = e.currentTarget as HTMLElement;
  popoverStyle.value = { top: '0px', left: '0px', visibility: 'hidden' };
  await nextTick();
  positionPopover();
}

function onChipLeave(): void {
  hoveredItem.value = null;
  hoveredAnchor.value = null;
}

function countRarities(): [number, number, number] {
  const counts = { 4: 0, 5: 0, 6: 0 };
  for (const item of items.value) {
    if (!isDraw(item)) continue;
    if (item.rarity === 4 || item.rarity === 5 || item.rarity === 6) {
      counts[item.rarity]++;
    }
  }
  return [counts[4], counts[5], counts[6]];
}

function syncDoughnut(forceRebuild = false): void {
  if (!hasData.value) {
    destroy();
    return;
  }
  const data = countRarities();
  if (chart.value && !forceRebuild) {
    chart.value.data.datasets[0].data = data;
    chart.value.update();
    return;
  }
  render({
    type: 'doughnut',
    data: {
      labels: ['4★', '5★', '6★'],
      datasets: [
        {
          data,
          backgroundColor: ['#9c27b0', '#ffca28', '#ff5722'],
          borderColor: Chart.defaults.borderColor as string,
          borderWidth: 2,
          hoverOffset: 8,
        },
      ],
    },
    options: {
      responsive: true,
      maintainAspectRatio: false,
      cutout: '60%',
      animation: { duration: 800, easing: 'easeOutQuart' },
      plugins: {
        legend: {
          position: 'bottom',
          labels: { font: { family: 'Consolas' }, boxWidth: 10, padding: 10 },
        },
        title: { display: false },
      },
    },
  });
}

onMounted(() => {
  nextTick(() => syncDoughnut(true));
});

onBeforeUnmount(() => {
  onChipLeave();
});

watch(
  [items, hasData],
  () => {
    onChipLeave();
    nextTick(() => syncDoughnut(false));
  },
);

watch(
  () => appStore.themeVersion,
  () => {
    nextTick(() => syncDoughnut(true));
  },
);
</script>

<template>
  <div class="dashboard-panel">
    <!-- Left: Doughnut Chart -->
    <div class="panel-left">
      <div class="chart-corner"></div>
      <canvas v-if="hasData" ref="canvasRef"></canvas>
      <div v-else class="chart-no-data">
        {{ isAll ? t('noData.allPoolsChart') : t('noData.chart') }}
      </div>
    </div>

    <!-- Right: 6★ Records & Icons -->
    <div class="panel-right">
      <template v-if="hasData">
        <div style="margin-left: 8px">
          <div
            style="
              font-size: 10px;
              color: var(--ef-text-muted);
              font-family: 'Consolas';
              letter-spacing: 1px;
              margin-bottom: 4px;
            "
          >
            {{ headerText }}
          </div>
          <div
            style="
              font-size: 18px;
              font-weight: bold;
              color: var(--ef-accent);
              margin-bottom: 12px;
              font-family: 'Consolas';
              text-transform: uppercase;
            "
          >
            {{ titleText }}
          </div>
          <div
            style="
              display: flex;
              align-items: center;
              gap: 10px;
              border-bottom: 1px solid #777;
              padding-bottom: 12px;
              margin-bottom: 12px;
            "
          >
            <div style="font-size: 16px; font-weight: bold; color: var(--ef-text-strong)">
              {{ countLabel }}
            </div>
            <div style="font-size: 16px; font-weight: bold; color: var(--ef-text-strong)">
              {{ countValue }}
            </div>
          </div>

          <div>
            <div
              style="
                font-size: 10px;
                color: var(--ef-text-muted);
                margin-bottom: 8px;
                font-family: 'Consolas';
              "
            >
              // {{ labelText }}
            </div>
            <div style="display: flex; flex-wrap: wrap; margin-left: -4px">
              <template v-if="sixStarDetails.length > 0">
                <span
                  v-for="(item, idx) in sixStarDetails"
                  :key="`${item.name}_${idx}`"
                  class="rare-chip-wrap"
                  @mouseenter="onChipEnter(item, $event)"
                  @mouseleave="onChipLeave"
                >
                  <span :class="chipClasses(item)">
                    <span class="rare-chip__label">
                      <AssetIcon
                        :src="getIconUrl(item)"
                        :name="item.name"
                        :rarity="6"
                        :size="20"
                      />
                      <span>{{ item.name }} [{{ item.pityText }}]</span>
                    </span>
                    <span v-if="item.inheritedPity" class="rare-chip__badge">
                      +{{ item.inheritedPity }}
                    </span>
                  </span>
                </span>
              </template>
              <span
                v-else
                style="color: var(--ef-empty); font-style: italic; font-size: 12px"
              >
                // NO SIGNAL DETECTED
              </span>
            </div>
          </div>
        </div>
      </template>

      <div v-else style="padding: 16px 8px; color: #666">
        <div style="font-size: 12px; letter-spacing: 2px; margin-bottom: 16px">
          {{ isAll ? t('noData.allPoolsAnalysis') : t('noData.targetUnavailable') }}
        </div>
        <div style="font-size: 28px; font-weight: bold; margin-bottom: 16px">
          {{ isAll ? t('noData.allPoolsSummary') : t('noData.detail') }}
        </div>
        <div
          style="font-size: 14px; line-height: 1.8"
          v-html="isAll ? t('noData.allPoolsDesc') : t('noData.desc')"
        ></div>
      </div>
    </div>

    <!-- Teleported 6★ detail popover: immune to panel overflow & sibling z-index conflicts -->
    <Teleport to="body">
      <div
        v-if="hoveredItem"
        ref="popoverRef"
        class="rare-chip-pop-teleported"
        :style="popoverStyle"
      >
        <div class="rare-chip-pop__top">
          <AssetIcon
            :src="getIconUrl(hoveredItem)"
            :name="hoveredItem.name"
            :rarity="6"
            :size="32"
          />
          <div>
            <div class="rare-chip-pop__head">// 6★ DETAIL</div>
            <div class="rare-chip-pop__name">{{ hoveredItem.name }}</div>
          </div>
        </div>
        <div class="rare-chip-pop__row">
          <span>POOL</span>
          <b>{{ hoveredItem.poolName ? formatPoolLabel(hoveredItem.poolName) : '-' }}</b>
        </div>
        <div class="rare-chip-pop__row">
          <span>PITY</span>
          <b>{{ hoveredItem.pityText }}</b>
        </div>
        <div v-if="hoveredItem.inheritedPity" class="rare-chip-pop__row">
          <span>INHERITED</span>
          <b>+{{ hoveredItem.inheritedPity }}</b>
        </div>
        <div class="rare-chip-pop__row">
          <span>UP</span>
          <b>{{ isUpItem(hoveredItem) ? 'YES' : '-' }}</b>
        </div>
        <div class="rare-chip-pop__row">
          <span>NEW</span>
          <b>{{ hoveredItem.isNew ? 'YES' : '-' }}</b>
        </div>
      </div>
    </Teleport>
  </div>
</template>
