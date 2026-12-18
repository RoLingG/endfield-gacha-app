<script setup lang="ts">
import { computed } from 'vue';
import { useEndFieldStore } from '@/stores/endfield';
import { calculatePoolStats } from '@/utils/endfieldStats';
import {
  JADE_PER_PULL,
  JADE_PER_STONE,
  WEAPON_QUOTA_PER_TEN,
  WEAPON_QUOTA_6STAR,
  WEAPON_QUOTA_5STAR,
  WEAPON_QUOTA_4STAR,
} from '@/utils/constants';
import { t } from '@/i18n';
import diamondIcon from '@/assets/images/item_diamond.png';
import originiumIcon from '@/assets/images/item_originium_recharge.png';
import weaponGoldIcon from '@/assets/images/item_gachabyproducts_weapongold.png';

const efStore = useEndFieldStore();

const visible = computed(() => efStore.hasActiveData);

const stats = computed(() => calculatePoolStats(efStore.activeItems));

const isChar = computed(() => efStore.activeDataType === 'char');

// 角色池按付费抽数折算嵌晶玉与衍质原石，并按各星级产出累计武库配额
// 武器池按付费十连申领次数折算消耗配额
const jadeVal = computed(() => stats.value.notFreeTotal * JADE_PER_PULL);
const stoneVal = computed(() => Math.floor(jadeVal.value / JADE_PER_STONE));
const weaponQuotaFromChar = computed(
  () =>
    stats.value.sixStarCount * WEAPON_QUOTA_6STAR +
    stats.value.fiveStarCount * WEAPON_QUOTA_5STAR +
    stats.value.fourStarCount * WEAPON_QUOTA_4STAR,
);
const weaponQuota = computed(
  () => Math.floor(stats.value.notFreeTotal / 10) * WEAPON_QUOTA_PER_TEN,
);
</script>

<template>
  <h1 class="main-title">
    <span>{{ t('main.title') }}</span>
    <span v-if="visible" class="title-currency-info">
      <span v-if="isChar" class="currency-group">
        <span class="currency-item">
          <img
            class="currency-icon"
            :src="diamondIcon"
            :alt="t('currency.Oroberyl')"
            decoding="async"
          />
          <span>{{ t('currency.Oroberyl') }}</span>
          <span class="currency-val">{{ jadeVal.toLocaleString() }}</span>
        </span>
        <span class="currency-divider">//</span>
        <span class="currency-item">
          <img
            class="currency-icon"
            :src="originiumIcon"
            :alt="t('currency.Origeometry')"
            decoding="async"
          />
          <span>{{ t('currency.Origeometry') }}</span>
          <span class="currency-val">{{ stoneVal.toLocaleString() }}</span>
        </span>
        <span class="currency-divider">//</span>
        <span class="currency-item">
          <img
            class="currency-icon"
            :src="weaponGoldIcon"
            :alt="t('currency.ArsenalTicket')"
            decoding="async"
          />
          <span>{{ t('currency.ArsenalTicket') }}</span>
          <span class="currency-val">{{ weaponQuotaFromChar.toLocaleString() }}</span>
        </span>
      </span>
      <span v-else class="currency-group">
        <span class="currency-item">
          <img
            class="currency-icon"
            :src="weaponGoldIcon"
            :alt="t('currency.ArsenalTicket')"
            decoding="async"
          />
          <span>{{ t('currency.ArsenalTicket') }}</span>
          <span class="currency-val">{{ weaponQuota.toLocaleString() }}</span>
        </span>
      </span>
    </span>
  </h1>
</template>
