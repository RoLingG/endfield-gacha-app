import {
  Interaction,
  type ChartType,
  type InteractionItem,
  type InteractionModeFunction,
  type Plugin,
  type TooltipCallbacks,
  type TooltipOptions,
} from 'chart.js';
import type { ThemeMode } from '@/types/game';

declare module 'chart.js' {
  interface InteractionModeMap {
    endfieldSnap: InteractionModeFunction;
  }
}

/** 累计曲线节点水平吸附半径（像素） */
const NODE_SNAP_RADIUS_PX = 32;

/**
 * 注册稀疏节点范围吸附交互模式：
 * 指针进入任意实际出货节点（含稀疏数据的曲线）水平吸附范围内时，自动锁定到最近节点并同步带出同 X 轴坐标的理论期望点；
 * 超出吸附范围时回退为标准 `index` 模式，保证空白区间仍可平滑查看期望曲线。
 */
Interaction.modes.endfieldSnap = function endfieldSnap(chart, e, options, useFinalPosition) {
  if (typeof e.x !== 'number' || typeof e.y !== 'number') return [];
  const { chartArea } = chart;
  if (
    !chartArea ||
    e.x < chartArea.left - 4 ||
    e.x > chartArea.right + 4 ||
    e.y < chartArea.top ||
    e.y > chartArea.bottom
  ) {
    return [];
  }

  const visibleMetas = chart.getSortedVisibleDatasetMetas();
  let snappedIndex = -1;
  let minDist = NODE_SNAP_RADIUS_PX;

  for (const meta of visibleMetas) {
    const data = meta.data;
    if (!data?.length) continue;
    const hasSkipped = data.some((el) => Boolean(
        (el as { skip?: boolean }).skip
    ));
    if (!hasSkipped) continue;

    for (let i = 0; i < data.length; i++) {
      const el = data[i];
      if (!el || (el as { skip?: boolean }).skip || typeof el.x !== 'number') continue;
      const dist = Math.abs(el.x - e.x);
      if (dist <= minDist) {
        minDist = dist;
        snappedIndex = i;
      }
    }
  }

  if (snappedIndex < 0) {
    return Interaction.modes.index(chart, e, options, useFinalPosition);
  }

  const items: InteractionItem[] = [];
  for (const meta of visibleMetas) {
    const el = meta.data[snappedIndex];
    if (el && !(el as { skip?: boolean }).skip) {
      items.push({
        element: el,
        datasetIndex: meta.index,
        index: snappedIndex,
      });
    }
  }
  return items;
};

/** 图表统一使用的等宽字体栈（更纱等宽拉丁 + 更纱黑体 SC） */
export const CHART_FONT_FAMILY =
  "'Sarasa Mono Latin', 'Sarasa UI SC', 'Consolas', 'Microsoft YaHei UI', monospace";

/** 昼夜主题下的全站图表色板 */
export interface ChartThemePalette {
  rarityColors: [string, string, string];
  rarityHoverColors: [string, string, string];
  innerRing: string;
  textMain: string;
  textMuted: string;
  axisText: string;
  legendText: string;
  grid: string;
  axisBorder: string;
  crosshair: string;
  softPityFill: string;
  softPityBorder: string;
  softPityText: string;
  tooltipBg: string;
  tooltipBorder: string;
  tooltipTitle: string;
  pityBars: string[];
  upFill: string;
  upStroke: string;
  offFill: string;
  offStroke: string;
  monthlyBarFill: string;
  monthlyBarHover: string;
  monthlyBarBorder: string;
  sixLine: string;
  cumMainStroke: string;
  cumMainFill: string;
  cumRerunStroke: string;
  cumRerunFill: string;
  cumExpectStroke: string;
}

const CHART_PALETTES: Record<ThemeMode, ChartThemePalette> = {
  night: {
    rarityColors: ['#ff7a1a', '#f5c828', '#9d6cff'],
    rarityHoverColors: ['#ff9442', '#ffdb58', '#b38aff'],
    innerRing: 'rgba(255, 255, 255, 0.16)',
    textMain: '#f4f4f0',
    textMuted: '#ffffff',
    axisText: '#9a9a9a',
    legendText: '#d0d0d0',
    grid: 'rgba(255, 255, 255, 0.08)',
    axisBorder: '#444444',
    crosshair: 'rgba(255, 250, 0, 0.45)',
    softPityFill: 'rgba(255, 122, 26, 0.08)',
    softPityBorder: 'rgba(255, 122, 26, 0.45)',
    softPityText: 'rgba(255, 158, 84, 0.9)',
    tooltipBg: 'rgba(18, 18, 18, 0.95)',
    tooltipBorder: '#444444',
    tooltipTitle: '#fffa00',
    pityBars: [
      '#ffe066',
      '#ffd23f',
      '#ffc229',
      '#ffad1f',
      '#ff961a',
      '#f77f16',
      '#ee6814',
      '#e04f12',
    ],
    upFill: 'rgba(244, 67, 54, 0.72)',
    upStroke: '#f44336',
    offFill: 'rgba(76, 175, 80, 0.72)',
    offStroke: '#4caf50',
    monthlyBarFill: 'rgba(255, 202, 40, 0.36)',
    monthlyBarHover: 'rgba(255, 202, 40, 0.62)',
    monthlyBarBorder: '#ffca28',
    sixLine: '#ffd54f',
    cumMainStroke: '#ffca28',
    cumMainFill: 'rgba(255, 202, 40, 0.14)',
    cumRerunStroke: '#4fc3f7',
    cumRerunFill: 'rgba(79, 195, 247, 0.12)',
    cumExpectStroke: '#8f9aa8',
  },
  day: {
    rarityColors: ['#e85d17', '#d9a404', '#7c4dff'],
    rarityHoverColors: ['#ff732c', '#ebb614', '#956eff'],
    innerRing: 'rgba(31, 31, 31, 0.16)',
    textMain: '#1f1f1f',
    textMuted: '#1f1f1f',
    axisText: '#555555',
    legendText: '#333333',
    grid: 'rgba(0, 0, 0, 0.08)',
    axisBorder: '#cfcfc7',
    crosshair: 'rgba(180, 146, 0, 0.55)',
    softPityFill: 'rgba(232, 93, 23, 0.09)',
    softPityBorder: 'rgba(232, 93, 23, 0.45)',
    softPityText: '#c84b0f',
    tooltipBg: 'rgba(252, 252, 248, 0.96)',
    tooltipBorder: '#cfcfc7',
    tooltipTitle: '#9e8200',
    pityBars: [
      '#e5b422',
      '#dfa418',
      '#da9313',
      '#d98110',
      '#d86f11',
      '#d65d13',
      '#cf4b14',
      '#c23b14',
    ],
    upFill: 'rgba(217, 56, 41, 0.78)',
    upStroke: '#c62828',
    offFill: 'rgba(46, 139, 87, 0.78)',
    offStroke: '#2e7d32',
    monthlyBarFill: 'rgba(217, 164, 4, 0.34)',
    monthlyBarHover: 'rgba(217, 164, 4, 0.58)',
    monthlyBarBorder: '#c49200',
    sixLine: '#c48a00',
    cumMainStroke: '#cf9500',
    cumMainFill: 'rgba(217, 164, 4, 0.16)',
    cumRerunStroke: '#0288d1',
    cumRerunFill: 'rgba(2, 136, 209, 0.12)',
    cumExpectStroke: '#6d7784',
  },
};

/** 返回指定昼夜主题对应的图表色板 */
export function getChartThemePalette(theme: ThemeMode): ChartThemePalette {
  return theme === 'day' ? CHART_PALETTES.day : CHART_PALETTES.night;
}

/** 允许局部覆盖回调函数的 Tooltip 配置类型 */
type PartialTooltipOptions<TType extends ChartType> = Partial<
  Omit<TooltipOptions<TType>, 'callbacks'>
> & {
  callbacks?: Partial<TooltipCallbacks<TType>>;
};

/** 原地刷新 Tooltip 配色所需的最小属性集合 */
interface ThemeableTooltipOptions {
  backgroundColor?: unknown;
  borderColor?: unknown;
  titleColor?: unknown;
  bodyColor?: unknown;
  footerColor?: unknown;
}

/** 构造统一工业风直角 Tooltip 配置，支持按图覆盖回调与过滤项 */
export function createIndustrialTooltip<TType extends ChartType>(
  palette: ChartThemePalette,
  overrides: PartialTooltipOptions<TType> = {},
): PartialTooltipOptions<TType> {
  return {
    backgroundColor: palette.tooltipBg,
    borderColor: palette.tooltipBorder,
    borderWidth: 1,
    cornerRadius: 0,
    padding: { top: 7, bottom: 7, left: 10, right: 10 },
    caretPadding: 10,
    boxWidth: 8,
    boxHeight: 8,
    boxPadding: 5,
    titleColor: palette.tooltipTitle,
    titleFont: {
      family: CHART_FONT_FAMILY,
      size: 11,
      weight: 'bold',
    },
    titleMarginBottom: 5,
    bodyColor: palette.textMain,
    bodyFont: {
      family: CHART_FONT_FAMILY,
      size: 12,
      weight: 'bold',
    },
    bodySpacing: 4,
    footerColor: palette.axisText,
    footerFont: {
      family: CHART_FONT_FAMILY,
      size: 11,
      weight: 'bold',
    },
    footerMarginTop: 6,
    ...overrides,
  };
}

/** 原地同步 Tooltip 的昼夜主题配色，供切主题无闪烁刷新复用 */
export function applyIndustrialTooltipTheme(
  tooltip: ThemeableTooltipOptions | undefined,
  palette: ChartThemePalette,
): void {
  if (!tooltip) return;
  tooltip.backgroundColor = palette.tooltipBg;
  tooltip.borderColor = palette.tooltipBorder;
  tooltip.titleColor = palette.tooltipTitle;
  tooltip.bodyColor = palette.textMain;
  tooltip.footerColor = palette.axisText;
}

/** 创建统计图通用底部图例配置 */
export function createChartLegend(palette: ChartThemePalette) {
  return {
    position: 'bottom' as const,
    labels: {
      color: palette.legendText,
      font: { family: CHART_FONT_FAMILY, size: 11 },
      boxWidth: 8,
      boxHeight: 8,
      padding: 12,
    },
  };
}

/**
 * 创建悬停纵向虚线准线插件。
 * `topAnchor` 控制虚线上端点：传数据集索引时锚定该数据集元素顶部（如月度柱状图高度），
 * `'activeTop'` 锚定当前悬停组中最高的数据点，默认 `'chartTop'` 贯穿绘图区顶部。
 */
export function createCrosshairPlugin<TType extends ChartType>(
  getTheme: () => ThemeMode,
  topAnchor: 'chartTop' | 'activeTop' | number = 'chartTop',
): Plugin<TType> {
  return {
    id: 'endfieldCrosshair',
    afterDatasetsDraw(chartInstance) {
      const active = chartInstance.getActiveElements();
      if (!active.length) return;
      const { chartArea, ctx } = chartInstance;
      const x = active[0].element?.x;
      if (typeof x !== 'number' || x < chartArea.left || x > chartArea.right) return;

      let topY = chartArea.top;
      if (typeof topAnchor === 'number') {
        const dataIdx = active[0].index;
        const meta = chartInstance.getDatasetMeta(topAnchor);
        const anchorEl = meta?.visible ? meta.data?.[dataIdx] : undefined;
        if (anchorEl && typeof anchorEl.y === 'number') {
          topY = anchorEl.y;
        } else {
          const ys = active
            .map((a) => a.element?.y)
            .filter((v): v is number => typeof v === 'number' && Number.isFinite(v));
          if (!ys.length) return;
          topY = Math.min(...ys);
        }
      } else if (topAnchor === 'activeTop') {
        const ys = active
          .map((a) => a.element?.y)
          .filter((v): v is number => typeof v === 'number' && Number.isFinite(v));
        if (!ys.length) return;
        topY = Math.min(...ys);
      }

      topY = Math.max(chartArea.top, topY);
      if (topY >= chartArea.bottom) return;

      const palette = getChartThemePalette(getTheme());
      ctx.save();
      ctx.beginPath();
      ctx.setLineDash([3, 3]);
      ctx.lineWidth = 1;
      ctx.strokeStyle = palette.crosshair;
      ctx.moveTo(x, topY);
      ctx.lineTo(x, chartArea.bottom);
      ctx.stroke();
      ctx.restore();
    },
  };
}

/** 创建软保底高概率区间背景标记插件，用于在角色池抽数分布图中标出 61-80 抽区间 */
export function createSoftPityZonePlugin(
  getTheme: () => ThemeMode,
  isEnabled: () => boolean,
  labelText: string,
): Plugin<'bar'> {
  return {
    id: 'endfieldSoftPityZone',
    beforeDatasetsDraw(chartInstance) {
      if (!isEnabled()) return;
      const xScale = chartInstance.scales.x;
      const { chartArea, ctx } = chartInstance;
      if (!xScale || !chartArea) return;

      // 柱状图分桶索引 6、7 分别对应 61-70 与 71-80 区间，边界取索引 5 与 6 的中点
      const startX = xScale.getPixelForValue(5.5);
      if (!Number.isFinite(startX) || startX >= chartArea.right) return;

      const left = Math.max(chartArea.left, startX);
      const width = chartArea.right - left;
      const height = chartArea.bottom - chartArea.top;
      if (width <= 0 || height <= 0) return;

      const palette = getChartThemePalette(getTheme());
      ctx.save();

      ctx.fillStyle = palette.softPityFill;
      ctx.fillRect(left, chartArea.top, width, height);

      ctx.beginPath();
      ctx.setLineDash([4, 3]);
      ctx.lineWidth = 1;
      ctx.strokeStyle = palette.softPityBorder;
      ctx.moveTo(left, chartArea.top);
      ctx.lineTo(left, chartArea.bottom);
      ctx.stroke();
      ctx.setLineDash([]);

      ctx.font = `bold 10px ${CHART_FONT_FAMILY}`;
      ctx.fillStyle = palette.softPityText;
      ctx.textAlign = 'right';
      ctx.textBaseline = 'top';
      ctx.fillText(labelText, chartArea.right - 6, chartArea.top + 5);

      ctx.restore();
    },
  };
}
