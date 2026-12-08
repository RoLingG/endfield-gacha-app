<script setup lang="ts">
import { computed } from 'vue';
import { useEndFieldStore } from '@/stores/endfield';
import {
  calculatePoolStats,
  calculateSparkInfo,
  calculatePityBoost,
  calculatePerPoolPity,
  calculateOffRate,
  parsePoolKey,
} from '@/utils/endfieldStats';
import { PITY_BOOST_START } from '@/utils/constants';
import { t } from '@/i18n';

const efStore = useEndFieldStore();

const visible = computed(() => efStore.currentTab !== 'stats' && efStore.hasActiveData);
const isAll = computed(() => efStore.currentTab === 'all');
const isWeapon = computed(() => efStore.activeDataType === 'weapon');

// 单池摘要指标（含保底进度条、软保底概率提升及角色池大保底阶段）
const singleData = computed(() => {
  const poolKey = efStore.currentPoolKey;
  if (!poolKey) return null;
  const items = efStore.activeDataMap[poolKey] || [];
  const poolId = items[0]?.poolId;
  const reversed = items.slice().reverse();

  const perPoolPity = calculatePerPoolPity(efStore.activeDataMap, efStore.activePoolOrder);
  const currentPity = perPoolPity[poolKey] ?? 0;

  const stats = calculatePoolStats(items);
  const pityCount = isWeapon.value ? 40 : 80;
  const targetUp = efStore.poolConfig[parsePoolKey(poolKey).name] || null;

  let centerLabel = t('summary.poolTotal');
  let centerValue = String(stats.total);
  let centerLimit: number | null = null;
  let rightCornerSub = isWeapon.value ? t('summary.guaranteeWeapon') : t('summary.guaranteeChar');

  if (!isWeapon.value && targetUp) {
    centerLabel = t('summary.poolSpark');
    const spark = calculateSparkInfo(reversed, targetUp, poolId);
    rightCornerSub = t(spark.subKey, spark.subParams);
    centerValue = String(spark.sparkCount);
    centerLimit = spark.targetLimit;
  }

  const pityBoost = calculatePityBoost(currentPity, poolId, isWeapon.value);
  const pityPct = Math.min((currentPity / pityCount) * 100, 100);
  const pityBarColor =
    currentPity >= pityCount
      ? '#ff3b30'
      : !isWeapon.value && currentPity >= PITY_BOOST_START
        ? '#ff8c1a'
        : 'var(--ef-yellow)';
  const typeLabel = isWeapon.value ? t('summary.weapons') : t('summary.characters');

  return {
    currentPity,
    pityCount,
    pityBoost,
    pityPct,
    pityBarColor,
    centerLabel,
    centerValue,
    centerLimit,
    rightCornerSub,
    rate: stats.rate,
    sixStarCount: stats.sixStarCount,
    typeLabel,
  };
});

// 全池生涯汇总指标
const allData = computed(() => {
  const items = efStore.allPoolsMergedItems;
  const stats = calculatePoolStats(items);
  const off = calculateOffRate(items, efStore.poolConfig);
  return {
    total: stats.total,
    sixStarCount: stats.sixStarCount,
    offRate: off.offRate,
    upCount: off.upCount,
    offCount: off.offCount,
  };
});
</script>

<template>
  <div v-if="visible" class="info-strip">
    <template v-if="isAll">
      <div class="info-card">
        <div class="info-label">{{ t('summary.totalDraws') }}</div>
        <div class="info-value">{{ allData.total }}</div>
        <div class="info-sub">{{ t('summary.allPoolsCareer') }}</div>
      </div>

      <div class="info-card">
        <div class="info-label">{{ t('summary.total6Count') }}</div>
        <div class="info-value">{{ allData.sixStarCount }}</div>
        <div class="info-sub">{{ t('summary.total6Obtained') }}</div>
      </div>

      <div class="info-card">
        <div class="info-label">{{ t('summary.offRate') }}</div>
        <div class="info-value">{{ allData.offRate }}%</div>
        <div class="info-sub">
          {{ t('summary.offRateSub', { up: allData.upCount, off: allData.offCount }) }}
        </div>
      </div>
    </template>

    <template v-else-if="singleData">
      <div class="info-card">
        <div class="info-label">{{ t('summary.currentPity') }}</div>
        <div class="info-value" :style="{ color: singleData.pityBoost.pityColor }">
          {{ singleData.currentPity }}
          <span class="info-value-sub">/ {{ singleData.pityCount }}</span>
        </div>
        <div class="pity-bar">
          <div
            class="pity-bar-fill"
            :style="{
              width: `${singleData.pityPct}%`,
              background: singleData.pityBarColor,
            }"
          ></div>
        </div>
        <div class="info-sub">{{ singleData.pityBoost.pitySubText }}</div>
      </div>

      <div class="info-card">
        <div class="info-label">{{ singleData.centerLabel }}</div>
        <div class="info-value">
          {{ singleData.centerValue }}
          <span v-if="singleData.centerLimit !== null" class="info-value-sub">
            / {{ singleData.centerLimit }}
          </span>
        </div>
        <div class="info-sub">{{ singleData.rightCornerSub }}</div>
      </div>

      <div class="info-card">
        <div class="info-label">{{ t('summary.ratio') }}</div>
        <div class="info-value">{{ singleData.rate }}%</div>
        <div class="info-sub">{{ singleData.sixStarCount }} {{ singleData.typeLabel }}</div>
      </div>
    </template>
  </div>
</template>
