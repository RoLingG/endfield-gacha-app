<script setup lang="ts">
import { ref, computed, watch, onMounted, nextTick } from 'vue';
import type { Chart, ChartType } from 'chart.js';
import { useAppStore } from '@/stores/app';
import { useEndFieldStore } from '@/stores/endfield';
import { useMetadataStore } from '@/stores/metadata';
import { useChart } from '@/composables/useChart';
import {
  CHART_FONT_FAMILY,
  applyIndustrialTooltipTheme,
  createChartLegend,
  createCrosshairPlugin,
  createIndustrialTooltip,
  createSoftPityZonePlugin,
  getChartThemePalette,
  type ChartThemePalette,
} from '@/utils/chartTheme';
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

// UP 命中战绩表排序状态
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

function getActivePalette(): ChartThemePalette {
  return getChartThemePalette(appStore.theme);
}

// ---- 顶部汇总指标卡片 ----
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

// ---- 图表数据计算 ----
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

// ---- UP 命中战绩表（全池模式）----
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

// ---- 单池剖面与星级堆叠（单池模式）----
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

// ---- Chart.js 图表渲染 ----
function renderPityChart(): void {
  if (!hasItems.value) {
    pityChart.destroy();
    return;
  }
  const dist = pityDist.value;
  const palette = getActivePalette();
  const totalSix = dist.counts.reduce((sum, v) => sum + v, 0);
  const axisFont = { family: CHART_FONT_FAMILY, size: 11 };

  pityChart.render({
    type: 'bar',
    data: {
      labels: dist.labels,
      datasets: [
        {
          label: t('chart.labelTotal'),
          data: dist.counts,
          backgroundColor: [...palette.pityBars],
          borderColor: [...palette.pityBars],
          borderWidth: 1,
          borderRadius: 3,
        },
        {
          label: t('chart.labelUp'),
          data: dist.upCounts,
          backgroundColor: palette.upFill,
          borderColor: palette.upStroke,
          borderWidth: 1,
          borderRadius: 3,
        },
        {
          label: t('chart.labelOff'),
          data: dist.offCounts,
          backgroundColor: palette.offFill,
          borderColor: palette.offStroke,
          borderWidth: 1,
          borderRadius: 3,
        },
      ],
    },
    options: {
      responsive: true,
      maintainAspectRatio: false,
      animation: { duration: 600, easing: 'easeOutQuart' },
      interaction: { mode: 'index', intersect: false },
      plugins: {
        legend: createChartLegend(palette),
        title: { display: false },
        tooltip: createIndustrialTooltip<'bar'>(palette, {
          callbacks: {
            title: (tipItems) => {
              const unit = isWeapon.value ? t('chart.itemsUnit') : t('chart.pullsUnit');
              return `${tipItems[0]?.label ?? ''} ${unit}`;
            },
            label: (ctx) => {
              const val = Number(ctx.parsed.y) || 0;
              const pct = totalSix > 0 ? ((val / totalSix) * 100).toFixed(1) : '0.0';
              return ` ${ctx.dataset.label}: ${val} (${pct}%)`;
            },
          },
        }),
      },
      scales: {
        x: {
          border: { color: palette.axisBorder, display: true },
          grid: { display: false },
          ticks: { color: palette.axisText, font: axisFont },
        },
        y: {
          title: {
            display: true,
            text: t('chart.yAxisTimes'),
            color: palette.axisText,
            font: axisFont,
          },
          border: { color: palette.axisBorder, display: true },
          grid: { color: palette.grid },
          beginAtZero: true,
          ticks: { color: palette.axisText, font: axisFont, stepSize: 1 },
        },
      },
    },
    plugins: [
      createSoftPityZonePlugin(
        () => appStore.theme,
        () => !isWeapon.value,
        t('chart.softPityZone'),
      ),
    ],
  });
}

function renderMonthlyChart(): void {
  if (!hasItems.value || !isAll.value) {
    monthlyChart.destroy();
    return;
  }
  const md = monthlyData.value;
  const palette = getActivePalette();
  const axisFont = { family: CHART_FONT_FAMILY, size: 11 };
  const unit = t('chart.pullsUnit');

  monthlyChart.render({
    type: 'bar',
    data: {
      labels: md.map((d) => d.month),
      datasets: [
        {
          label: t('chart.labelMonthlyPulls'),
          data: md.map((d) => d.totalPulls),
          backgroundColor: palette.monthlyBarFill,
          hoverBackgroundColor: palette.monthlyBarHover,
          borderColor: palette.monthlyBarBorder,
          borderWidth: 1,
          borderRadius: 3,
          yAxisID: 'y',
        },
        {
          label: t('chart.label6StarCount'),
          data: md.map((d) => d.sixStarCount),
          type: 'line',
          borderColor: palette.sixLine,
          backgroundColor: palette.sixLine,
          borderWidth: 2,
          pointRadius: 3.5,
          pointHoverRadius: 5.5,
          tension: 0.3,
          yAxisID: 'y1',
        } as never,
        {
          label: t('chart.labelUp'),
          data: md.map((d) => d.upCount),
          type: 'line',
          borderColor: palette.upStroke,
          backgroundColor: palette.upStroke,
          borderWidth: 2,
          pointRadius: 3.5,
          pointHoverRadius: 5.5,
          tension: 0.3,
          yAxisID: 'y1',
        } as never,
        {
          label: t('chart.labelOff'),
          data: md.map((d) => d.offCount),
          type: 'line',
          borderColor: palette.offStroke,
          backgroundColor: palette.offStroke,
          borderWidth: 2,
          pointRadius: 3.5,
          pointHoverRadius: 5.5,
          tension: 0.3,
          yAxisID: 'y1',
        } as never,
      ],
    },
    options: {
      responsive: true,
      maintainAspectRatio: false,
      animation: { duration: 600, easing: 'easeOutQuart' },
      interaction: { mode: 'index', intersect: false },
      plugins: {
        legend: createChartLegend(palette),
        title: { display: false },
        tooltip: createIndustrialTooltip<'bar'>(palette, {
          callbacks: {
            label: (ctx) => {
              const val = Number(ctx.parsed.y) || 0;
              const suffix = ctx.datasetIndex === 0 ? unit : '';
              return ` ${ctx.dataset.label}: ${val}${suffix}`;
            },
          },
        }),
      },
      scales: {
        x: {
          border: { color: palette.axisBorder, display: true },
          grid: { display: false },
          ticks: { color: palette.axisText, font: axisFont },
        },
        y: {
          type: 'linear',
          position: 'left',
          beginAtZero: true,
          title: {
            display: true,
            text: t('chart.yAxisPulls'),
            color: palette.axisText,
            font: axisFont,
          },
          border: { color: palette.axisBorder, display: true },
          grid: { color: palette.grid },
          ticks: { color: palette.axisText, font: axisFont },
        },
        y1: {
          type: 'linear',
          position: 'right',
          beginAtZero: true,
          title: { display: true, text: '6★', color: palette.axisText, font: axisFont },
          border: { color: palette.axisBorder, display: true },
          grid: { drawOnChartArea: false },
          ticks: { color: palette.axisText, font: axisFont, stepSize: 1 },
        },
      },
    },
    // 纵向准线以数据集 0（月度抽数矩形柱）顶部为上限，避免穿透至空白区顶部
    plugins: [createCrosshairPlugin<'bar'>(() => appStore.theme, 0)],
  });
}

function renderCumulativeOrWeaponChart(): void {
  if (!hasItems.value || !isAll.value || !hasCumulativePoints.value) {
    cumChart.destroy();
    return;
  }
  const palette = getActivePalette();
  const axisFont = { family: CHART_FONT_FAMILY, size: 11 };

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
            borderColor: palette.cumMainStroke,
            backgroundColor: palette.cumMainFill,
            borderWidth: 2,
            pointRadius: 3,
            pointHoverRadius: 6,
            pointBackgroundColor: palette.cumMainStroke,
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
          legend: createChartLegend(palette),
          title: { display: false },
          tooltip: createIndustrialTooltip<'line'>(palette, {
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
                const lines = [` ${t('chart.labelCumulativeActual')}: ${ctx.parsed.y}`];
                if (i > 0) lines.push(` ${t('chart.claimThisSix')}: ${thisSix}`);
                return lines;
              },
            },
          }),
        },
        scales: {
          x: {
            type: 'linear',
            title: {
              display: true,
              text: t('chart.xAxisClaims'),
              color: palette.axisText,
              font: axisFont,
            },
            border: { color: palette.axisBorder, display: true },
            grid: { display: false },
            ticks: { color: palette.axisText, font: axisFont, stepSize: 1, maxTicksLimit: 20 },
          },
          y: {
            title: {
              display: true,
              text: t('chart.yAxis6Count'),
              color: palette.axisText,
              font: axisFont,
            },
            border: { color: palette.axisBorder, display: true },
            grid: { color: palette.grid },
            beginAtZero: true,
            ticks: { color: palette.axisText, font: axisFont, stepSize: 1 },
          },
        },
      },
      plugins: [createCrosshairPlugin<'line'>(() => appStore.theme, 'activeTop')],
    });
    return;
  }

  // 角色池累计 6★ 曲线（含理论期望参考线及复刻链）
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
          borderColor: palette.cumMainStroke,
          backgroundColor: palette.cumMainFill,
          borderWidth: 2,
          pointRadius: 2.5,
          pointHoverRadius: 5,
          pointBackgroundColor: palette.cumMainStroke,
          tension: 0,
          fill: true,
          spanGaps: true,
        },
        {
          label: t('chart.labelCumulativeExpect'),
          data: expected,
          borderColor: palette.cumExpectStroke,
          borderWidth: 1.5,
          borderDash: [5, 4],
          pointRadius: 0,
          pointHoverRadius: 4,
          pointHoverBackgroundColor: palette.cumExpectStroke,
          tension: 0,
          fill: false,
        },
        {
          label: t('chart.labelCumulativeRerun'),
          data: toSeries(rerunPoints, data.rerunTail),
          borderColor: palette.cumRerunStroke,
          backgroundColor: palette.cumRerunFill,
          borderWidth: 2,
          pointRadius: 2.5,
          pointHoverRadius: 5,
          pointBackgroundColor: palette.cumRerunStroke,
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
      // 指针进入出货节点 ±32px 水平范围时自动吸附锁定，便于直接对比实际与期望值
      interaction: { mode: 'endfieldSnap', intersect: false },
      plugins: {
        legend: createChartLegend(palette),
        title: { display: false },
        tooltip: createIndustrialTooltip<'line'>(palette, {
          filter: (item) => item.parsed.y !== null,
          callbacks: {
            title: (tipItems) =>
              `${t('chart.cumulativeAt')} ${tipItems[0].label} ${t('chart.pullsUnit')}`,
            label: (ctx) => ` ${ctx.dataset.label}: ${Number(ctx.parsed.y).toFixed(2)}`,
            footer: (tipItems) => {
              const expectItem = tipItems.find((item) => item.datasetIndex === 1);
              const actualItems = tipItems.filter(
                (item) => item.datasetIndex === 0 || item.datasetIndex === 2,
              );
              if (!expectItem || actualItems.length === 0) return '';
              const expectVal = Number(expectItem.parsed.y) || 0;
              return actualItems.map((item) => {
                const diff = (Number(item.parsed.y) || 0) - expectVal;
                const sign = diff > 0 ? '+' : '';
                const verdict =
                  Math.abs(diff) < 0.05
                    ? t('chart.deltaFlat')
                    : diff > 0
                      ? t('chart.deltaLucky')
                      : t('chart.deltaUnlucky');
                const prefix =
                  actualItems.length > 1 ? `${item.dataset.label} ` : `${t('chart.deltaPrefix')} `;
                return `${prefix}${sign}${diff.toFixed(2)} (${verdict})`;
              });
            },
          },
        }),
      },
      scales: {
        x: {
          type: 'linear',
          title: {
            display: true,
            text: t('chart.xAxisPulls'),
            color: palette.axisText,
            font: axisFont,
          },
          border: { color: palette.axisBorder, display: true },
          grid: { display: false },
          ticks: { color: palette.axisText, font: axisFont, maxTicksLimit: 12 },
        },
        y: {
          title: {
            display: true,
            text: t('chart.yAxis6Count'),
            color: palette.axisText,
            font: axisFont,
          },
          border: { color: palette.axisBorder, display: true },
          grid: { color: palette.grid },
          beginAtZero: true,
          ticks: { color: palette.axisText, font: axisFont, stepSize: 5 },
        },
      },
    },
    plugins: [createCrosshairPlugin<'line'>(() => appStore.theme, 'activeTop')],
  });
}

/** 原地刷新直角坐标系图表的图例、Tooltip 与坐标轴昼夜配色 */
function applyCartesianChrome<TType extends ChartType>(
  instance: Chart<TType>,
  palette: ChartThemePalette,
): void {
  const opts = instance.options;
  if (!opts) return;

  const legendLabels = opts.plugins?.legend?.labels;
  if (legendLabels) {
    legendLabels.color = palette.legendText;
  }
  applyIndustrialTooltipTheme(opts.plugins?.tooltip, palette);

  const scales = opts.scales;
  if (!scales) return;
  for (const key of Object.keys(scales)) {
    const scale = scales[key] as
      | {
          border?: { color?: string };
          grid?: { color?: string };
          ticks?: { color?: string };
          title?: { color?: string };
        }
      | undefined;
    if (!scale) continue;
    if (scale.border) scale.border.color = palette.axisBorder;
    if (scale.grid && key !== 'x' && key !== 'y1') scale.grid.color = palette.grid;
    if (scale.ticks) scale.ticks.color = palette.axisText;
    if (scale.title) scale.title.color = palette.axisText;
  }
}

/** 同步刷新统计页全部图表的主题配色并跳过重绘动画，确保与 View Transition 无缝衔接 */
function applyChartsTheme(): void {
  const palette = getActivePalette();

  const pity = pityChart.chart.value;
  if (pity) {
    const [dsTotal, dsUp, dsOff] = pity.data.datasets;
    if (dsTotal) {
      dsTotal.backgroundColor = [...palette.pityBars];
      dsTotal.borderColor = [...palette.pityBars];
    }
    if (dsUp) {
      dsUp.backgroundColor = palette.upFill;
      dsUp.borderColor = palette.upStroke;
    }
    if (dsOff) {
      dsOff.backgroundColor = palette.offFill;
      dsOff.borderColor = palette.offStroke;
    }
    applyCartesianChrome(pity, palette);
    pity.update('none');
  }

  const monthly = monthlyChart.chart.value;
  if (monthly) {
    const [dsBar, dsSix, dsUp, dsOff] = monthly.data.datasets;
    if (dsBar) {
      dsBar.backgroundColor = palette.monthlyBarFill;
      dsBar.hoverBackgroundColor = palette.monthlyBarHover;
      dsBar.borderColor = palette.monthlyBarBorder;
    }
    if (dsSix) {
      dsSix.borderColor = palette.sixLine;
      dsSix.backgroundColor = palette.sixLine;
    }
    if (dsUp) {
      dsUp.borderColor = palette.upStroke;
      dsUp.backgroundColor = palette.upStroke;
    }
    if (dsOff) {
      dsOff.borderColor = palette.offStroke;
      dsOff.backgroundColor = palette.offStroke;
    }
    applyCartesianChrome(monthly, palette);
    monthly.update('none');
  }

  const cum = cumChart.chart.value;
  if (cum) {
    const [dsMain, dsExpect, dsRerun] = cum.data.datasets;
    if (dsMain) {
      dsMain.borderColor = palette.cumMainStroke;
      dsMain.backgroundColor = palette.cumMainFill;
      dsMain.pointBackgroundColor = palette.cumMainStroke;
    }
    if (dsExpect) {
      dsExpect.borderColor = palette.cumExpectStroke;
      dsExpect.pointHoverBackgroundColor = palette.cumExpectStroke;
    }
    if (dsRerun) {
      dsRerun.borderColor = palette.cumRerunStroke;
      dsRerun.backgroundColor = palette.cumRerunFill;
      dsRerun.pointBackgroundColor = palette.cumRerunStroke;
    }
    applyCartesianChrome(cum, palette);
    cum.update('none');
  }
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

watch([items, isAll, isWeapon], () => {
  renderAllCharts();
});

// 同步响应主题切换，确保在 View Transition 采集新帧快照前完成画布重绘
watch(
  () => appStore.themeVersion,
  () => {
    applyChartsTheme();
  },
  { flush: 'sync' },
);
</script>

<template>
  <div class="stats-panel">
    <!-- 顶部指标摘要卡 -->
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

    <!-- 统计图表区 -->
    <div class="stats-charts">
      <!-- 出货水位区间分布 -->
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

      <!-- 月度抽卡趋势（全池模式） -->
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

      <!-- 累计 6★ 曲线（全池模式） -->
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

    <!-- 底部战绩表 / 单池剖面区 -->
    <div v-if="hasItems" class="stats-charts">
      <!-- UP 命中战绩表（全池模式） -->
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
            <colgroup>
              <col class="up-hit-col--name" />
              <col class="up-hit-col--pool" />
              <col class="up-hit-col--num" />
              <col class="up-hit-col--num-sm" />
              <col class="up-hit-col--num" />
              <col class="up-hit-col--num" />
              <col class="up-hit-col--num" />
              <col class="up-hit-col--num" />
            </colgroup>
            <thead>
              <tr>
                <th
                  v-for="col in upHitCols"
                  :key="col.key"
                  class="up-hit-record-table__sort"
                  :class="[`col-${col.align}`, { sorted: sortKey === col.key }]"
                  @click="toggleUpSort(col.key)"
                >
                  {{ col.label }}{{ sortKey === col.key ? (sortAsc ? ' ▲' : ' ▼') : '' }}
                </th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="rec in sortedUpHitRecords" :key="rec.poolName">
                <td class="up-hit-record-table__name col-left">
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
                  class="up-hit-record-table__pools col-left"
                  :title="formatPoolLabel(rec.poolName)"
                >
                  {{ formatPoolLabel(rec.poolName) }}
                </td>
                <td class="col-center">{{ rec.pulls }}</td>
                <td class="col-center">{{ rec.sixStarCount }}</td>
                <td
                  class="col-center"
                  :class="{
                    'up-hit-record-table__rate-best': rec.rate === bestUpRate,
                    'up-hit-record-table__rate-worst':
                      rec.rate === worstUpRate && bestUpRate !== worstUpRate,
                  }"
                >
                  {{ rec.rate }}%
                </td>
                <td class="col-center">{{ rec.avgPity }}</td>
                <td class="col-center">{{ rec.offRate }}%</td>
                <td
                  class="col-center"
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

      <!-- 单池出货剖面与星级占比（单池模式） -->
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
                <div
                  class="spp-seg spp-6"
                  :style="{ width: `${singleRarityStack.p6}%` }"
                  :title="`6★ · ${singleRarityStack.six} (${singleRarityStack.p6}%)`"
                >
                  {{ singleRarityStack.p6 >= 8 ? `6★ ${singleRarityStack.p6}%` : '' }}
                </div>
                <div
                  class="spp-seg spp-5"
                  :style="{ width: `${singleRarityStack.p5}%` }"
                  :title="`5★ · ${singleRarityStack.five} (${singleRarityStack.p5}%)`"
                >
                  {{ singleRarityStack.p5 >= 8 ? `5★ ${singleRarityStack.p5}%` : '' }}
                </div>
                <div
                  class="spp-seg spp-4"
                  :style="{ width: `${singleRarityStack.p4}%` }"
                  :title="`4★ · ${singleRarityStack.four} (${singleRarityStack.p4}%)`"
                >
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
