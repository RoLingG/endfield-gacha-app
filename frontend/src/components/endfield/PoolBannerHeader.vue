<script setup lang="ts">
import { computed, ref, watch } from 'vue';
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

const primaryFailed = ref(false);
const fallbackFailed = ref(false);
const swapDirection = ref<'forward' | 'backward'>('forward');

const isSingleView = computed(() => {
  if (efStore.pendingTab === 'all' || efStore.pendingTab === 'stats') return false;
  return efStore.currentTab === 'char' || efStore.currentTab === 'weapon';
});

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
</script>

<template>
  <div class="pool-banner-wrapper" :class="{ 'pool-banner-wrapper--hidden': !shouldShow }">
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
