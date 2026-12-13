import type { ThemeMode } from '@/types/game';
import { CHART_FONT_FAMILY, getChartThemePalette } from './chartTheme';

/** 分享图统计范围，区分当前选中卡池与全池生涯汇总 */
export type CardScope = 'pool' | 'all';

/** 分享图 UID 脱敏展示模式 */
export type UidDisplayMode = 'masked' | 'hidden' | 'full';

/** 分享图四宫格单张指标卡数据 */
export interface CardMetricItem {
  label: string;
  value: string;
  valueSuffix?: string;
  subText: string;
  /** 强调色类型，默认使用主文字色，accent 为主题黄，warn 为软保底橙红 */
  tone?: 'default' | 'accent' | 'warn';
}

/** 分享图 6★ 出货墙单张卡片数据 */
export interface CardSixStarItem {
  name: string;
  iconUrl: string;
  /** 出货抽数展示文案（如 `42 抽`、`12+30 抽`、`FREE`） */
  pityLabel: string;
  /** 出货抽数语义色调，区分早出、正常、深水位与免费 */
  pityTone: 'early' | 'normal' | 'deep' | 'free';
  isUp: boolean;
  isNew: boolean;
  /** 底部卡池来源说明，单池模式下留空采用双行紧凑排布 */
  metaText?: string;
}

/** 渲染寻访记录分享图所需的完整输入载荷 */
export interface CardRenderPayload {
  theme: ThemeMode;
  scope: CardScope;
  /** 顶部小标（如 `特许寻访`、`全池汇总`） */
  tagText: string;
  title: string;
  /** 副标题前半段（如 `CHARACTER // 角色寻访`） */
  subtitlePrefix: string;
  /** 副标题高亮后缀（如当期 UP 干员名或卡池总数），自动以 `//` 衔接 */
  subtitleHighlight?: string;
  /** 副标题后缀配色，sixStar 复用 6★ 橙红高亮色，normal 使用主文字色 */
  subtitleHighlightTone?: 'sixStar' | 'normal';
  serverLabel: string;
  /** 格式化后的 UID 文案（隐藏时为空串） */
  uidText: string;
  generatedAt: string;
  /** 单池背景横幅图（优先本地缓存地址，可选远程兜底） */
  bannerPrimaryUrl?: string;
  bannerFallbackUrl?: string;
  metrics: CardMetricItem[];
  rarity: {
    total: number;
    six: number;
    five: number;
    four: number;
  };
  sixStars: CardSixStarItem[];
  sixStarCountLabel: string;
}

/** 分享图渲染结果 */
export interface RenderedCardResult {
  dataUrl: string;
  blob: Blob | null;
  /** 逻辑像素尺寸（导出 PNG 物理分辨率为 2×） */
  width: number;
  height: number;
}

interface CardSurfaceTheme {
  bg: string;
  grid: string;
  panelBg: string;
  cardBg: string;
  border: string;
  borderSubtle: string;
  accent: string;
  accentText: string;
  textMain: string;
  textSub: string;
  textMuted: string;
  warn: string;
  pityEarly: string;
  pityNormal: string;
  pityDeep: string;
  pityFree: string;
  upTagBg: string;
  newTagBg: string;
  tagText: string;
  progressTrack: string;
  bannerFade0: string;
  bannerFade1: string;
  bannerFade2: string;
  avatarBg: string;
  avatarBorder: string;
}

const SURFACE_THEMES: Record<ThemeMode, CardSurfaceTheme> = {
  night: {
    bg: '#101112',
    grid: 'rgba(255, 255, 255, 0.032)',
    panelBg: '#161718',
    cardBg: '#1b1c1e',
    border: '#313336',
    borderSubtle: '#26282b',
    accent: '#fffa00',
    accentText: '#fffa00',
    textMain: '#f2f2ee',
    textSub: '#a8aaaf',
    textMuted: '#6f7279',
    warn: '#ff7a1a',
    pityEarly: '#52c46d',
    pityNormal: '#e4e4df',
    pityDeep: '#ff7a1a',
    pityFree: '#4fc3f7',
    upTagBg: '#c6382b',
    newTagBg: '#a67617',
    tagText: '#ffffff',
    progressTrack: 'rgba(255, 255, 255, 0.12)',
    bannerFade0: 'rgba(22, 23, 24, 1)',
    bannerFade1: 'rgba(22, 23, 24, 0.78)',
    bannerFade2: 'rgba(22, 23, 24, 0.34)',
    avatarBg: '#121315',
    avatarBorder: 'rgba(255, 122, 26, 0.65)',
  },
  day: {
    bg: '#f4f4ef',
    grid: 'rgba(0, 0, 0, 0.038)',
    panelBg: '#fafaf6',
    cardBg: '#ffffff',
    border: '#cfcfc7',
    borderSubtle: '#e2e2da',
    accent: '#d9b500',
    accentText: '#8a7400',
    textMain: '#1f1f1f',
    textSub: '#555555',
    textMuted: '#888888',
    warn: '#d4421a',
    pityEarly: '#2e7d32',
    pityNormal: '#262626',
    pityDeep: '#d4421a',
    pityFree: '#0277bd',
    upTagBg: '#b8441f',
    newTagBg: '#9c6414',
    tagText: '#ffffff',
    progressTrack: '#e2e2da',
    bannerFade0: 'rgba(250, 250, 246, 1)',
    bannerFade1: 'rgba(250, 250, 246, 0.82)',
    bannerFade2: 'rgba(250, 250, 246, 0.42)',
    avatarBg: '#f2f2ec',
    avatarBorder: 'rgba(212, 90, 42, 0.65)',
  },
};

const CARD_WIDTH = 880;
const CARD_PAD = 28;
const CONTENT_W = CARD_WIDTH - CARD_PAD * 2; // 824
const DPR = 2;
const GRID_COLS = 4;
const GRID_GAP = 8;
const CELL_W = (CONTENT_W - GRID_GAP * (GRID_COLS - 1)) / GRID_COLS; // 200
const HEADER_H = 96;
const METRIC_H = 76;
const RARITY_H = 54;
const SIX_HEADER_H = 22;
const SIX_CARD_H = 56;
const EMPTY_WALL_H = 58;
const FOOTER_H = 26;
const MAX_SIX_DISPLAY = 80;
const IMAGE_LOAD_TIMEOUT_MS = 4000;

/** 优先读取全局 `--font-mono` 令牌，使画布内数字/UID/中文与主界面更纱黑体保持一致 */
function resolveCardFontFamily(): string {
  if (typeof window === 'undefined' || !document.documentElement) return CHART_FONT_FAMILY;
  const mono = window.getComputedStyle(document.documentElement).getPropertyValue('--font-mono').trim();
  return mono || CHART_FONT_FAMILY;
}

/** 预加载内嵌更纱黑体字重，确保首次离线绘制 Canvas 时即采用目标字体 */
async function ensureCardFontsLoaded(): Promise<void> {
  if (typeof document === 'undefined' || !('fonts' in document) || !document.fonts) return;
  await Promise.allSettled([
    document.fonts.load('400 12px "Sarasa UI SC"'),
    document.fonts.load('600 12px "Sarasa UI SC"'),
    document.fonts.load('700 12px "Sarasa UI SC"'),
    document.fonts.load('400 12px "Sarasa Mono Latin"'),
    document.fonts.load('600 12px "Sarasa Mono Latin"'),
    document.fonts.load('700 12px "Sarasa Mono Latin"'),
    document.fonts.ready,
  ]);
}

/** 根据脱敏策略格式化 UID（默认保留前 3 位与后 3 位） */
export function formatUidDisplay(uid: string, mode: UidDisplayMode): string {
  const clean = (uid || '').trim();
  if (!clean || mode === 'hidden') return '';
  if (mode === 'full') return `UID ${clean}`;
  if (clean.length <= 4) {
    return `UID ${clean[0]}${'*'.repeat(Math.max(1, clean.length - 1))}`;
  }
  const head = clean.slice(0, 3);
  const tail = clean.slice(-3);
  return `UID ${head}****${tail}`;
}

/** 安全加载图片供 Canvas 绘制，启用匿名 CORS 与超时守卫，失败或受跨域限制时返回 `null` 以免污染画布 */
function loadImageSafe(url: string): Promise<HTMLImageElement | null> {
  if (!url) return Promise.resolve(null);
  return new Promise((resolve) => {
    const img = new Image();
    let settled = false;
    const finish = (result: HTMLImageElement | null) => {
      if (settled) return;
      settled = true;
      window.clearTimeout(timer);
      resolve(result);
    };
    const timer = window.setTimeout(() => finish(null), IMAGE_LOAD_TIMEOUT_MS);

    img.crossOrigin = 'anonymous';
    img.decoding = 'async';
    img.onload = () => {
      if (img.naturalWidth > 0 && img.naturalHeight > 0) {
        finish(img);
      } else {
        finish(null);
      }
    };
    img.onerror = () => finish(null);
    img.src = url;
  });
}

/** 按指定最大宽度截断单行文字并追加省略号 */
function truncateText(ctx: CanvasRenderingContext2D, text: string, maxWidth: number): string {
  if (!text) return '';
  if (ctx.measureText(text).width <= maxWidth) return text;
  const ellipsis = '…';
  const ellipsisW = ctx.measureText(ellipsis).width;
  let end = text.length;
  while (end > 1 && ctx.measureText(text.slice(0, end)).width + ellipsisW > maxWidth) {
    end--;
  }
  return text.slice(0, end) + ellipsis;
}

/** 以 `object-fit: cover` 方式将图片裁切绘制到目标矩形内 */
function drawImageCover(
  ctx: CanvasRenderingContext2D,
  img: HTMLImageElement,
  dx: number,
  dy: number,
  dw: number,
  dh: number,
  alignX = 0.5,
  alignY = 0.5,
): void {
  const iw = img.naturalWidth;
  const ih = img.naturalHeight;
  if (iw <= 0 || ih <= 0 || dw <= 0 || dh <= 0) return;

  const targetRatio = dw / dh;
  const imgRatio = iw / ih;
  let sx = 0;
  let sy = 0;
  let sw = iw;
  let sh = ih;

  if (imgRatio > targetRatio) {
    sw = ih * targetRatio;
    sx = (iw - sw) * alignX;
  } else {
    sh = iw / targetRatio;
    sy = (ih - sh) * alignY;
  }

  ctx.drawImage(img, sx, sy, sw, sh, dx, dy, dw, dh);
}

/** 绘制工业风 L 形四角括号标记 */
function drawCornerBrackets(
  ctx: CanvasRenderingContext2D,
  x: number,
  y: number,
  w: number,
  h: number,
  len: number,
  color: string,
): void {
  ctx.save();
  ctx.strokeStyle = color;
  ctx.lineWidth = 2;
  ctx.beginPath();
  // 左上角
  ctx.moveTo(x, y + len);
  ctx.lineTo(x, y);
  ctx.lineTo(x + len, y);
  // 右下角
  ctx.moveTo(x + w - len, y + h);
  ctx.lineTo(x + w, y + h);
  ctx.lineTo(x + w, y + h - len);
  ctx.stroke();
  ctx.restore();
}

/** 将 Canvas 转为 PNG Blob，不支持时返回 `null` */
function canvasToPngBlob(canvas: HTMLCanvasElement): Promise<Blob | null> {
  return new Promise((resolve) => {
    if (typeof canvas.toBlob !== 'function') {
      resolve(null);
      return;
    }
    canvas.toBlob((blob) => resolve(blob), 'image/png');
  });
}

/**
 * 使用离屏 Canvas 2D 按 2× DPR 渲染终末地工业风寻访记录分享图，
 * 并行预加载卡池横幅与 6★ 头像，缺失或跨域受限素材自动降级为占位框，不影响导出
 */
export async function renderBattleCard(payload: CardRenderPayload): Promise<RenderedCardResult> {
  const surface = SURFACE_THEMES[payload.theme] || SURFACE_THEMES.night;
  const chartPalette = getChartThemePalette(payload.theme);
  const cardFont = resolveCardFontFamily();

  const visibleSixStars = payload.sixStars.slice(0, MAX_SIX_DISPLAY);
  const overflowCount = Math.max(0, payload.sixStars.length - visibleSixStars.length);

  // 并行去重预加载字体、横幅与全部 6★ 头像
  const imageCache = new Map<string, Promise<HTMLImageElement | null>>();
  const getCachedImage = (url?: string): Promise<HTMLImageElement | null> => {
    if (!url) return Promise.resolve(null);
    const existing = imageCache.get(url);
    if (existing) return existing;
    const p = loadImageSafe(url);
    imageCache.set(url, p);
    return p;
  };

  const bannerPromise = (async () => {
    const primary = await getCachedImage(payload.bannerPrimaryUrl);
    if (primary) return primary;
    return getCachedImage(payload.bannerFallbackUrl);
  })();

  const iconPromises = visibleSixStars.map((item) => getCachedImage(item.iconUrl));
  const [, bannerImg, ...loadedIcons] = await Promise.all([
    ensureCardFontsLoaded(),
    bannerPromise,
    ...iconPromises,
  ]);

  // 计算画布动态高度
  const sixRows = visibleSixStars.length > 0 ? Math.ceil(visibleSixStars.length / GRID_COLS) : 0;
  const wallH =
    sixRows > 0 ? sixRows * SIX_CARD_H + (sixRows - 1) * GRID_GAP : EMPTY_WALL_H;
  const overflowRowH = overflowCount > 0 ? 22 : 0;

  const totalHeight = CARD_PAD + HEADER_H + 14 + METRIC_H + 14 +
    RARITY_H + 16 + SIX_HEADER_H + 8 + wallH + overflowRowH + 16 + FOOTER_H + 18;

  const canvas = document.createElement('canvas');
  canvas.width = CARD_WIDTH * DPR;
  canvas.height = totalHeight * DPR;
  const ctx = canvas.getContext('2d');
  if (!ctx) {
    throw new Error('Canvas 2D context unavailable');
  }
  ctx.scale(DPR, DPR);
  ctx.textBaseline = 'top';

  // 1. 底色与工业蓝图网格
  ctx.fillStyle = surface.bg;
  ctx.fillRect(0, 0, CARD_WIDTH, totalHeight);

  ctx.save();
  ctx.strokeStyle = surface.grid;
  ctx.lineWidth = 1;
  ctx.beginPath();
  for (let gx = 24; gx < CARD_WIDTH; gx += 24) {
    ctx.moveTo(gx + 0.5, 0);
    ctx.lineTo(gx + 0.5, totalHeight);
  }
  for (let gy = 24; gy < totalHeight; gy += 24) {
    ctx.moveTo(0, gy + 0.5);
    ctx.lineTo(CARD_WIDTH, gy + 0.5);
  }
  ctx.stroke();
  ctx.restore();

  // 外框线与四角工业括号
  ctx.strokeStyle = surface.border;
  ctx.lineWidth = 1;
  ctx.strokeRect(10.5, 10.5, CARD_WIDTH - 21, totalHeight - 21);
  drawCornerBrackets(ctx, 10, 10, CARD_WIDTH - 20, totalHeight - 20, 14, surface.accent);

  let y = CARD_PAD;

  // 2. 顶部身份与卡池横幅区
  ctx.fillStyle = surface.panelBg;
  ctx.fillRect(CARD_PAD, y, CONTENT_W, HEADER_H);

  if (bannerImg) {
    const bannerW = Math.round(CONTENT_W * 0.58);
    const bannerX = CARD_PAD + CONTENT_W - bannerW;
    ctx.save();
    ctx.beginPath();
    ctx.rect(bannerX, y, bannerW, HEADER_H);
    ctx.clip();
    ctx.globalAlpha = payload.theme === 'day' ? 0.42 : 0.65;
    drawImageCover(ctx, bannerImg, bannerX, y, bannerW, HEADER_H, 0.6, 0.5);
    ctx.globalAlpha = 1;

    const grad = ctx.createLinearGradient(bannerX, y, bannerX + bannerW, y);
    grad.addColorStop(0, surface.bannerFade0);
    grad.addColorStop(0.45, surface.bannerFade1);
    grad.addColorStop(1, surface.bannerFade2);
    ctx.fillStyle = grad;
    ctx.fillRect(bannerX, y, bannerW, HEADER_H);
    ctx.restore();
  }

  ctx.strokeStyle = surface.border;
  ctx.lineWidth = 1;
  ctx.strokeRect(CARD_PAD + 0.5, y + 0.5, CONTENT_W - 1, HEADER_H - 1);

  ctx.fillStyle = surface.accent;
  ctx.fillRect(CARD_PAD, y, 4, HEADER_H);

  const leftTextX = CARD_PAD + 18;
  ctx.font = `600 10px ${cardFont}`;
  ctx.fillStyle = surface.textMuted;
  const eyebrow = 'ENDFIELD // 寻访记录';
  ctx.fillText(eyebrow, leftTextX, y + 14);

  if (payload.tagText) {
    const eyebrowW = ctx.measureText(eyebrow).width;
    const tagX = leftTextX + eyebrowW + 10;
    ctx.font = `600 9px ${cardFont}`;
    const tagW = ctx.measureText(payload.tagText).width + 10;
    ctx.strokeStyle = surface.accent;
    ctx.lineWidth = 1;
    ctx.strokeRect(tagX + 0.5, y + 12.5, tagW, 15);
    ctx.fillStyle = surface.accentText;
    ctx.fillText(payload.tagText, tagX + 5, y + 15.5);
  }

  ctx.font = `bold 19px ${cardFont}`;
  ctx.fillStyle = surface.textMain;
  const titleMaxW = CONTENT_W - 220;
  ctx.fillText(truncateText(ctx, payload.title, titleMaxW), leftTextX, y + 36);

  // 副标题采用统一 `//` 分隔，当期 UP 名称使用与 6★ 一致的高亮色
  let subX = leftTextX;
  const subY = y + 66;
  ctx.font = `11px ${cardFont}`;
  ctx.fillStyle = surface.textSub;
  ctx.fillText(payload.subtitlePrefix, subX, subY);
  subX += ctx.measureText(payload.subtitlePrefix).width;

  if (payload.subtitleHighlight) {
    const sep = ' // ';
    ctx.fillStyle = surface.textMuted;
    ctx.fillText(sep, subX, subY);
    subX += ctx.measureText(sep).width;

    const remainW = Math.max(40, leftTextX + titleMaxW - subX);
    ctx.font = `600 11px ${cardFont}`;
    ctx.fillStyle =
      payload.subtitleHighlightTone === 'sixStar'
        ? chartPalette.rarityColors[0]
        : surface.textMain;
    ctx.fillText(truncateText(ctx, payload.subtitleHighlight, remainW), subX, subY);
  }

  // 右侧服务器标记与 UID
  const rightTextX = CARD_PAD + CONTENT_W - 18;
  ctx.save();
  ctx.textAlign = 'right';
  const hasServer = Boolean(payload.serverLabel);
  const hasUidText = Boolean(payload.uidText);

  if (hasServer) {
    const svY = hasUidText ? y + 25 : y + 39;
    ctx.font = `600 9px ${cardFont}`;
    const svW = ctx.measureText(payload.serverLabel).width + 12;
    ctx.fillStyle = surface.cardBg;
    ctx.fillRect(rightTextX - svW, svY, svW, 17);
    ctx.strokeStyle = surface.border;
    ctx.lineWidth = 1;
    ctx.strokeRect(rightTextX - svW + 0.5, svY + 0.5, svW - 1, 16);
    ctx.fillStyle = surface.textMain;
    ctx.fillText(payload.serverLabel, rightTextX - 6, svY + 4);
  }

  if (hasUidText) {
    const uidY = hasServer ? y + 51 : y + 42;
    ctx.font = `600 11px ${cardFont}`;
    ctx.fillStyle = surface.textMain;
    ctx.fillText(payload.uidText, rightTextX, uidY);
  }
  ctx.restore();

  y += HEADER_H + 14;

  // 3. 核心四宫格指标区
  const metrics = payload.metrics.slice(0, 4);
  for (let i = 0; i < metrics.length; i++) {
    const m = metrics[i];
    const mx = CARD_PAD + i * (CELL_W + GRID_GAP);
    ctx.fillStyle = surface.panelBg;
    ctx.fillRect(mx, y, CELL_W, METRIC_H);
    ctx.strokeStyle = surface.border;
    ctx.lineWidth = 1;
    ctx.strokeRect(mx + 0.5, y + 0.5, CELL_W - 1, METRIC_H - 1);

    ctx.fillStyle =
      m.tone === 'warn' ? surface.warn : m.tone === 'accent' ? surface.accent : surface.border;
    ctx.fillRect(mx, y, 3, METRIC_H);

    ctx.font = `600 10px ${cardFont}`;
    ctx.fillStyle = surface.textMuted;
    ctx.fillText(truncateText(ctx, m.label, CELL_W - 24), mx + 13, y + 11);

    ctx.font = `600 21px ${cardFont}`;
    ctx.fillStyle =
      m.tone === 'warn'
        ? surface.warn
        : m.tone === 'accent'
          ? surface.accentText
          : surface.textMain;
    ctx.fillText(m.value, mx + 13, y + 28);

    if (m.valueSuffix) {
      const valW = ctx.measureText(m.value).width;
      ctx.font = `600 11px ${cardFont}`;
      ctx.fillStyle = surface.textMuted;
      ctx.fillText(m.valueSuffix, mx + 13 + valW + 5, y + 36);
    }

    ctx.font = `10px ${cardFont}`;
    ctx.fillStyle = surface.textSub;
    ctx.fillText(truncateText(ctx, m.subText, CELL_W - 24), mx + 13, y + 55);
  }

  y += METRIC_H + 14;

  // 4. 稀有度占比条
  ctx.fillStyle = surface.panelBg;
  ctx.fillRect(CARD_PAD, y, CONTENT_W, RARITY_H);
  ctx.strokeStyle = surface.border;
  ctx.lineWidth = 1;
  ctx.strokeRect(CARD_PAD + 0.5, y + 0.5, CONTENT_W - 1, RARITY_H - 1);

  ctx.font = `600 10px ${cardFont}`;
  ctx.fillStyle = surface.textMuted;
  ctx.fillText('RARITY RATIO // 稀有度占比', CARD_PAD + 14, y + 11);

  const { total, six, five, four } = payload.rarity;
  const pct = (n: number) => (total > 0 ? ((n / total) * 100).toFixed(2) : '0.00');
  const legendEntries = [
    { label: `6★ ${six} (${pct(six)}%)`, color: chartPalette.rarityColors[0] },
    { label: `5★ ${five} (${pct(five)}%)`, color: chartPalette.rarityColors[1] },
    { label: `4★ ${four} (${pct(four)}%)`, color: chartPalette.rarityColors[2] },
  ];

  // 右对齐图例
  let legendRight = CARD_PAD + CONTENT_W - 14;
  ctx.font = `600 10px ${cardFont}`;
  for (let i = legendEntries.length - 1; i >= 0; i--) {
    const entry = legendEntries[i];
    const textW = ctx.measureText(entry.label).width;
    ctx.fillStyle = surface.textMain;
    ctx.fillText(entry.label, legendRight - textW, y + 11);
    ctx.fillStyle = entry.color;
    ctx.fillRect(legendRight - textW - 12, y + 13, 7, 7);
    legendRight -= textW + 24;
  }

  // 三段式堆叠比例条
  const barX = CARD_PAD + 14;
  const barY = y + 32;
  const barW = CONTENT_W - 28;
  const barH = 9;
  ctx.fillStyle = surface.progressTrack;
  ctx.fillRect(barX, barY, barW, barH);

  const segments = [
    { count: six, color: chartPalette.rarityColors[0] },
    { count: five, color: chartPalette.rarityColors[1] },
    { count: four, color: chartPalette.rarityColors[2] },
  ].filter((s) => s.count > 0);

  if (total > 0 && segments.length > 0) {
    const segGap = 2;
    const availW = barW - segGap * (segments.length - 1);
    let curX = barX;
    let remainingW = availW;
    segments.forEach((seg, idx) => {
      const isLast = idx === segments.length - 1;
      const w = isLast
        ? Math.max(0, remainingW)
        : Math.max(4, Math.round((seg.count / total) * availW));
      const clampedW = Math.min(w, remainingW);
      ctx.fillStyle = seg.color;
      ctx.fillRect(curX, barY, clampedW, barH);
      curX += clampedW + segGap;
      remainingW -= clampedW;
    });
  }

  y += RARITY_H + 16;

  // 5. 6★ 出货记录墙
  ctx.fillStyle = surface.accent;
  ctx.fillRect(CARD_PAD, y + 2, 3, 12);
  ctx.font = `600 11px ${cardFont}`;
  ctx.fillStyle = surface.textMain;
  ctx.fillText('6★ RECORDS // 六星出货记录', CARD_PAD + 10, y + 2);

  ctx.save();
  ctx.textAlign = 'right';
  ctx.font = `10px ${cardFont}`;
  ctx.fillStyle = surface.textMuted;
  ctx.fillText(payload.sixStarCountLabel, CARD_PAD + CONTENT_W, y + 3);
  ctx.restore();

  y += SIX_HEADER_H + 8;

  if (visibleSixStars.length === 0) {
    ctx.fillStyle = surface.panelBg;
    ctx.fillRect(CARD_PAD, y, CONTENT_W, EMPTY_WALL_H);
    ctx.strokeStyle = surface.borderSubtle;
    ctx.lineWidth = 1;
    ctx.strokeRect(CARD_PAD + 0.5, y + 0.5, CONTENT_W - 1, EMPTY_WALL_H - 1);

    ctx.save();
    ctx.textAlign = 'center';
    ctx.font = `600 11px ${cardFont}`;
    ctx.fillStyle = surface.textMuted;
    ctx.fillText('// 暂无 6★ 出货记录', CARD_PAD + CONTENT_W / 2, y + 23);
    ctx.restore();
  } else {
    for (let i = 0; i < visibleSixStars.length; i++) {
      const item = visibleSixStars[i];
      const iconImg = loadedIcons[i];
      const col = i % GRID_COLS;
      const row = Math.floor(i / GRID_COLS);
      const cx = CARD_PAD + col * (CELL_W + GRID_GAP);
      const cy = y + row * (SIX_CARD_H + GRID_GAP);

      ctx.fillStyle = surface.cardBg;
      ctx.fillRect(cx, cy, CELL_W, SIX_CARD_H);
      ctx.strokeStyle = surface.border;
      ctx.lineWidth = 1;
      ctx.strokeRect(cx + 0.5, cy + 0.5, CELL_W - 1, SIX_CARD_H - 1);

      const avX = cx + 9;
      const avY = cy + 9;
      const avSize = 38;
      ctx.fillStyle = surface.avatarBg;
      ctx.fillRect(avX, avY, avSize, avSize);

      if (iconImg) {
        ctx.save();
        ctx.beginPath();
        ctx.rect(avX, avY, avSize, avSize);
        ctx.clip();
        drawImageCover(ctx, iconImg, avX, avY, avSize, avSize, 0.5, 0.25);
        ctx.restore();
      } else {
        ctx.save();
        ctx.textAlign = 'center';
        ctx.font = `bold 11px ${cardFont}`;
        ctx.fillStyle = chartPalette.rarityColors[0];
        ctx.fillText('6★', avX + avSize / 2, avY + 13);
        ctx.restore();
      }

      ctx.strokeStyle = surface.avatarBorder;
      ctx.lineWidth = 1;
      ctx.strokeRect(avX + 0.5, avY + 0.5, avSize - 1, avSize - 1);

      // 右上角标签从右向左依次排布，剩余宽度再分配给名称以避免文字碰撞
      const hasMeta = Boolean(item.metaText);
      const infoX = avX + avSize + 9;
      const cardRight = cx + CELL_W - 8;
      let tagsRight = cardRight;
      const badgeTop = hasMeta ? cy + 8 : cy + 12;

      const drawCompactBadge = (label: string, bg: string) => {
        ctx.font = `600 8.5px ${cardFont}`;
        const bw = ctx.measureText(label).width + 6;
        const bx = tagsRight - bw;
        ctx.fillStyle = bg;
        ctx.fillRect(bx, badgeTop, bw, 13);
        ctx.fillStyle = surface.tagText;
        ctx.fillText(label, bx + 3, badgeTop + 2);
        tagsRight = bx - 3;
      };

      if (item.isNew) drawCompactBadge('NEW', surface.newTagBg);
      if (item.isUp) drawCompactBadge('UP', surface.upTagBg);

      const nameMaxW = Math.max(40, tagsRight - infoX - 2);
      ctx.font = `600 11px ${cardFont}`;
      ctx.fillStyle = surface.textMain;
      ctx.fillText(truncateText(ctx, item.name, nameMaxW), infoX, hasMeta ? cy + 9 : cy + 13);

      const pityColor =
        item.pityTone === 'early'
          ? surface.pityEarly
          : item.pityTone === 'deep'
            ? surface.pityDeep
            : item.pityTone === 'free'
              ? surface.pityFree
              : surface.pityNormal;
      ctx.font = `600 ${hasMeta ? 12 : 13}px ${cardFont}`;
      ctx.fillStyle = pityColor;
      ctx.fillText(
        truncateText(ctx, item.pityLabel, cardRight - infoX),
        infoX,
        hasMeta ? cy + 24 : cy + 31,
      );

      if (hasMeta && item.metaText) {
        ctx.font = `9.5px ${cardFont}`;
        ctx.fillStyle = surface.textMuted;
        ctx.fillText(truncateText(ctx, item.metaText, cardRight - infoX), infoX, cy + 40);
      }
    }
  }

  y += wallH;

  if (overflowCount > 0) {
    ctx.save();
    ctx.textAlign = 'center';
    ctx.font = `10px ${cardFont}`;
    ctx.fillStyle = surface.textMuted;
    ctx.fillText(`+ 另有 ${overflowCount} 条 6★ 记录`, CARD_PAD + CONTENT_W / 2, y + 7);
    ctx.restore();
    y += overflowRowH;
  }

  y += 16;

  // 6. 极简底部栏
  ctx.strokeStyle = surface.borderSubtle;
  ctx.lineWidth = 1;
  ctx.beginPath();
  ctx.moveTo(CARD_PAD, y + 0.5);
  ctx.lineTo(CARD_PAD + CONTENT_W, y + 0.5);
  ctx.stroke();

  ctx.font = `600 9.5px ${cardFont}`;
  ctx.fillStyle = surface.textMuted;
  ctx.fillText('ENDFIELD // GACHA LOG', CARD_PAD, y + 10);

  ctx.save();
  ctx.textAlign = 'right';
  ctx.font = `9.5px ${cardFont}`;
  ctx.fillStyle = surface.textMuted;
  ctx.fillText(payload.generatedAt, CARD_PAD + CONTENT_W, y + 10);
  ctx.restore();

  const dataUrl = canvas.toDataURL('image/png');
  const blob = await canvasToPngBlob(canvas);

  return {
    dataUrl,
    blob,
    width: CARD_WIDTH,
    height: totalHeight,
  };
}
