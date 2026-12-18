<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue';
import { useAppStore } from '@/stores/app';
import { useEndFieldStore } from '@/stores/endfield';
import { useMetadataStore } from '@/stores/metadata';
import {
  calculateAvgPity,
  calculateLuckLevel,
  calculateOffRate,
  calculatePerPoolPity,
  calculatePoolStats,
  calculateSixStarDetails,
  calculateUpLevel,
  formatPoolLabel,
  isRerunCharPool,
  isWeaponPool,
  parsePoolKey,
} from '@/utils/endfieldStats';
import {
  formatUidDisplay,
  renderBattleCard,
  type CardMetricItem,
  type CardRenderPayload,
  type CardScope,
  type CardSixStarItem,
  type UidDisplayMode,
} from '@/utils/cardRenderer';
import { PITY_BOOST_START } from '@/utils/constants';
import { wailsApi } from '@/services/wails';
import type { SixStarDetail } from '@/types/endfield';
import type { ThemeMode } from '@/types/game';
import { t } from '@/i18n';

const appStore = useAppStore();
const efStore = useEndFieldStore();
const metaStore = useMetadataStore();

const scope = ref<CardScope>('pool');
const uidMode = ref<UidDisplayMode>('masked');
const cardTheme = ref<ThemeMode>('night');

const isRendering = ref(false);
const isCopying = ref(false);
const isSaving = ref(false);
const previewUrl = ref('');
const previewBlob = ref<Blob | null>(null);
const previewDimensions = ref({ width: 0, height: 0 });
const renderError = ref('');

// 递增序号守卫，快速切换选项时丢弃已过期的异步渲染结果
let renderSeq = 0;

const hasCurrentPool = computed(
  () => Boolean(efStore.currentPoolKey && efStore.currentPoolItems.length > 0),
);
const hasAllPools = computed(() => efStore.allPoolsMergedItems.length > 0);
const hasUid = computed(() => Boolean(efStore.currentUid));

function formatNowTimestamp(): string {
  const now = new Date();
  const pad = (n: number) => String(n).padStart(2, '0');
  return `${now.getFullYear()}-${pad(now.getMonth() + 1)}-${pad(now.getDate())} ${pad(now.getHours())}:${pad(now.getMinutes())}`;
}

function formatDateCompact(): string {
  const now = new Date();
  const pad = (n: number) => String(n).padStart(2, '0');
  return `${now.getFullYear()}${pad(now.getMonth() + 1)}${pad(now.getDate())}`;
}

function resolvePoolTag(poolId: string): string {
  if (poolId === 'standard') return t('banner.poolTagStandard');
  if (poolId === 'beginner') return t('banner.poolTagBeginner');
  if (isRerunCharPool(poolId)) return t('banner.poolTagRerun');
  if (isWeaponPool(poolId)) return t('banner.poolTagWeapon');
  return t('banner.poolTagLimited');
}

function resolveServerLabel(): string {
  if (efStore.tempExportData) return 'TEMP JSON';
  const raw = (efStore.currentServerType || '').toLowerCase();
  if (raw === 'official' || raw === '官服') return 'OFFICIAL';
  if (raw === 'bilibili' || raw === 'b服') return 'BILIBILI';
  return efStore.currentServerType ? efStore.currentServerType.toUpperCase() : '';
}

function isDetailUp(detail: SixStarDetail, fallbackPoolKey: string): boolean {
  const key = detail.poolName || fallbackPoolKey;
  if (!key) return false;
  const baseName = parsePoolKey(key).name;
  const upName = efStore.poolConfig[baseName];
  return Boolean(upName && detail.name === upName);
}

function buildSixStarCards(
  details: SixStarDetail[],
  isWeapon: boolean,
  fallbackPoolKey: string,
  showPoolInMeta: boolean,
): CardSixStarItem[] {
  const unit = isWeapon ? t('chart.itemsUnit') : t('chart.pullsUnit');
  const earlyThreshold = isWeapon ? 15 : 30;
  const deepThreshold = isWeapon ? 30 : PITY_BOOST_START;

  return details.map((detail) => {
    const isUp = isDetailUp(detail, fallbackPoolKey);
    const poolKey = detail.poolName || fallbackPoolKey;

    let pityLabel: string;
    let pityTone: CardSixStarItem['pityTone'];
    if (detail.pityText === 'FREE') {
      pityLabel = 'FREE';
      pityTone = 'free';
    } else {
      const totalPity = (detail.inheritedPity ?? 0) + detail.pityText;
      pityLabel = detail.inheritedPity
        ? `${detail.inheritedPity}+${detail.pityText} ${unit}`
        : `${detail.pityText} ${unit}`;
      if (totalPity <= earlyThreshold) {
        pityTone = 'early';
      } else if (totalPity >= deepThreshold) {
        pityTone = 'deep';
      } else {
        pityTone = 'normal';
      }
    }

    return {
      name: detail.name,
      iconUrl: metaStore.getItemIconUrl(efStore.activeDataType, detail.id, detail.name),
      pityLabel,
      pityTone,
      isUp,
      isNew: detail.isNew,
      metaText: showPoolInMeta && poolKey ? formatPoolLabel(poolKey) : undefined,
    };
  });
}

/** 按当前选中的统计范围组装寻访记录分享图渲染载荷 */
function buildRenderPayload(): CardRenderPayload | null {
  const dataType = efStore.activeDataType;
  const isWeapon = dataType === 'weapon';
  const unit = isWeapon ? t('chart.itemsUnit') : t('chart.pullsUnit');
  const dimText = isWeapon ? t('exportCard.dimWeapon') : t('exportCard.dimChar');
  const uidText = hasUid.value ? formatUidDisplay(efStore.currentUid, uidMode.value) : '';
  const serverLabel = resolveServerLabel();
  const generatedAt = formatNowTimestamp();
  const allFlatItems = Object.values(efStore.activeDataMap).flat();

  if (scope.value === 'pool' && hasCurrentPool.value && efStore.currentPoolKey) {
    const poolKey = efStore.currentPoolKey;
    const items = efStore.activeDataMap[poolKey] || [];
    const poolId = items[0]?.poolId || '';
    const stats = calculatePoolStats(items);
    const perPoolPity = calculatePerPoolPity(efStore.activeDataMap, efStore.activePoolOrder);
    const currentPity = perPoolPity[poolKey] ?? 0;
    const hardPity = isWeapon ? 40 : 80;

    const bannerInfo = metaStore.getPoolBannerUrls(dataType, poolId, poolKey);
    const resolvedPoolId = poolId || bannerInfo.meta?.poolId || '';
    const baseName = parsePoolKey(poolKey).name;
    const targetUp = efStore.poolConfig[baseName] || bannerInfo.meta?.up6Name || '';

    // 单池 6★ 按最新出货在前展示，并基于全量流水计算跨池继承水位
    const sixDetails = calculateSixStarDetails(items, false, allFlatItems).reverse();
    const paidPities = sixDetails
      .filter((d) => typeof d.pityText === 'number')
      .map((d) => (d.inheritedPity ?? 0) + (d.pityText as number));
    const singleAvg =
      paidPities.length > 0
        ? +(paidPities.reduce((a, b) => a + b, 0) / paidPities.length).toFixed(1)
        : 0;

    const freeCount = stats.total - stats.notFreeTotal;
    const isLimitedChar =
      !isWeapon && resolvedPoolId !== 'standard' && resolvedPoolId !== 'beginner';
    const pityIsWarn =
      currentPity >= hardPity || (isLimitedChar && currentPity >= PITY_BOOST_START);
    const remainPity = Math.max(0, hardPity - currentPity);
    const off = targetUp ? calculateOffRate(items, efStore.poolConfig) : null;

    const metrics: CardMetricItem[] = [
      {
        label: t('summary.poolTotal'),
        value: String(stats.total),
        valueSuffix: unit,
        subText:
          freeCount > 0
            ? t('exportCard.paidAndFree', { paid: stats.notFreeTotal, free: freeCount })
            : t('exportCard.poolTotalSub'),
      },
      {
        label: t('summary.total6Count'),
        value: String(stats.sixStarCount),
        subText: t('exportCard.overallRateSub', { rate: stats.rate }),
        tone: 'accent',
      },
      {
        label: t('stats.avgPity'),
        value: singleAvg > 0 ? String(singleAvg) : '-',
        valueSuffix: singleAvg > 0 ? unit : undefined,
        subText:
          off && off.sixStarCount > 0
            ? `${off.upCount} UP // ${off.offCount} ${t('chart.labelOff')}`
            : t('exportCard.avgPitySub'),
      },
      {
        label: t('summary.currentPity'),
        value: String(currentPity),
        valueSuffix: `/ ${hardPity}`,
        subText:
          isLimitedChar && currentPity >= PITY_BOOST_START
            ? t('exportCard.softPitySub')
            : t('exportCard.remainPitySub', { count: remainPity, unit }),
        tone: pityIsWarn ? 'warn' : 'default',
      },
    ];

    return {
      theme: cardTheme.value,
      scope: 'pool',
      tagText: resolvePoolTag(resolvedPoolId),
      title: formatPoolLabel(poolKey),
      subtitlePrefix: dimText,
      subtitleHighlight: targetUp || undefined,
      subtitleHighlightTone: 'sixStar',
      serverLabel,
      uidText,
      generatedAt,
      bannerPrimaryUrl: bannerInfo.primary,
      bannerFallbackUrl: bannerInfo.fallback,
      metrics,
      rarity: {
        total: stats.total,
        six: stats.sixStarCount,
        five: stats.fiveStarCount,
        four: stats.fourStarCount,
      },
      sixStars: buildSixStarCards(sixDetails, isWeapon, poolKey, false),
      sixStarCountLabel: t('exportCard.sixCountLabel', { count: sixDetails.length }),
    };
  }

  if (!hasAllPools.value) return null;

  const items = efStore.allPoolsMergedItems;
  const poolCount = Object.keys(efStore.activeDataMap).filter(
    (k) => (efStore.activeDataMap[k]?.length ?? 0) > 0,
  ).length;
  const stats = calculatePoolStats(items);
  const avg = calculateAvgPity(items);
  const off = calculateOffRate(items, efStore.poolConfig);
  const luckSpeedKey = calculateLuckLevel(avg.avgPity, avg.sixStarCount, isWeapon);
  const luckUpKey = calculateUpLevel(off.upCount, off.sixStarCount, isWeapon);

  // 全池模式严格按时间倒序展示所有 6★（最新出货排最前）
  const sixDetails = calculateSixStarDetails(items, false).reverse();

  const metrics: CardMetricItem[] = [
    {
      label: t('summary.totalDraws'),
      value: String(stats.total),
      valueSuffix: unit,
      subText: t('exportCard.poolCountSub', { count: poolCount }),
    },
    {
      label: t('summary.total6Count'),
      value: String(stats.sixStarCount),
      subText: t('exportCard.overallRateSub', { rate: stats.rate }),
      tone: 'accent',
    },
    {
      label: t('stats.avgPity'),
      value: avg.avgPity > 0 ? String(avg.avgPity) : '-',
      valueSuffix: avg.avgPity > 0 ? unit : undefined,
      subText: luckSpeedKey
        ? `${t('stats.luckSpeedPrefix')} // ${t(luckSpeedKey)}`
        : t('stats.total6Star', { count: avg.sixStarCount }),
    },
    {
      label: t('summary.offRate'),
      value: off.sixStarCount > 0 ? `${off.offRate}%` : '-',
      subText:
        off.sixStarCount > 0
          ? `${off.upCount} UP // ${off.offCount} ${t('chart.labelOff')}${luckUpKey ? ` // ${t(luckUpKey)}` : ''}`
          : t('exportCard.noUpData'),
    },
  ];

  return {
    theme: cardTheme.value,
    scope: 'all',
    tagText: t('exportCard.tagAllPools'),
    title: t('rare.allPoolsTitle'),
    subtitlePrefix: dimText,
    subtitleHighlight: t('exportCard.poolCountSub', { count: poolCount }),
    subtitleHighlightTone: 'normal',
    serverLabel,
    uidText,
    generatedAt,
    metrics,
    rarity: {
      total: stats.total,
      six: stats.sixStarCount,
      five: stats.fiveStarCount,
      four: stats.fourStarCount,
    },
    sixStars: buildSixStarCards(sixDetails, isWeapon, '', true),
    sixStarCountLabel: t('exportCard.sixCountLabel', { count: sixDetails.length }),
  };
}

/** 重新渲染高清分享图并更新预览 Data URL 与剪贴板 Blob */
async function regenerateCard(): Promise<void> {
  const payload = buildRenderPayload();
  if (!payload) {
    previewUrl.value = '';
    previewBlob.value = null;
    renderError.value = t('exportCard.noData');
    return;
  }

  const seq = ++renderSeq;
  isRendering.value = true;
  renderError.value = '';
  try {
    const result = await renderBattleCard(payload);
    if (seq !== renderSeq) return;
    previewUrl.value = result.dataUrl;
    previewBlob.value = result.blob;
    previewDimensions.value = { width: result.width * 2, height: result.height * 2 };
  } catch (err) {
    if (seq !== renderSeq) return;
    console.error('Failed to render battle card:', err);
    renderError.value = t('exportCard.renderFailed');
  } finally {
    if (seq === renderSeq) {
      isRendering.value = false;
    }
  }
}

watch(
  () => appStore.exportCardOpen,
  (open) => {
    if (!open) {
      renderSeq++;
      return;
    }
    const defaultAll =
      efStore.currentTab === 'all' ||
      (efStore.currentTab === 'stats' && efStore.isAllPoolsMode) ||
      !hasCurrentPool.value;
    const nextScope: CardScope = defaultAll ? 'all' : 'pool';
    const nextTheme: ThemeMode = appStore.theme;
    const nextUidMode: UidDisplayMode = hasUid.value ? 'masked' : 'hidden';

    const changed =
      scope.value !== nextScope ||
      cardTheme.value !== nextTheme ||
      uidMode.value !== nextUidMode;

    scope.value = nextScope;
    cardTheme.value = nextTheme;
    uidMode.value = nextUidMode;

    // 选项未变化时下方监听不会触发，需主动绘制一次
    // 选项有变化则交由下方监听统一触发，避免重复渲染
    if (!changed) {
      void regenerateCard();
    }
  },
);

watch([scope, uidMode, cardTheme], () => {
  if (!appStore.exportCardOpen) return;
  void regenerateCard();
});

function buildDefaultFilename(): string {
  const type = efStore.activeDataType;
  const datePart = formatDateCompact();
  if (scope.value === 'pool' && efStore.currentPoolKey) {
    const safePool = formatPoolLabel(efStore.currentPoolKey)
      .replace(/[\\/:*?"<>|\s]+/g, '_')
      .replace(/^_+|_+$/g, '');
    return `endfield_${type}_${safePool || 'pool'}_${datePart}.png`;
  }
  return `endfield_${type}_all_${datePart}.png`;
}

async function handleCopyPng(): Promise<void> {
  if (!previewBlob.value || isCopying.value) return;
  if (
    typeof navigator.clipboard?.write !== 'function' ||
    typeof ClipboardItem === 'undefined'
  ) {
    appStore.showSnackbar({
      message: t('snackbar.cardCopyFailed'),
      type: 'warning',
    });
    return;
  }
  isCopying.value = true;
  try {
    await navigator.clipboard.write([
      new ClipboardItem({ 'image/png': previewBlob.value }),
    ]);
    appStore.showSnackbar({
      message: t('snackbar.cardCopied'),
      type: 'success',
    });
  } catch (err) {
    console.error('Copy PNG failed:', err);
    appStore.showSnackbar({
      message: t('snackbar.cardCopyFailed'),
      type: 'warning',
    });
  } finally {
    isCopying.value = false;
  }
}

async function handleSavePng(): Promise<void> {
  if (!previewUrl.value || isSaving.value) return;
  isSaving.value = true;
  try {
    const res = await wailsApi.savePngImage(buildDefaultFilename(), previewUrl.value);
    if (res === 'success') {
      appStore.showSnackbar({
        message: t('snackbar.cardSaved'),
        type: 'success',
      });
    }
  } catch (err) {
    console.error('Save PNG failed:', err);
    appStore.showSnackbar({
      message: t('snackbar.cardSaveFailed') + String(err),
      type: 'error',
    });
  } finally {
    isSaving.value = false;
  }
}

/** 弹窗打开时支持 `Ctrl+C` 复制与 `Ctrl+S` 保存，有文本选区时放行默认复制 */
function onModalKeydown(e: KeyboardEvent): void {
  if (!appStore.exportCardOpen || appStore.activeDialog) return;
  if (!(e.ctrlKey || e.metaKey) || e.shiftKey || e.altKey) return;

  const target = e.target as HTMLElement | null;
  const tag = target?.tagName;
  if (tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT') return;

  const key = e.key.toLowerCase();
  if (key === 'c') {
    if (window.getSelection()?.toString()) return;
    if (!previewBlob.value || isRendering.value || isCopying.value) return;
    e.preventDefault();
    void handleCopyPng();
    return;
  }

  if (key === 's') {
    if (!previewUrl.value || isRendering.value || isSaving.value) return;
    e.preventDefault();
    void handleSavePng();
  }
}

onMounted(() => {
  document.addEventListener('keydown', onModalKeydown);
});

onBeforeUnmount(() => {
  document.removeEventListener('keydown', onModalKeydown);
});
</script>

<template>
  <Teleport to="body">
    <div
      v-if="appStore.exportCardOpen"
      class="export-card-backdrop"
      @click.self="appStore.closeExportCard()"
    >
      <div class="export-card-modal" role="dialog" aria-modal="true">
        <div class="corner-top-left"></div>
        <div class="corner-bottom-right"></div>

        <div class="export-card-header">
          <div class="export-card-title-group">
            <span class="export-card-title">{{ t('exportCard.title') }}</span>
            <span v-if="previewDimensions.width > 0" class="export-card-dim">
              {{ previewDimensions.width }} × {{ previewDimensions.height }} PNG
            </span>
          </div>
          <button
            type="button"
            class="export-card-close"
            @click="appStore.closeExportCard()"
          >
            ×
          </button>
        </div>

        <div class="export-card-toolbar">
          <div class="export-card-group">
            <span class="export-card-group__label">{{ t('exportCard.scope') }}</span>
            <div class="export-card-seg">
              <button
                type="button"
                class="export-card-seg__btn"
                :class="{ active: scope === 'pool' }"
                :disabled="!hasCurrentPool"
                @click="scope = 'pool'"
              >
                {{ t('exportCard.scopePool') }}
              </button>
              <button
                type="button"
                class="export-card-seg__btn"
                :class="{ active: scope === 'all' }"
                :disabled="!hasAllPools"
                @click="scope = 'all'"
              >
                {{ t('exportCard.scopeAll') }}
              </button>
            </div>
          </div>

          <div v-if="hasUid" class="export-card-group">
            <span class="export-card-group__label">{{ t('exportCard.uidLabel') }}</span>
            <div class="export-card-seg">
              <button
                type="button"
                class="export-card-seg__btn"
                :class="{ active: uidMode === 'masked' }"
                @click="uidMode = 'masked'"
              >
                {{ t('exportCard.uidMasked') }}
              </button>
              <button
                type="button"
                class="export-card-seg__btn"
                :class="{ active: uidMode === 'hidden' }"
                @click="uidMode = 'hidden'"
              >
                {{ t('exportCard.uidHidden') }}
              </button>
              <button
                type="button"
                class="export-card-seg__btn"
                :class="{ active: uidMode === 'full' }"
                @click="uidMode = 'full'"
              >
                {{ t('exportCard.uidFull') }}
              </button>
            </div>
          </div>

          <div class="export-card-group">
            <span class="export-card-group__label">{{ t('exportCard.themeLabel') }}</span>
            <div class="export-card-seg">
              <button
                type="button"
                class="export-card-seg__btn"
                :class="{ active: cardTheme === 'night' }"
                @click="cardTheme = 'night'"
              >
                {{ t('exportCard.themeNight') }}
              </button>
              <button
                type="button"
                class="export-card-seg__btn"
                :class="{ active: cardTheme === 'day' }"
                @click="cardTheme = 'day'"
              >
                {{ t('exportCard.themeDay') }}
              </button>
            </div>
          </div>
        </div>

        <div class="export-card-stage">
          <div v-if="renderError" class="export-card-status">
            {{ renderError }}
          </div>
          <div v-else-if="!previewUrl && isRendering" class="export-card-status">
            {{ t('exportCard.rendering') }}
          </div>
          <div v-else class="export-card-preview-wrap">
            <img
              v-if="previewUrl"
              :src="previewUrl"
              :alt="t('exportCard.title')"
              class="export-card-preview"
              :class="{ 'is-updating': isRendering }"
            />
          </div>
        </div>

        <div class="export-card-footer">
          <span class="export-card-hint">{{ t('exportCard.localHint') }}</span>
          <div class="export-card-actions">
            <button
              type="button"
              class="ef-dialog-btn ef-dialog-btn--cancel"
              :disabled="!previewBlob || isRendering || isCopying"
              @click="handleCopyPng"
            >
              {{ isCopying ? t('exportCard.copying') : t('exportCard.copyBtn') }}
            </button>
            <button
              type="button"
              class="ef-dialog-btn ef-dialog-btn--confirm"
              :disabled="!previewUrl || isRendering || isSaving"
              @click="handleSavePng"
            >
              {{ isSaving ? t('exportCard.saving') : t('exportCard.saveBtn') }}
            </button>
          </div>
        </div>
      </div>
    </div>
  </Teleport>
</template>
