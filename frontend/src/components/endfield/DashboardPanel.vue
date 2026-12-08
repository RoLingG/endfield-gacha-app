<script setup lang="ts">
import { ref, computed, watch, onMounted, onBeforeUnmount, nextTick } from 'vue';
import type { ArcElement, Plugin } from 'chart.js';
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

interface RarityThemePalette {
  colors: [string, string, string];
  hoverColors: [string, string, string];
  innerRing: string;
  textMain: string;
  textMuted: string;
  tooltipBg: string;
  tooltipBorder: string;
}

const RARITY_LABELS = ['6★', '5★', '4★'] as const;

// 昼夜主题下的星级环形图配色，数组顺序与 RARITY_LABELS 一致
const RARITY_PALETTES: Record<'night' | 'day', RarityThemePalette> = {
  night: {
    colors: ['#ff7a1a', '#f5c828', '#9d6cff'],
    hoverColors: ['#ff9442', '#ffdb58', '#b38aff'],
    innerRing: 'rgba(255, 255, 255, 0.16)',
    textMain: '#f4f4f0',
    textMuted: '#888888',
    tooltipBg: 'rgba(18, 18, 18, 0.95)',
    tooltipBorder: '#444444',
  },
  day: {
    colors: ['#e85d17', '#d9a404', '#7c4dff'],
    hoverColors: ['#ff732c', '#ebb614', '#956eff'],
    innerRing: 'rgba(31, 31, 31, 0.16)',
    textMain: '#1f1f1f',
    textMuted: '#777777',
    tooltipBg: 'rgba(252, 252, 248, 0.96)',
    tooltipBorder: '#cfcfc7',
  },
};

// 传送至 body 的 6★ 标签悬浮详情卡状态，避免受面板 overflow 裁剪或层叠上下文遮挡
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

  // 优先展示在标签上方；若接近顶栏（TitleBar 高度 40px）则翻转到下方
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

/** 按 6★ → 5★ → 4★ 顺序统计有效抽取次数 */
function countRarities(): [number, number, number] {
  const counts = { 6: 0, 5: 0, 4: 0 };
  for (const item of items.value) {
    if (!isDraw(item)) continue;
    if (item.rarity === 6 || item.rarity === 5 || item.rarity === 4) {
      counts[item.rarity]++;
    }
  }
  return [counts[6], counts[5], counts[4]];
}

function getActivePalette(): RarityThemePalette {
  return appStore.theme === 'day' ? RARITY_PALETTES.day : RARITY_PALETTES.night;
}

/** 创建环心内圈虚线与动态读数绘制插件，常态展示总抽数，悬停扇区时切换为对应星级与占比 */
function createInnerHudPlugin(): Plugin<'doughnut'> {
  return {
    id: 'endfieldInnerHud',
    afterDatasetsDraw(chartInstance) {
      const meta = chartInstance.getDatasetMeta(0);
      const firstArc = meta?.data?.find(
        (el) => (el as ArcElement).outerRadius > 0,
      ) as ArcElement | undefined;
      if (!firstArc || firstArc.innerRadius < 20) return;

      const palette = getActivePalette();
      const rawData = chartInstance.data.datasets[0].data as number[];
      const total = rawData.reduce((sum, v) => sum + (Number(v) || 0), 0);
      const active = chartInstance.getActiveElements();
      const activeIdx = active.length > 0 ? active[0].index : -1;

      const { x, y, innerRadius } = firstArc;
      const ctx = chartInstance.ctx;
      const s = Math.min(1, innerRadius / 62);
      const focusColor = activeIdx >= 0 ? palette.colors[activeIdx] : '';

      ctx.save();

      // 绘制内圈虚线环，悬停扇区时以对应星级色提亮
      ctx.beginPath();
      ctx.setLineDash([2, 4]);
      ctx.arc(x, y, innerRadius - 8, 0, Math.PI * 2);
      ctx.lineWidth = 1;
      ctx.strokeStyle = focusColor || palette.innerRing;
      ctx.globalAlpha = focusColor ? 0.55 : 1;
      ctx.stroke();
      ctx.setLineDash([]);
      ctx.globalAlpha = 1;

      // 绘制环心读数文本
      const eyebrow = activeIdx >= 0 ? RARITY_LABELS[activeIdx] : t('chart.centerTotal');
      const val = activeIdx >= 0 ? Number(rawData[activeIdx]) || 0 : total;
      const pct = total > 0 ? ((val / total) * 100).toFixed(2) : '0.00';
      const sixPct = total > 0 ? (((Number(rawData[0]) || 0) / total) * 100).toFixed(2) : '0.00';
      const mainText = activeIdx >= 0 ? `${pct}%` : String(total);
      const subText = activeIdx >= 0 ? `${val} / ${total}` : `6★ ${sixPct}%`;

      ctx.textAlign = 'center';
      ctx.textBaseline = 'middle';

      ctx.font = `bold ${Math.round(11 * s)}px Consolas, Monaco, monospace`;
      ctx.fillStyle = focusColor || palette.textMuted;
      ctx.fillText(eyebrow, x, y - 19 * s);

      ctx.font = `bold ${Math.round(22 * s)}px Consolas, Monaco, monospace`;
      ctx.fillStyle = focusColor || palette.textMain;
      ctx.fillText(mainText, x, y + 2 * s);

      ctx.font = `${Math.round(11 * s)}px Consolas, Monaco, monospace`;
      ctx.fillStyle = palette.textMuted;
      ctx.fillText(subText, x, y + 21 * s);

      ctx.restore();
    },
  };
}

/** 同步星级环形图数据，已有实例时原地更新以保留过渡动效 */
function syncDoughnut(forceRebuild = false): void {
  if (!hasData.value) {
    destroy();
    return;
  }
  const data = countRarities();
  const multiSlice = data.filter((v) => v > 0).length > 1;
  if (chart.value && !forceRebuild) {
    const ds = chart.value.data.datasets[0];
    ds.data = data;
    ds.spacing = multiSlice ? 3 : 0;
    ds.borderRadius = multiSlice ? 4 : 0;
    chart.value.update();
    return;
  }
  const palette = getActivePalette();
  render({
    type: 'doughnut',
    data: {
      labels: [...RARITY_LABELS],
      datasets: [
        {
          data,
          backgroundColor: [...palette.colors],
          hoverBackgroundColor: [...palette.hoverColors],
          borderWidth: 0,
          borderRadius: multiSlice ? 4 : 0,
          spacing: multiSlice ? 3 : 0,
          hoverOffset: 7,
        },
      ],
    },
    options: {
      responsive: true,
      maintainAspectRatio: false,
      cutout: '68%',
      animation: { duration: 750, easing: 'easeOutQuart' },
      onHover: (event, elements) => {
        const target = event.native?.target as HTMLElement | null | undefined;
        if (target) {
          target.style.cursor = elements.length > 0 ? 'pointer' : 'default';
        }
      },
      plugins: {
        legend: {
          position: 'bottom',
          labels: {
            color: palette.textMuted,
            font: { family: "'Consolas', 'Monaco', monospace", size: 11 },
            boxWidth: 8,
            boxHeight: 8,
            padding: 14,
          },
        },
        title: { display: false },
        tooltip: {
          enabled: true,
          backgroundColor: palette.tooltipBg,
          borderColor: palette.tooltipBorder,
          borderWidth: 1,
          cornerRadius: 0,
          padding: { top: 6, bottom: 6, left: 10, right: 10 },
          caretPadding: 10,
          displayColors: true,
          boxWidth: 8,
          boxHeight: 8,
          boxPadding: 5,
          bodyColor: palette.textMain,
          bodyFont: {
            family: "'Consolas', 'Monaco', monospace",
            size: 12,
            weight: 'bold',
          },
          callbacks: {
            title: () => '',
            label: (ctx) => {
              const val = Number(ctx.raw) || 0;
              const ds = ctx.dataset.data as number[];
              const total = ds.reduce((sum, v) => sum + (Number(v) || 0), 0);
              const pct = total > 0 ? ((val / total) * 100).toFixed(2) : '0.00';
              const unit =
                dataType.value === 'weapon' ? t('chart.itemsUnit') : t('chart.pullsUnit');
              return ` ${ctx.label}  ${val}${unit} (${pct}%)`;
            },
          },
        },
      },
    },
    plugins: [createInnerHudPlugin()],
  });
}

/** 原地刷新图表主题配色并跳过本次重绘动画，确保与全站 View Transition 同步且保留交互缓动 */
function applyChartTheme(): void {
  const instance = chart.value;
  if (!instance) {
    if (hasData.value) syncDoughnut(true);
    return;
  }
  const palette = getActivePalette();
  const ds = instance.data.datasets[0];
  ds.backgroundColor = [...palette.colors];
  ds.hoverBackgroundColor = [...palette.hoverColors];

  const legendLabels = instance.options.plugins?.legend?.labels;
  if (legendLabels) {
    legendLabels.color = palette.textMuted;
  }

  const tooltip = instance.options.plugins?.tooltip;
  if (tooltip) {
    tooltip.backgroundColor = palette.tooltipBg;
    tooltip.borderColor = palette.tooltipBorder;
    tooltip.bodyColor = palette.textMain;
  }

  instance.update('none');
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

// 同步响应主题切换，确保在 View Transition 采集新帧快照前完成画布重绘
watch(
  () => appStore.themeVersion,
  () => {
    applyChartTheme();
  },
  { flush: 'sync' },
);
</script>

<template>
  <div class="dashboard-panel">
    <!-- 左侧：星级占比环形图 -->
    <div class="panel-left">
      <div class="chart-corner"></div>
      <template v-if="hasData">
        <div class="rarity-hud-head">
          <span class="rarity-hud-head__title">{{ t('chart.rarityHeader') }}</span>
          <span class="rarity-hud-head__tag">{{ isAll ? 'ALL' : 'POOL' }}</span>
        </div>
        <div class="panel-left__chart">
          <canvas ref="canvasRef"></canvas>
        </div>
      </template>
      <div v-else class="chart-no-data">
        {{ isAll ? t('noData.allPoolsChart') : t('noData.chart') }}
      </div>
    </div>

    <!-- 右侧：6★ 出货记录与头像标签 -->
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

    <!-- 传送至 body 的 6★ 详情浮层，避免面板溢出裁剪与层级冲突 -->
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
