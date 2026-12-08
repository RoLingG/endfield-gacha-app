<script setup lang="ts">
import { computed, ref, watch, onMounted, onBeforeUnmount } from 'vue';
import { useEndFieldStore } from '@/stores/endfield';
import { useMetadataStore } from '@/stores/metadata';
import {
  formatPoolLabel,
  isRerunCharPool,
  isWeaponPool,
  parsePoolKey,
} from '@/utils/endfieldStats';
import { t } from '@/i18n';
import AssetIcon from '@/components/common/AssetIcon.vue';

const efStore = useEndFieldStore();
const metaStore = useMetadataStore();

const wrapperRef = ref<HTMLElement | null>(null);
const primaryFailed = ref(false);
const fallbackFailed = ref(false);
const swapDirection = ref<'forward' | 'backward'>('forward');

// 展开/折叠高度过渡竞态守卫：避免快速切页或反向触发时旧回调误改样式
let animSeq = 0;
let activeRaf: number | null = null;
let activeEnd: ((e: TransitionEvent) => void) | null = null;

const isSingleView = computed(
  () => efStore.currentTab === 'char' || efStore.currentTab === 'weapon',
);

const poolKey = computed(() => efStore.currentPoolKey || '');
const poolId = computed(() => efStore.currentPoolItems[0]?.poolId || '');
const dataType = computed(() => efStore.activeDataType);

const bannerInfo = computed(() =>
  metaStore.getPoolBannerUrls(dataType.value, poolId.value, poolKey.value),
);

const resolvedPoolId = computed(() => poolId.value || bannerInfo.value.meta?.poolId || '');

const isSharedStandardPool = computed(
  () => resolvedPoolId.value === 'standard' || resolvedPoolId.value === 'beginner',
);

watch([poolKey, poolId, () => bannerInfo.value.primary, () => bannerInfo.value.fallback], () => {
  primaryFailed.value = false;
  fallbackFailed.value = false;
});

watch(
  [dataType, poolKey],
  ([nextType, nextPool], [prevType, prevPool]) => {
    if (nextType !== prevType) {
      swapDirection.value = efStore.tabDirection;
      return;
    }
    if (nextPool && prevPool && nextPool !== prevPool) {
      const keys = efStore.orderedPoolKeysDesc;
      const prevIdx = keys.indexOf(prevPool);
      const nextIdx = keys.indexOf(nextPool);
      if (prevIdx !== -1 && nextIdx !== -1) {
        swapDirection.value = nextIdx >= prevIdx ? 'forward' : 'backward';
      }
    }
  },
);

const activeBannerSrc = computed(() => {
  if (bannerInfo.value.primary && !primaryFailed.value) return bannerInfo.value.primary;
  if (bannerInfo.value.fallback && !fallbackFailed.value) return bannerInfo.value.fallback;
  return '';
});

const upName = computed(() => {
  const baseName = parsePoolKey(poolKey.value).name;
  return efStore.poolConfig[baseName] || bannerInfo.value.meta?.up6Name || '';
});

const upIconUrl = computed(() =>
  metaStore.getPoolUpIconUrl(dataType.value, poolId.value, poolKey.value, upName.value),
);

const poolTagText = computed(() => {
  const id = resolvedPoolId.value;
  if (id === 'standard') return t('banner.poolTagStandard');
  if (id === 'beginner') return t('banner.poolTagBeginner');
  if (isRerunCharPool(id)) return t('banner.poolTagRerun');
  if (isWeaponPool(id)) return t('banner.poolTagWeapon');
  return t('banner.poolTagLimited');
});

const bannerTransitionName = computed(() =>
  swapDirection.value === 'backward' ? 'banner-swap-backward' : 'banner-swap-forward',
);

const activeSlide = computed(() => ({
  key: `${dataType.value}_${poolKey.value}`,
  poolKey: poolKey.value,
  poolId: resolvedPoolId.value,
  isSharedStandard: isSharedStandardPool.value,
  label: formatPoolLabel(poolKey.value),
  bannerSrc: activeBannerSrc.value,
  upName: upName.value,
  upIconUrl: upIconUrl.value,
  poolTagText: poolTagText.value,
}));

const shouldShow = computed(() => {
  if (!isSingleView.value || !efStore.hasActiveData || !poolKey.value) return false;
  return Boolean(activeBannerSrc.value || upIconUrl.value);
});

/** 仅针对当前生效横幅地址执行两级降级（本地主图 → 远程兜底图 → 隐藏背景） */
function onBannerError(failedSrc: string): void {
  if (failedSrc !== activeBannerSrc.value) return;
  if (bannerInfo.value.primary && !primaryFailed.value) {
    primaryFailed.value = true;
  } else {
    fallbackFailed.value = true;
  }
}

function cleanupAnim(): void {
  if (activeRaf !== null) {
    cancelAnimationFrame(activeRaf);
    activeRaf = null;
  }
  const el = wrapperRef.value;
  if (el && activeEnd) {
    el.removeEventListener('transitionend', activeEnd);
    activeEnd = null;
  }
}

/** 通过显式起始帧与 rAF 目标帧驱动横幅容器的平滑展开/折叠 */
function animateVisibility(visible: boolean): void {
  const el = wrapperRef.value;
  if (!el) return;

  cleanupAnim();
  const seq = ++animSeq;

  if (visible) {
    const startH = el.offsetHeight;
    const targetH = 112;
    el.dataset.bannerState = 'shown';
    el.style.transition = 'none';
    el.style.overflow = 'hidden';
    el.style.height = `${startH}px`;
    if (startH === 0) {
      el.style.marginBottom = '0px';
      el.style.opacity = '0';
    }
    void el.offsetHeight;

    el.style.transition =
      'height .25s ease-out, opacity .20s ease-out, margin-bottom .25s ease-in';

    const onEnd = (e: TransitionEvent) => {
      if (e.propertyName !== 'height') return;
      if (seq !== animSeq || el.dataset.bannerState !== 'shown') return;
      el.removeEventListener('transitionend', onEnd);
      activeEnd = null;
      el.style.transition = '';
    };
    activeEnd = onEnd;
    el.addEventListener('transitionend', onEnd);

    activeRaf = requestAnimationFrame(() => {
      activeRaf = null;
      if (seq !== animSeq || el.dataset.bannerState !== 'shown') return;
      el.style.height = `${targetH}px`;
      el.style.opacity = '1';
      el.style.marginBottom = '20px';
      el.style.pointerEvents = '';
    });
  } else {
    el.dataset.bannerState = 'hidden';
    const startH = el.offsetHeight;
    el.style.transition = 'none';
    el.style.overflow = 'hidden';
    el.style.height = `${startH}px`;
    el.style.pointerEvents = 'none';
    void el.offsetHeight;

    el.style.transition =
      'height .25s ease-in, opacity .20s ease-out, margin-bottom .25s ease-in';

    activeRaf = requestAnimationFrame(() => {
      activeRaf = null;
      if (seq !== animSeq || el.dataset.bannerState !== 'hidden') return;
      el.style.height = '0px';
      el.style.opacity = '0';
      el.style.marginBottom = '0px';
    });
  }
}

watch(
  shouldShow,
  (visible) => {
    animateVisibility(visible);
  },
  { flush: 'post' },
);

onMounted(() => {
  const el = wrapperRef.value;
  if (!el) return;
  if (shouldShow.value) {
    el.dataset.bannerState = 'shown';
    el.style.height = '112px';
    el.style.opacity = '1';
    el.style.marginBottom = '20px';
  } else {
    el.dataset.bannerState = 'hidden';
    el.style.height = '0px';
    el.style.opacity = '0';
    el.style.marginBottom = '0px';
    el.style.overflow = 'hidden';
    el.style.pointerEvents = 'none';
  }
});

onBeforeUnmount(() => {
  cleanupAnim();
});
</script>

<template>
  <div ref="wrapperRef" class="pool-banner-wrapper">
    <div class="pool-banner-card">
      <Transition :name="bannerTransitionName" :duration="{ enter: 260, leave: 180 }">
        <div :key="activeSlide.key" class="pool-banner-layer">
          <img
            v-if="activeSlide.bannerSrc"
            class="pool-banner-bg"
            :class="{ 'pool-banner-bg--standard': activeSlide.isSharedStandard }"
            :src="activeSlide.bannerSrc"
            :alt="activeSlide.label"
            decoding="async"
            @error="onBannerError(activeSlide.bannerSrc)"
          />
          <div class="pool-banner-info">
            <AssetIcon
              v-if="activeSlide.upIconUrl || activeSlide.upName"
              :src="activeSlide.upIconUrl"
              :name="activeSlide.upName || activeSlide.poolKey"
              :rarity="6"
              :size="76"
            />
            <div
              class="pool-banner-meta"
              :class="{ 'pool-banner-meta--compact': !activeSlide.upName }"
            >
              <div class="pool-banner-tags">
                <span class="pool-banner-tag">{{ activeSlide.poolTagText }}</span>
                <span v-if="activeSlide.poolId" class="pool-banner-id">{{ activeSlide.poolId }}</span>
              </div>
              <div class="pool-banner-title">{{ activeSlide.label }}</div>
              <div v-if="activeSlide.upName" class="pool-banner-up">
                <span>{{ t('banner.upTarget') }}:</span>
                <b>{{ activeSlide.upName }}</b>
              </div>
            </div>
          </div>
        </div>
      </Transition>
    </div>
  </div>
</template>
