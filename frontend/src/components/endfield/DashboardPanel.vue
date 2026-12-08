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
  trackColor: string;
  tickMinor: string;
  tickMajor: string;
  tickCardinal: string;
  innerRing: string;
  tooltipBg: string;
  tooltipBorder: string;
  tooltipText: string;
}

const RARITY_PALETTES: Record<'night' | 'day', RarityThemePalette> = {
  night: {
    colors: ['#ff7a1a', '#f5c828', '#9d6cff'],
    hoverColors: ['#ff9442', '#ffdb58', '#b38aff'],
    trackColor: 'rgba(255, 255, 255, 0.035)',
    tickMinor: 'rgba(255, 255, 255, 0.13)',
    tickMajor: 'rgba(255, 255, 255, 0.28)',
    tickCardinal: 'rgba(255, 250, 0, 0.62)',
    innerRing: 'rgba(255, 255, 255, 0.14)',
    tooltipBg: 'rgba(18, 18, 18, 0.95)',
    tooltipBorder: '#444444',
    tooltipText: '#f4f4f0',
  },
  day: {
    colors: ['#e85d17', '#d9a404', '#7c4dff'],
    hoverColors: ['#ff732c', '#ebb614', '#956eff'],
    trackColor: 'rgba(31, 31, 31, 0.045)',
    tickMinor: 'rgba(31, 31, 31, 0.13)',
    tickMajor: 'rgba(31, 31, 31, 0.28)',
    tickCardinal: 'rgba(184, 149, 0, 0.72)',
    innerRing: 'rgba(31, 31, 31, 0.15)',
    tooltipBg: 'rgba(252, 252, 248, 0.96)',
    tooltipBorder: '#cfcfc7',
    tooltipText: '#1f1f1f',
  },
};

const RARITY_SPECS = [
  { rarity: 6 as const, label: '6★' },
  { rarity: 5 as const, label: '5★' },
  { rarity: 4 as const, label: '4★' },
];

const hoveredIndex = ref<number | null>(null);
const hiddenRarities = ref<[boolean, boolean, boolean]>([false, false, false]);

// 传送至 body 的 6★ 标签悬浮详情卡状态，避免受面板 overflow 裁剪或层叠上下文遮挡
const hoveredItem = ref<SixStarDetail | null>(null);
const hoveredAnchor = ref<HTMLElement | null>(null);
const popoverRef = ref<HTMLElement | null>(null);
const popoverStyle = ref<Record<string, string>>({});

const isAll = computed(() => efStore.currentTab === 'all');
const dataType = computed(() => efStore.activeDataType);
const hasData = computed(() => efStore.hasActiveData);
const items = computed(() => efStore.activeItems);

const activePalette = computed<RarityThemePalette>(() =>
  appStore.theme === 'day' ? RARITY_PALETTES.day : RARITY_PALETTES.night,
);

// 按 6★ → 5★ → 4★ 顺序统计有效抽取，与战术环 12 点钟起手顺序一致
const rarityCounts = computed<[number, number, number]>(() => {
  const counts = { 6: 0, 5: 0, 4: 0 };
  for (const item of items.value) {
    if (!isDraw(item)) continue;
    if (item.rarity === 6 || item.rarity === 5 || item.rarity === 4) {
      counts[item.rarity]++;
    }
  }
  return [counts[6], counts[5], counts[4]];
});

const totalDraws = computed(
  () => rarityCounts.value[0] + rarityCounts.value[1] + rarityCounts.value[2],
);

const rarityEntries = computed(() => {
  const total = totalDraws.value;
  const colors = activePalette.value.colors;
  return RARITY_SPECS.map((spec, idx) => {
    const count = rarityCounts.value[idx];
    const percent = total > 0 ? (count / total) * 100 : 0;
    return {
      rarity: spec.rarity,
      label: spec.label,
      count,
      percent,
      percentText: `${percent.toFixed(2)}%`,
      color: colors[idx],
    };
  });
});

const centerReadout = computed(() => {
  const idx = hoveredIndex.value;
  if (idx !== null && rarityEntries.value[idx]) {
    const entry = rarityEntries.value[idx];
    return {
      eyebrow: entry.label,
      value: entry.percentText,
      sub: `${entry.count} / ${totalDraws.value}`,
      accent: entry.color,
      isFocused: true,
    };
  }
  const sixEntry = rarityEntries.value[0];
  return {
    eyebrow: t('chart.centerTotal'),
    value: String(totalDraws.value),
    sub: `6★ ${sixEntry.percentText}`,
    accent: '',
    isFocused: false,
  };
});

const centerAccentStyle = computed<Record<string, string>>(() => {
  const result: Record<string, string> = {};
  if (centerReadout.value.accent) {
    result['--hud-focus'] = centerReadout.value.accent;
  }
  return result;
});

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

/** 绘制终末地风格外圈精密刻度、基底槽轨与内圈校准虚线环 */
function createEndfieldHudPlugin(palette: RarityThemePalette): Plugin<'doughnut'> {
  return {
    id: 'endfieldHudRings',
    beforeDatasetsDraw(chartInstance) {
      const meta = chartInstance.getDatasetMeta(0);
      const firstArc = meta?.data?.find(
        (el) => (el as ArcElement).outerRadius > 0,
      ) as ArcElement | undefined;
      if (!firstArc) return;

      const { x, y, outerRadius, innerRadius } = firstArc;
      const ctx = chartInstance.ctx;
      ctx.save();

      // 1. 基底槽轨：让扇区之间的透明间隙呈现出精密机械卡槽质感
      const midRadius = (innerRadius + outerRadius) / 2;
      ctx.beginPath();
      ctx.arc(x, y, midRadius, 0, Math.PI * 2);
      ctx.lineWidth = Math.max(1, outerRadius - innerRadius);
      ctx.strokeStyle = palette.trackColor;
      ctx.stroke();

      // 2. 外圈 36 分度精密刻度（12/3/6/9 点主轴使用主题强调色）
      const totalTicks = 36;
      for (let i = 0; i < totalTicks; i++) {
        const angle = (i / totalTicks) * Math.PI * 2 - Math.PI / 2;
        const isCardinal = i % 9 === 0;
        const isMajor = i % 3 === 0;
        const r1 = outerRadius + (isCardinal ? 5 : isMajor ? 6 : 6.5);
        const r2 = outerRadius + (isCardinal ? 11.5 : isMajor ? 9.5 : 8.5);

        ctx.beginPath();
        ctx.moveTo(x + Math.cos(angle) * r1, y + Math.sin(angle) * r1);
        ctx.lineTo(x + Math.cos(angle) * r2, y + Math.sin(angle) * r2);
        ctx.lineWidth = isCardinal ? 1.5 : isMajor ? 1 : 0.8;
        ctx.strokeStyle = isCardinal
          ? palette.tickCardinal
          : isMajor
            ? palette.tickMajor
            : palette.tickMinor;
        ctx.stroke();
      }

      // 3. 内圈虚线校准环，界定环心遥测读数区域
      if (innerRadius > 14) {
        ctx.beginPath();
        ctx.setLineDash([2, 4]);
        ctx.arc(x, y, innerRadius - 6.5, 0, Math.PI * 2);
        ctx.lineWidth = 1;
        ctx.strokeStyle = palette.innerRing;
        ctx.stroke();
        ctx.setLineDash([]);
      }

      ctx.restore();
    },
  };
}

function computeArcGeometry(
  counts: [number, number, number],
  hidden: [boolean, boolean, boolean],
): { spacing: number; borderRadius: number } {
  const visibleNonZero = counts.filter((v, idx) => v > 0 && !hidden[idx]).length;
  return visibleNonZero > 1
    ? { spacing: 3, borderRadius: 4 }
    : { spacing: 0, borderRadius: 0 };
}

function onCanvasLeave(): void {
  hoveredIndex.value = null;
}

function onLegendEnter(idx: number): void {
  const instance = chart.value;
  if (!instance || hiddenRarities.value[idx] || rarityCounts.value[idx] <= 0) return;
  hoveredIndex.value = idx;
  instance.setActiveElements([{ datasetIndex: 0, index: idx }]);
  instance.update();
}

function onLegendLeave(): void {
  hoveredIndex.value = null;
  const instance = chart.value;
  if (!instance) return;
  instance.setActiveElements([]);
  instance.update();
}

function toggleRarityVisibility(idx: number): void {
  const instance = chart.value;
  if (!instance) return;
  instance.toggleDataVisibility(idx);
  const nextHidden: [boolean, boolean, boolean] = [...hiddenRarities.value];
  nextHidden[idx] = !instance.getDataVisibility(idx);
  hiddenRarities.value = nextHidden;

  if (nextHidden[idx] && hoveredIndex.value === idx) {
    hoveredIndex.value = null;
    instance.setActiveElements([]);
  }

  const geom = computeArcGeometry(rarityCounts.value, nextHidden);
  const ds = instance.data.datasets[0];
  ds.spacing = geom.spacing;
  ds.borderRadius = geom.borderRadius;
  instance.update();
}

function syncDoughnut(forceRebuild = false): void {
  if (!hasData.value) {
    destroy();
    return;
  }
  const data: [number, number, number] = [...rarityCounts.value];
  const geom = computeArcGeometry(data, hiddenRarities.value);
  if (chart.value && !forceRebuild) {
    const ds = chart.value.data.datasets[0];
    ds.data = data;
    ds.spacing = geom.spacing;
    ds.borderRadius = geom.borderRadius;
    chart.value.update();
    return;
  }
  const palette = activePalette.value;
  const instance = render({
    type: 'doughnut',
    data: {
      labels: RARITY_SPECS.map((s) => s.label),
      datasets: [
        {
          data,
          backgroundColor: [...palette.colors],
          hoverBackgroundColor: [...palette.hoverColors],
          borderWidth: 0,
          borderRadius: geom.borderRadius,
          spacing: geom.spacing,
          hoverOffset: 7,
        },
      ],
    },
    options: {
      responsive: true,
      maintainAspectRatio: false,
      cutout: '66%',
      layout: { padding: 14 },
      animation: { duration: 750, easing: 'easeOutQuart' },
      onHover: (event, elements) => {
        hoveredIndex.value = elements.length > 0 ? elements[0].index : null;
        const target = event.native?.target as HTMLElement | null | undefined;
        if (target) {
          target.style.cursor = elements.length > 0 ? 'pointer' : 'default';
        }
      },
      plugins: {
        legend: { display: false },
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
          bodyColor: palette.tooltipText,
          bodyFont: {
            family: "'Consolas', 'Monaco', monospace",
            size: 12,
            weight: 'bold',
          },
          callbacks: {
            title: () => '',
            label: (ctx) => {
              const val = Number(ctx.raw) || 0;
              const total = totalDraws.value;
              const pct = total > 0 ? ((val / total) * 100).toFixed(2) : '0.00';
              const unit =
                dataType.value === 'weapon' ? t('chart.itemsUnit') : t('chart.pullsUnit');
              return ` ${ctx.label}  ${val}${unit} (${pct}%)`;
            },
          },
        },
      },
    },
    plugins: [createEndfieldHudPlugin(palette)],
  });

  // 主题切换重建时保留用户的星级隐藏状态
  if (instance && hiddenRarities.value.some(Boolean)) {
    hiddenRarities.value.forEach((isHidden, idx) => {
      if (isHidden) instance.toggleDataVisibility(idx);
    });
    instance.update('none');
  }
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
    hoveredIndex.value = null;
    if (hiddenRarities.value.some(Boolean)) {
      hiddenRarities.value = [false, false, false];
      nextTick(() => syncDoughnut(true));
      return;
    }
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
    <!-- 左侧：星级占比环形图 -->
    <div class="panel-left">
      <div class="chart-corner"></div>
      <template v-if="hasData">
        <div class="rarity-hud-head">
          <span class="rarity-hud-head__title">{{ t('chart.rarityHeader') }}</span>
          <span class="rarity-hud-head__tag">{{ isAll ? 'ALL' : 'POOL' }}</span>
        </div>

        <div class="rarity-ring-stage" @mouseleave="onCanvasLeave">
          <canvas ref="canvasRef"></canvas>
          <div
            class="rarity-ring-center"
            :class="{ 'rarity-ring-center--focused': centerReadout.isFocused }"
            :style="centerAccentStyle"
          >
            <span class="rarity-ring-center__eyebrow">{{ centerReadout.eyebrow }}</span>
            <span class="rarity-ring-center__value">{{ centerReadout.value }}</span>
            <span class="rarity-ring-center__sub">{{ centerReadout.sub }}</span>
          </div>
        </div>

        <div class="rarity-legend-grid">
          <button
            v-for="(entry, idx) in rarityEntries"
            :key="entry.rarity"
            type="button"
            class="rarity-legend-card"
            :class="{
              'rarity-legend-card--active': hoveredIndex === idx,
              'rarity-legend-card--hidden': hiddenRarities[idx],
              'rarity-legend-card--zero': entry.count === 0,
            }"
            :style="{ '--r-color': entry.color }"
            @mouseenter="onLegendEnter(idx)"
            @mouseleave="onLegendLeave"
            @click="toggleRarityVisibility(idx)"
          >
            <div class="rarity-legend-card__top">
              <span class="rarity-legend-card__star">
                <span class="rarity-legend-card__dot"></span>
                {{ entry.label }}
              </span>
              <span class="rarity-legend-card__count">{{ entry.count }}</span>
            </div>
            <div class="rarity-legend-card__bar">
              <span
                class="rarity-legend-card__fill"
                :style="{ width: `${Math.min(100, entry.percent)}%` }"
              ></span>
            </div>
            <div class="rarity-legend-card__pct">{{ entry.percentText }}</div>
          </button>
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
