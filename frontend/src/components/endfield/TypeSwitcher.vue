<script setup lang="ts">
import { computed } from 'vue';
import { useEndFieldStore } from '@/stores/endfield';
import type { EndFieldDataType } from '@/types/endfield';
import { t } from '@/i18n';

const efStore = useEndFieldStore();

const visualDataType = computed<EndFieldDataType>(() => {
  if (efStore.visualTab === 'char' || efStore.visualTab === 'weapon') {
    return efStore.visualTab;
  }
  return efStore.lastDataType;
});

const visualIsAll = computed<boolean>(() => {
  if (efStore.visualTab === 'char' || efStore.visualTab === 'weapon') return false;
  if (efStore.visualTab === 'all') return true;
  return efStore.isAllPoolsMode;
});

const dataHint = computed(() => (visualDataType.value === 'char' ? 'CHAR' : 'WEAPON'));
const statsHint = computed(() => (visualIsAll.value ? 'ALL' : dataHint.value));
</script>

<template>
  <div class="type-switcher">
    <button
      type="button"
      class="type-btn"
      :class="{ active: efStore.visualTab === 'char' }"
      @click="efStore.switchTab('char')"
    >
      {{ t('typeSwitcher.char') }}
    </button>
    <button
      type="button"
      class="type-btn"
      :class="{ active: efStore.visualTab === 'weapon' }"
      @click="efStore.switchTab('weapon')"
    >
      {{ t('typeSwitcher.weapon') }}
    </button>
    <button
      type="button"
      class="type-btn"
      :class="{ active: efStore.visualTab === 'all' }"
      @click="efStore.switchTab('all')"
    >
      [ {{ t('typeSwitcher.all') }} ({{ dataHint }}) ]
    </button>
    <button
      type="button"
      class="type-btn"
      :class="{ active: efStore.visualTab === 'stats' }"
      @click="efStore.switchTab('stats')"
    >
      [ {{ t('typeSwitcher.stats') }} ({{ statsHint }}) ]
    </button>
  </div>
</template>
