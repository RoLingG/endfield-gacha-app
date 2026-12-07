<script setup lang="ts">
import { ref, computed, watch, onMounted, nextTick } from 'vue';
import { useAppStore } from '@/stores/app';
import { useEndFieldStore } from '@/stores/endfield';
import { useMetadataStore } from '@/stores/metadata';
import { useChart } from '@/composables/useChart';
import {
  calculateAvgPity,
  calculateMaxDrought,
  calculateMonthlyStats,
  calculatePityDistribution,
  calculateLuckLevel,
  calculateUpLevel,
  calculateUpStats,
  calculateCumulativeCurve,
  calculateWeaponClaimCurves,
  calculateExpectedCurve,
  calculateUpHitRecords,
  calculatePoolProfile,
  calculateRarityStack,
  formatPoolLabel,
} from '@/utils/endfieldStats';
import { PITY_BOOST_START } from '@/utils/constants';
import type { UpHitRecord } from '@/types/endfield';
import { t } from '@/i18n';
import InfoPopover from '@/components/common/InfoPopover.vue';
import AssetIcon from '@/components/common/AssetIcon.vue';

const appStore = useAppStore();
const efStore = useEndFieldStore();
const metaStore = useMetadataStore();

const pityCanvasRef = ref<HTMLCanvasElement | null>(null);
const monthlyCanvasRef = ref<HTMLCanvasElement | null>(null);
const cumCanvasRef = ref<HTMLCanvasElement | null>(null);

const pityChart = useChart<'bar'>(pityCanvasRef);
const monthlyChart = useChart<'bar'>(monthlyCanvasRef);
const cumChart = useChart<'line'>(cumCanvasRef);

// Sort state for UP Hit Record table
type UpHitSortKey = keyof Pick<
  UpHitRecord,
  'upName' | 'poolName' | 'pulls' | 'sixStarCount' | 'rate' | 'avgPity' | 'offRate' | 'deepest'
>;
const sortKey = ref<UpHitSortKey>('pulls');
const sortAsc = ref(false);

const isAll = computed(() => efStore.isAllPoolsMode);
const isWeapon = computed(() => efStore.activeDataType === 'weapon');
const dataType = computed(() => efStore.activeDataType);
const items = computed(() => efStore.activeItems);
const hasItems = computed(() => items.value.length > 0);

function getGridColor(): string {
  return appStore.theme === 'day' ? '#cfcfc7' : '#444';
}

// ---- Stat Cards ----
const avgResult = computed(() => calculateAvgPity(items.value));
const droughtResult = computed(() => calculateMaxDrought(items.value));

const avgSubText = computed(() => {
  let sub = t('stats.total6Star', { count: avgResult.value.sixStarCount });
  if (isAll.value) {
    const speedKey = calculateLuckLevel(
      avgResult.value.avgPity,
      avgResult.value.sixStarCount,
      isWeapon.value,
    );
    const upStats = calculateUpStats(items.value, efStore.poolConfig);
    const upKey = calculateUpLevel(upStats.upCount, upStats.sixStarCount, isWeapon.value);
    const tags: string[] = [];
    if (speedKey) tags.push(`${t('stats.luckSpeedPrefix')} ${t(speedKey)}`);
    if (upKey) tags.push(`${t('stats.luckUpPrefix')} ${t(upKey)}`);
    if (tags.length > 0) sub = `${sub} · ${tags.join(' · ')}`;
  }
  return sub;
});

const avgInfoRows = computed<[string, string][]>(() => [
  [t('stats.infoRuleFree'), t('stats.infoRuleFreeVal')],
  [t('stats.infoRuleExcluded'), t('stats.infoRuleExcludedVal')],
  [t('stats.infoRuleUpFree'), t('stats.infoRuleUpFreeVal')],
  [t('stats.infoRuleUpNone'), t('stats.infoRuleUpNoneVal')],
]);

const droughtInfoRows = computed<[string, string][]>(() => [
  [t('stats.infoRuleFree'), t('stats.infoRuleFreeVal')],
  [t('stats.infoRuleExcluded'), t('stats.infoRuleExcludedVal')],
]);

const pityDistInfoRows = computed<[string, string][]>(() => [
  [t('stats.infoRuleFree'), t('stats.infoRuleFreeVal')],
  [t('stats.infoRuleExcluded'), t('stats.infoRuleExcludedVal')],
]);

const monthlyInfoRows = computed<[string, string][]>(() => [
  [t('stats.infoRuleUpFree'), t('stats.infoRuleUpFreeVal')],
  [t('stats.infoRuleExcluded'), t('stats.infoRuleExcludedVal')],
]);

const cumulativeInfoRows = computed<[string, string][]>(() => [
  [t('stats.cumulativeRuleBase'), '0.8%'],
  [t('stats.cumulativeRuleSoft'), '65 抽起 +5%/抽'],
  [t('stats.cumulativeRuleHard'), '80 抽必出'],
]);

const upHitInfoRows = computed<[string, string][]>(() => [
  [t('stats.infoRuleFree'), t('stats.infoRuleFreeVal')],
  [t('stats.infoRuleExcluded'), t('stats.infoRuleExcludedVal')],
  [t('stats.infoRuleUpNone'), t('stats.infoRuleUpNoneVal')],
]);

// ---- Charts Data ----
const pityDist = computed(() => calculatePityDistribution(items.value, efStore.poolConfig));
const monthlyData = computed(() =>
  isAll.value ? calculateMonthlyStats(items.value, efStore.poolConfig) : [],
);
const charCumulative = computed(() =>
  isAll.value && !isWeapon.value ? calculateCumulativeCurve(items.value) : null,
);
const weaponCumulative = computed(() =>
  isAll.value && isWeapon.value ? calculateWeaponClaimCurves(items.value) : null,
);

const hasCumulativePoints = computed(() => {
  if (!isAll.value) return false;
  if (isWeapon.value) {
    return (weaponCumulative.value?.points?.length || 0) >= 2;
  }
  const c = charCumulative.value;
  return Boolean(c && (c.main.length > 1 || c.rerun.length > 1));
});

// ---- UP Hit Records Table ----
const upHitCols: { key: UpHitSortKey; label: string; align: 'left' | 'center' }[] = [
  { key: 'upName', label: t('stats.upTarget'), align: 'left' },
  { key: 'poolName', label: t('stats.upPools'), align: 'left' },
  { key: 'pulls', label: t('stats.upPulls'), align: 'center' },
  { key: 'sixStarCount', label: '6★', align: 'center' },
  { key: 'rate', label: t('stats.upRate'), align: 'center' },
  { key: 'avgPity', label: t('stats.upAvgPity'), align: 'center' },
  { key: 'offRate', label: t('stats.upOffRate'), align: 'center' },
  { key: 'deepest', label: t('stats.upDeepest'), align: 'center' },
];

const upHitRecords = computed(() =>
  isAll.value ? calculateUpHitRecords(items.value, efStore.poolConfig) : [],
);

const sortedUpHitRecords = computed(() => {
  const k = sortKey.value;
  const asc = sortAsc.value;
  return [...upHitRecords.value].sort((a, b) => {
    const va = a[k];
    const vb = b[k];
    const cmp =
      typeof va === 'number' && typeof vb === 'number'
        ? va - vb
        : String(va).localeCompare(String(vb));
    return asc ? cmp : -cmp;
  });
});

const bestUpRate = computed(() =>
  upHitRecords.value.length > 0 ? Math.max(...upHitRecords.value.map((r) => r.rate)) : 0,
);
const worstUpRate = computed(() =>
  upHitRecords.value.length > 0 ? Math.min(...upHitRecords.value.map((r) => r.rate)) : 0,
);
const deepestMax = computed(() =>
  upHitRecords.value.length > 0 ? Math.max(...upHitRecords.value.map((r) => r.deepest), 0) : 0,
);

function toggleUpSort(key: UpHitSortKey): void {
  if (sortKey.value === key) {
    sortAsc.value = !sortAsc.value;
  } else {
    sortKey.value = key;
    sortAsc.value = false;
  }
}

// ---- Pool Profile & Rarity Stack (Single Pool Mode) ----
const singlePoolProfile = computed(() => {
  if (isAll.value) return null;
  const poolKey = efStore.currentPoolKey;
  if (!poolKey || !efStore.activeDataMap[poolKey]) return null;
  const list = calculatePoolProfile(
    { [poolKey]: efStore.activeDataMap[poolKey] },
    [poolKey],
    efStore.poolConfig,
  );
  return list[0] || null;
});

const singleProfileMaxPity = computed(() => {
  const p = singlePoolProfile.value;
  if (!p) return 1;
  const vals = p.cycles.map((c) => c.pity);
  if (p.tail > 0) vals.push(p.tail);
  return Math.max(1, ...vals);
});

const singleProfileUpCount = computed(() => {
  const p = singlePoolProfile.value;
  return p ? p.cycles.filter((c) => c.isUp).length : 0;
});

const singleRarityStack = computed(() => {
  if (isAll.value) return null;
  const poolKey = efStore.currentPoolKey;
  if (!poolKey || !efStore.activeDataMap[poolKey]) return null;
  const list = calculateRarityStack({ [poolKey]: efStore.activeDataMap[poolKey] }, [poolKey]);
  const s = list[0];
  if (!s || s.total === 0) return null;
  return {
    ...s,
    p6: +((s.six / s.total) * 100).toFixed(1),
    p5: +((s.five / s.total) * 100).toFixed(1),
    p4: +((s.four / s.total) * 100).toFixed(1),
  };
});

// ---- Chart Rendering ----
function renderPityChart(): void {
  if (!hasItems.value) {
    pityChart.destroy();
    return;
  }
  const dist = pityDist.value;
  const grid = getGridColor();
  const colors = [
    '#ffd54f',
    '#ffca28',
    '#ffc107',
    '#ffb300',
    '#ff9800',
    '#f57c00',
    '#ef6c00',
    '#e65100',
  ];
  pityChart.render({
    type: 'bar',
    data: {
      labels: dist.labels,
      datasets: [
        {
          label: t('chart.labelTotal'),
          data: dist.counts,
          backgroundColor: colors,
          borderColor: colors,
          borderWidth: 1,
          borderRadius: 4,
        },
        {
          label: t('chart.labelUp'),
          data: dist.upCounts,
          backgroundColor: 'rgba(244, 67, 54, 0.7)',
          borderColor: '#f44336',
          borderWidth: 1,
          borderRadius: 4,
        },
        {
          label: t('chart.labelOff'),
          data: dist.offCounts,
          backgroundColor: 'rgba(76, 175, 80, 0.7)',
          borderColor: '#4caf50',
          borderWidth: 1,
          borderRadius: 4,
        },
      ],
    },
    options: {
      responsive: true,
      maintainAspectRatio: false,
      animation: { duration: 600, easing: 'easeOutQuart' },
      plugins: {
        legend: {
          position: 'bottom',
          labels: { font: { family: 'Consolas', size: 11 }, boxWidth: 10, padding: 10 },
        },
        title: { display: false },
      },
      scales: {
        x: {
          border: { color: grid, display: true },
          grid: { display: false },
          ticks: { font: { family: 'Consolas', size: 11 } },
        },
        y: {
          title: {
            display: true,
            text: t('chart.yAxisTimes'),
            font: { family: 'Consolas', size: 11 },
          },
          border: { color: grid, display: true },
          grid: { color: grid },
          beginAtZero: true,
          ticks: { font: { family: 'Consolas', size: 11 }, stepSize: 1 },
        },
      },
    },
  });
}

function renderMonthlyChart(): void {
  if (!hasItems.value || !isAll.value) {
    monthlyChart.destroy();
    return;
  }
  const md = monthlyData.value;
  const grid = getGridColor();
  monthlyChart.render({
    type: 'bar',
    data: {
      labels: md.map((d) => d.month),
      datasets: [
        {
          label: t('chart.labelMonthlyPulls'),
          data: md.map((d) => d.totalPulls),
          backgroundColor: 'rgba(255, 202, 40, 0.5)',
          borderColor: '#ffca28',
          borderWidth: 1,
          yAxisID: 'y',
        },
        {
          label: t('chart.label6StarCount'),
          data: md.map((d) => d.sixStarCount),
          type: 'line',
          borderColor: '#ffd54f',
          backgroundColor: '#ffca28',
          pointRadius: 4,
          pointHoverRadius: 6,
          tension: 0.3,
          yAxisID: 'y1',
        } as never,
        {
          label: t('chart.labelUp'),
          data: md.map((d) => d.upCount),
          type: 'line',
          borderColor: '#f44336',
          backgroundColor: '#f44336',
          pointRadius: 4,
          pointHoverRadius: 6,
          tension: 0.3,
          yAxisID: 'y1',
        } as never,
        {
          label: t('chart.labelOff'),
          data: md.map((d) => d.offCount),
          type: 'line',
          borderColor: '#4caf50',
          backgroundColor: '#4caf50',
          pointRadius: 4,
          pointHoverRadius: 6,
          tension: 0.3,
          yAxisID: 'y1',
        } as never,
      ],
    },
    options: {
      responsive: true,
      maintainAspectRatio: false,
      animation: { duration: 600, easing: 'easeOutQuart' },
      plugins: {
        legend: {
          position: 'bottom',
          labels: { font: { family: 'Consolas', size: 11 }, boxWidth: 10, padding: 10 },
        },
        title: { display: false },
      },
      scales: {
        x: {
          border: { color: grid, display: true },
          grid: { display: false },
          ticks: { font: { family: 'Consolas', size: 11 } },
        },
        y: {
          type: 'linear',
          position: 'left',
          beginAtZero: true,
          title: {
            display: true,
            text: t('chart.yAxisPulls'),
            font: { family: 'Consolas', size: 11 },
          },
          border: { color: grid, display: true },
          grid: { color: grid },
          ticks: { font: { family: 'Consolas', size: 11 } },
        },
        y1: {
          type: 'linear',
          position: 'right',
          beginAtZero: true,
          title: { display: true, text: '6★', font: { family: 'Consolas', size: 11 } },
          border: { color: grid, display: true },
          grid: { drawOnChartArea: false },
          ticks: { font: { family: 'Consolas', size: 11 }, stepSize: 1 },
        },
      },
    },
  });
}

function renderCumulativeOrWeaponChart(): void {
  if (!hasItems.value || !isAll.value || !hasCumulativePoints.value) {
    cumChart.destroy();
    return;
  }
  const grid = getGridColor();

  if (isWeapon.value && weaponCumulative.value) {
    const pts = weaponCumulative.value.points;
    const labels = pts.map((p) => p.claim);
    const actual = pts.map((p) => p.six);
    const poolNames = pts.map((p) => p.poolName);
    const sixThisClaim = pts.map((p) => p.sixThisClaim);

    cumChart.render({
      type: 'line',
      data: {
        labels,
        datasets: [
          {
            label: t('chart.labelCumulativeActual'),
            data: actual,
            borderColor: '#ffca28',
            backgroundColor: 'rgba(255, 202, 40, 0.12)',
            borderWidth: 2,
            pointRadius: 3,
            pointHoverRadius: 6,
            pointBackgroundColor: '#ffca28',
            tension: 0,
            fill: true,
          },
        ],
      },
      options: {
        responsive: true,
        maintainAspectRatio: false,
        animation: { duration: 600, easing: 'easeOutQuart' },
        interaction: { mode: 'index', intersect: false },
        plugins: {
          legend: {
            position: 'bottom',
            labels: { font: { family: 'Consolas', size: 11 }, boxWidth: 10, padding: 10 },
          },
          title: { display: false },
          tooltip: {
            callbacks: {
              title: (tipItems) => {
                const i = tipItems[0].dataIndex;
                const pool = poolNames[i];
                if (!pool) return t('chart.claimStart');
                return `${pool} · ${t('chart.claimNo')} ${tipItems[0].label}`;
              },
              label: (ctx) => {
                const i = ctx.dataIndex;
                const thisSix = sixThisClaim[i] ?? 0;
                const lines = [`${t('chart.labelCumulativeActual')}: ${ctx.parsed.y}`];
                if (i > 0) lines.push(`${t('chart.claimThisSix')}: ${thisSix}`);
                return lines;
              },
            },
          },
        },
        scales: {
          x: {
            type: 'linear',
            title: {
              display: true,
              text: t('chart.xAxisClaims'),
              font: { family: 'Consolas', size: 11 },
            },
            border: { color: grid, display: true },
            grid: { display: false },
            ticks: { font: { family: 'Consolas', size: 11 }, stepSize: 1, maxTicksLimit: 20 },
          },
          y: {
            title: {
              display: true,
              text: t('chart.yAxis6Count'),
              font: { family: 'Consolas', size: 11 },
            },
            border: { color: grid, display: true },
            grid: { color: grid },
            beginAtZero: true,
            ticks: { font: { family: 'Consolas', size: 11 }, stepSize: 1 },
          },
        },
      },
    });
    return;
  }

  // Character cumulative curve
  const data = charCumulative.value;
  if (!data) return;
  const mainPoints = data.main;
  const rerunPoints = data.rerun;
  const hasMain = mainPoints.length > 1;
  const hasRerun = rerunPoints.length > 1;
  const mainEnd = hasMain ? mainPoints[mainPoints.length - 1].pull + data.mainTail : 0;
  const rerunEnd = hasRerun ? rerunPoints[rerunPoints.length - 1].pull + data.rerunTail : 0;
  const axisMax = Math.max(mainEnd, rerunEnd);
  const axis = Array.from({ length: axisMax + 1 }, (_, i) => i);

  const expectMap = new Map(calculateExpectedCurve(axisMax, false).map((e) => [e.pull, e.expect]));
  const expected = axis.map((pull) => expectMap.get(pull) ?? expectMap.get(axisMax) ?? 0);

  const toSeries = (points: { pull: number; six: number }[], tail: number) => {
    if (points.length < 2) return axis.map(() => null);
    const byPull = new Map(points.map((p) => [p.pull, p.six]));
    const last = points[points.length - 1];
    return axis.map((pull) => {
      if (byPull.has(pull)) return byPull.get(pull)!;
      if (tail > 0 && pull === last.pull + tail) return last.six;
      return null;
    });
  };

  cumChart.render({
    type: 'line',
    data: {
      labels: axis,
      datasets: [
        {
          label: t('chart.labelCumulativeMain'),
          data: toSeries(mainPoints, data.mainTail),
          borderColor: '#ffca28',
          backgroundColor: 'rgba(255, 202, 40, 0.12)',
          borderWidth: 2,
          pointRadius: 2.5,
          pointHoverRadius: 5,
          pointBackgroundColor: '#ffca28',
          tension: 0,
          fill: true,
          spanGaps: true,
        },
        {
          label: t('chart.labelCumulativeExpect'),
          data: expected,
          borderColor: grid,
          borderWidth: 1.5,
          borderDash: [5, 4],
          pointRadius: 0,
          tension: 0,
          fill: false,
        },
        {
          label: t('chart.labelCumulativeRerun'),
          data: toSeries(rerunPoints, data.rerunTail),
          borderColor: '#4fc3f7',
          backgroundColor: 'rgba(79, 195, 247, 0.10)',
          borderWidth: 2,
          pointRadius: 2.5,
          pointHoverRadius: 5,
          pointBackgroundColor: '#4fc3f7',
          tension: 0,
          fill: true,
          spanGaps: true,
        },
      ],
    },
    options: {
      responsive: true,
      maintainAspectRatio: false,
      animation: { duration: 600, easing: 'easeOutQuart' },
      interaction: { mode: 'index', intersect: false },
      plugins: {
        legend: {
          position: 'bottom',
          labels: { font: { family: 'Consolas', size: 11 }, boxWidth: 10, padding: 10 },
        },
        title: { display: false },
        tooltip: {
          filter: (item) => item.parsed.y !== null,
          callbacks: {
            title: (tipItems) =>
              `${t('chart.cumulativeAt')} ${tipItems[0].label} ${t('chart.pullsUnit')}`,
            label: (ctx) => `${ctx.dataset.label}: ${Number(ctx.parsed.y).toFixed(2)}`,
          },
        },
      },
      scales: {
        x: {
          type: 'linear',
          title: {
            display: true,
            text: t('chart.xAxisPulls'),
            font: { family: 'Consolas', size: 11 },
          },
          border: { color: grid, display: true },
          grid: { display: false },
          ticks: { font: { family: 'Consolas', size: 11 }, maxTicksLimit: 12 },
        },
        y: {
          title: {
            display: true,
            text: t('chart.yAxis6Count'),
            font: { family: 'Consolas', size: 11 },
          },
          border: { color: grid, display: true },
          grid: { color: grid },
          beginAtZero: true,
          ticks: { font: { family: 'Consolas', size: 11 }, stepSize: 5 },
        },
      },
    },
  });
}

function renderAllCharts(): void {
  nextTick(() => {
    renderPityChart();
    renderMonthlyChart();
    renderCumulativeOrWeaponChart();
  });
}

onMounted(() => {
  renderAllCharts();
});

watch([items, isAll, isWeapon, () => appStore.themeVersion], () => {
  renderAllCharts();
});
</script>

<template>
  <div class="stats-panel">
    <!-- Top Summary Cards -->
    <div v-if="hasItems" class="stats-cards-row">
      <div class="stats-card">
        <div class="stats-card-label">{{ t('stats.avgPity') }}</div>
        <div class="stats-card-value">{{ avgResult.avgPity }}</div>
        <div class="stats-card-sub">{{ avgSubText }}</div>
        <div class="stats-card__info-anchor">
          <InfoPopover
            :head="t('stats.avgPityInfoHead')"
            :rows="avgInfoRows"
            :desc-html="t('stats.avgPityInfoDesc')"
            align="right"
          />
        </div>
      </div>

      <div class="stats-card">
        <div class="stats-card-label">{{ t('stats.maxDrought') }}</div>
        <div class="stats-card-value">{{ droughtResult.maxDrought }}</div>
        <div class="stats-card-sub">
          {{ t('stats.currentDrought', { count: droughtResult.currentDrought }) }}
        </div>
        <div class="stats-card__info-anchor">
          <InfoPopover
            :head="t('stats.droughtInfoHead')"
            :rows="droughtInfoRows"
            :desc-html="t('stats.droughtInfoDesc')"
            align="right"
          />
        </div>
      </div>
    </div>

    <!-- Charts -->
    <div class="stats-charts">
      <!-- Pity Distribution -->
      <div class="stats-chart-box">
        <div class="stats-chart-title">
          <span>{{ t('stats.pityDistribution') }}</span>
          <InfoPopover
            :head="t('stats.pityDistInfoHead')"
            :rows="pityDistInfoRows"
            :desc-html="t('stats.pityDistInfoDesc')"
          />
        </div>
        <div class="stats-chart-body">
          <canvas v-if="hasItems" ref="pityCanvasRef"></canvas>
          <div v-else class="stats-chart-empty">{{ t('stats.noData') }}</div>
        </div>
      </div>

      <!-- Monthly Trend (ALL mode) -->
      <div v-if="hasItems && isAll" class="stats-chart-box">
        <div class="stats-chart-title">
          <span>{{ t('stats.monthlyTrend') }}</span>
          <InfoPopover
            :head="t('stats.monthlyInfoHead')"
            :rows="monthlyInfoRows"
            :desc-html="t('stats.monthlyInfoDesc')"
          />
        </div>
        <div class="stats-chart-body">
          <canvas ref="monthlyCanvasRef"></canvas>
        </div>
      </div>

      <!-- Cumulative 6★ Curve (ALL mode) -->
      <div v-if="hasItems && isAll" class="stats-chart-box">
        <div class="stats-chart-title">
          <span>{{ t('stats.cumulative') }}</span>
          <InfoPopover
            :head="t('stats.cumulativeInfoHead')"
            :rows="cumulativeInfoRows"
            :desc-html="t('stats.cumulativeFormula')"
          />
        </div>
        <div class="stats-chart-body">
          <canvas v-if="hasCumulativePoints" ref="cumCanvasRef"></canvas>
          <div v-else class="stats-chart-empty">{{ t('stats.noData') }}</div>
        </div>
      </div>
    </div>

    <!-- Bottom Tables / Profiles -->
    <div v-if="hasItems" class="stats-charts">
      <!-- UP Hit Records Table (ALL mode) -->
      <div v-if="isAll" class="stats-chart-box stats-chart-box--compact">
        <div class="stats-chart-title">
          <span>{{ t('stats.upHitRecord') }}</span>
          <InfoPopover
            :head="t('stats.upHitRecordInfoHead')"
            :rows="upHitInfoRows"
            :desc-html="t('stats.upHitRecordInfoDesc')"
          />
        </div>
        <div class="stats-chart-body stats-chart-body--block">
          <table v-if="sortedUpHitRecords.length > 0" class="up-hit-record-table">
            <thead>
              <tr>
                <th
                  v-for="col in upHitCols"
                  :key="col.key"
                  class="up-hit-record-table__sort"
                  :class="{ sorted: sortKey === col.key }"
                  :style="{ textAlign: col.align }"
                  @click="toggleUpSort(col.key)"
                >
                  {{ col.label }}{{ sortKey === col.key ? (sortAsc ? ' ▲' : ' ▼') : '' }}
                </th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="rec in sortedUpHitRecords" :key="rec.poolName">
                <td class="up-hit-record-table__name" style="text-align: left">
                  <div class="up-hit-record-table__name-cell">
                    <AssetIcon
                      :src="metaStore.getItemIconUrl(dataType, undefined, rec.upName)"
                      :name="rec.upName"
                      :rarity="6"
                      :size="20"
                    />
                    <span>{{ rec.upName }}</span>
                  </div>
                </td>
                <td
                  class="up-hit-record-table__pools"
                  style="text-align: left"
                  :title="formatPoolLabel(rec.poolName)"
                >
                  {{ formatPoolLabel(rec.poolName) }}
                </td>
                <td style="text-align: center">{{ rec.pulls }}</td>
                <td style="text-align: center">{{ rec.sixStarCount }}</td>
                <td
                  style="text-align: center"
                  :class="{
                    'up-hit-record-table__rate-best': rec.rate === bestUpRate,
                    'up-hit-record-table__rate-worst':
                      rec.rate === worstUpRate && bestUpRate !== worstUpRate,
                  }"
                >
                  {{ rec.rate }}%
                </td>
                <td style="text-align: center">{{ rec.avgPity }}</td>
                <td style="text-align: center">{{ rec.offRate }}%</td>
                <td
                  style="text-align: center"
                  :class="{
                    'up-hit-record-table__deepest-max':
                      rec.deepest === deepestMax && deepestMax > 0,
                  }"
                >
                  {{ rec.deepest }}
                </td>
              </tr>
            </tbody>
          </table>
          <div v-else class="stats-chart-empty">{{ t('stats.upHitRecordEmpty') }}</div>
        </div>
      </div>

      <!-- Single Pool Profile & Rarity Stack -->
      <template v-else>
        <div class="stats-chart-box stats-chart-box--compact">
          <div class="stats-chart-title">{{ t('stats.poolProfile') }}</div>
          <div class="stats-chart-body stats-chart-body--block">
            <div v-if="singlePoolProfile" class="pool-slice">
              <div class="ps-head">
                <span class="ps-name">{{ formatPoolLabel(singlePoolProfile.poolName) }}</span>
                <span class="ps-meta">
                  {{
                    t('stats.profileMeta', {
                      total: singlePoolProfile.total,
                      deepest: singlePoolProfile.deepest,
                    })
                  }}
                </span>
              </div>

              <div class="ps-stack">
                <div
                  v-for="(c, idx) in singlePoolProfile.cycles"
                  :key="idx"
                  class="ps-row"
                >
                  <span class="ps-idx">#{{ idx + 1 }}</span>
                  <span class="ps-track">
                    <span
                      class="ps-fill-bar"
                      :class="{ up: c.isUp }"
                      :style="{ width: `${((c.pity / singleProfileMaxPity) * 100).toFixed(1)}%` }"
                    ></span>
                  </span>
                  <span class="ps-item" :class="{ up: c.isUp }">
                    <AssetIcon
                      :src="metaStore.getItemIconUrl(dataType, c.id, c.name)"
                      :name="c.name"
                      :rarity="6"
                      :size="20"
                    />
                    <span class="ps-item__name" :title="c.name">{{ c.name }}</span>
                    <span v-if="c.isUp" class="ps-badge ps-badge--up">
                      {{ t('stats.profileUp') }}
                    </span>
                    <span v-if="c.isNew" class="ps-badge ps-badge--new">
                      {{ t('stats.profileNew') }}
                    </span>
                  </span>
                  <span class="ps-count" :class="{ hi: c.pity >= PITY_BOOST_START }">
                    {{ c.pity }}
                  </span>
                </div>

                <div v-if="singlePoolProfile.tail > 0" class="ps-row">
                  <span class="ps-idx">—</span>
                  <span class="ps-track">
                    <span
                      class="ps-fill-bar current"
                      :style="{
                        width: `${((singlePoolProfile.tail / singleProfileMaxPity) * 100).toFixed(1)}%`,
                      }"
                    ></span>
                  </span>
                  <span class="ps-item current">{{ t('stats.profileOngoing') }}</span>
                  <span class="ps-count dim">{{ singlePoolProfile.tail }}</span>
                </div>
              </div>

              <div class="ps-sum">
                <span>
                  {{ t('stats.profileTotal') }} <b>{{ singlePoolProfile.total }}</b>
                </span>
                <span>
                  {{ t('stats.profileDrops') }} <b>{{ singlePoolProfile.cycles.length }}</b>
                </span>
                <span>
                  {{ t('stats.profileUpCount') }} <b>{{ singleProfileUpCount }}</b>
                </span>
                <span>
                  {{ t('stats.profileDeepest') }} <b>{{ singlePoolProfile.deepest }}</b>
                </span>
              </div>
            </div>
            <div v-else class="stats-chart-empty">{{ t('stats.noData') }}</div>
          </div>
        </div>

        <div class="stats-chart-box stats-chart-box--compact">
          <div class="stats-chart-title">{{ t('stats.rarityStack') }}</div>
          <div class="stats-chart-body stats-chart-body--block">
            <div v-if="singleRarityStack" class="spp-row">
              <span class="spp-name">{{ formatPoolLabel(singleRarityStack.poolName) }}</span>
              <div class="spp-bar">
                <div class="spp-seg spp-6" :style="{ width: `${singleRarityStack.p6}%` }">
                  {{ singleRarityStack.p6 >= 8 ? `6★ ${singleRarityStack.p6}%` : '' }}
                </div>
                <div class="spp-seg spp-5" :style="{ width: `${singleRarityStack.p5}%` }">
                  {{ singleRarityStack.p5 >= 8 ? `5★ ${singleRarityStack.p5}%` : '' }}
                </div>
                <div class="spp-seg spp-4" :style="{ width: `${singleRarityStack.p4}%` }">
                  {{ singleRarityStack.p4 >= 8 ? `4★ ${singleRarityStack.p4}%` : '' }}
                </div>
              </div>
              <span class="spp-total">{{ singleRarityStack.total }}</span>
            </div>
            <div v-else class="stats-chart-empty">{{ t('stats.noData') }}</div>
          </div>
        </div>
      </template>
    </div>
  </div>
</template>
