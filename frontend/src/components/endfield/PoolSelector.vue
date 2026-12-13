<script setup lang="ts">
import { ref, computed, watch, onMounted, onBeforeUnmount } from 'vue';
import { useEndFieldStore } from '@/stores/endfield';
import { useMetadataStore } from '@/stores/metadata';
import { formatPoolLabel, parsePoolKey } from '@/utils/endfieldStats';
import { t } from '@/i18n';
import AssetIcon from '@/components/common/AssetIcon.vue';

const efStore = useEndFieldStore();
const metaStore = useMetadataStore();

const dropdownRef = ref<HTMLElement | null>(null);
const menuOpen = ref(false);

const poolKeys = computed(() => efStore.orderedPoolKeysDesc);
const hasPools = computed(() => poolKeys.value.length > 0);
const currentPoolKey = computed(() => efStore.currentPoolKey || '');
const dataType = computed(() => efStore.activeDataType);

function getPoolIdForKey(poolKey: string): string {
  return efStore.activeDataMap[poolKey]?.[0]?.poolId || '';
}

function getUpName(poolKey: string): string {
  const baseName = parsePoolKey(poolKey).name;
  return efStore.poolConfig[baseName] || '';
}

function getPoolIcon(poolKey: string): { url: string; isItemIcon: boolean } {
  const poolId = getPoolIdForKey(poolKey);
  const upName = getUpName(poolKey);
  return metaStore.getPoolListIcon(dataType.value, poolId, poolKey, upName);
}

const currentPoolIcon = computed(() => getPoolIcon(currentPoolKey.value));

const poolMenuItems = computed(() =>
  poolKeys.value.map((poolKey) => ({
    poolKey,
    label: formatPoolLabel(poolKey),
    upName: getUpName(poolKey),
    icon: getPoolIcon(poolKey),
  })),
);

function closeMenu(): void {
  menuOpen.value = false;
}

function toggleMenu(): void {
  menuOpen.value = !menuOpen.value;
}

function selectPool(poolKey: string): void {
  efStore.setCurrentPool(poolKey, dataType.value);
  closeMenu();
}

// 选择器折叠或切换角色/武器维度时同步收起下拉菜单
watch(
  () => efStore.shouldShowPoolSelector,
  (visible) => {
    if (!visible) closeMenu();
  },
);

watch(
  () => efStore.activeDataType,
  () => {
    closeMenu();
  },
);

function onDocumentClick(e: MouseEvent): void {
  const dd = dropdownRef.value;
  if (dd && !dd.contains(e.target as Node)) {
    closeMenu();
  }
}

onMounted(() => {
  document.addEventListener('click', onDocumentClick);
});

onBeforeUnmount(() => {
  document.removeEventListener('click', onDocumentClick);
});

defineExpose({
  closeMenu,
});
</script>

<template>
  <div
    class="pool-selector-wrapper"
    :class="{
      'pool-selector-wrapper--hidden': !efStore.shouldShowPoolSelector,
      'pool-selector-wrapper--open': menuOpen,
    }"
  >
    <div class="pool-selector-inner">
      <div v-if="hasPools" class="pool-select-container">
        <label class="pool-select-label">{{ t('pool.select') }}</label>
        <div ref="dropdownRef" class="pool-dropdown-wrapper">
          <div class="pool-display" @click="toggleMenu">
            <Transition name="pool-label-swap" mode="out-in" :duration="{ enter: 180, leave: 100 }">
              <span :key="`${dataType}_${currentPoolKey}`" class="pool-display__left">
                <AssetIcon
                  v-if="currentPoolIcon.url"
                  :src="currentPoolIcon.url"
                  :name="getUpName(currentPoolKey) || currentPoolKey"
                  :rarity="currentPoolIcon.isItemIcon ? 0 : 6"
                  :variant="currentPoolIcon.isItemIcon ? 'gift-item' : 'default'"
                  :size="24"
                />
                <span class="pool-display__text">{{ formatPoolLabel(currentPoolKey) }}</span>
              </span>
            </Transition>
          </div>

          <div class="pool-menu" :class="{ show: menuOpen }">
            <div
              v-for="item in poolMenuItems"
              :key="item.poolKey"
              class="pool-menu-item"
              :class="{ active: item.poolKey === currentPoolKey }"
              @click="selectPool(item.poolKey)"
            >
              <span class="pool-menu-item__left">
                <AssetIcon
                  v-if="item.icon.url"
                  :src="item.icon.url"
                  :name="item.upName || item.poolKey"
                  :rarity="item.icon.isItemIcon ? 0 : 6"
                  :variant="item.icon.isItemIcon ? 'gift-item' : 'default'"
                  :size="24"
                />
                <span class="pool-menu-item__name">{{ item.label }}</span>
              </span>
              <span v-if="item.upName" class="pool-menu-item__up">
                {{ item.upName }}
              </span>
            </div>
          </div>
        </div>
      </div>

      <div v-else class="pool-empty-state">
        {{ t('noData.pool') }}
      </div>
    </div>
  </div>
</template>
