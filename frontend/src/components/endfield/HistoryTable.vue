<script setup lang="ts">
import { ref, computed, watch, nextTick, onBeforeUnmount } from 'vue';
import { useAppStore } from '@/stores/app';
import { useEndFieldStore } from '@/stores/endfield';
import { useMetadataStore } from '@/stores/metadata';
import {
  formatPoolLabel,
  getGiftFallbackKey,
  getItemId,
  getItemName,
  isDraw,
  makePoolKey,
} from '@/utils/endfieldStats';
import type { GachaRecord } from '@/types/endfield';
import { t } from '@/i18n';
import AssetIcon from '@/components/common/AssetIcon.vue';

type PageTransitionMode = 'next' | 'prev' | 'fade';

const RARITY_OPTIONS = [
  { value: 0, labelKey: 'history.filterAllShort', tone: 'all' },
  { value: 6, label: '6★', tone: 'r6' },
  { value: 5, label: '5★', tone: 'r5' },
  { value: 4, label: '4★', tone: 'r4' },
] as const;

const appStore = useAppStore();
const efStore = useEndFieldStore();
const metaStore = useMetadataStore();

const sectionRef = ref<HTMLElement | null>(null);
const jumpInputRef = ref<HTMLInputElement | null>(null);

// 本地搜索输入（260ms 防抖同步至 Store）
const localSearch = ref(efStore.filterSearchText);
const pageTransitionMode = ref<PageTransitionMode>('fade');
let searchTimer: number | null = null;

watch(localSearch, (val) => {
  const trimmed = val.trim();
  if (trimmed === efStore.filterSearchText) return;
  if (searchTimer !== null) window.clearTimeout(searchTimer);
  searchTimer = window.setTimeout(() => {
    pageTransitionMode.value = 'fade';
    efStore.filterSearchText = trimmed;
    efStore.currentHistoryPage = 1;
  }, 260);
});

// 外部联动筛选或重置时立即同步输入框，并取消未触发的防抖定时器避免覆盖新条件
watch(
  () => efStore.filterSearchText,
  (val) => {
    if (searchTimer !== null) {
      window.clearTimeout(searchTimer);
      searchTimer = null;
    }
    if (localSearch.value !== val) {
      localSearch.value = val;
    }
  },
);

// 响应 DashboardPanel 6★ 标签点击联动，将历史记录区平滑滚入视口
watch(
  () => efStore.historyScrollToken,
  () => {
    pageTransitionMode.value = 'fade';
    nextTick(() => {
      sectionRef.value?.scrollIntoView({ behavior: 'smooth', block: 'nearest' });
    });
  },
);

const isAll = computed(() => efStore.currentTab === 'all');
const dataType = computed(() => efStore.activeDataType);
const items = computed(() => efStore.activeItems);

function getGiftDisplayName(item: GachaRecord): string {
  return (
    item.nameText ||
    item.charName ||
    item.weaponName ||
    t(getGiftFallbackKey(item))
  );
}

// 预计算原始真实抽卡序号（跳过非抽卡赠礼记录），保证筛选时不改变原始抽数编号
const originalNumberMap = computed(() => {
  const map = new WeakMap<GachaRecord, number>();
  let drawCount = 0;
  const arr = items.value;
  for (let i = arr.length - 1; i >= 0; i--) {
    if (isDraw(arr[i])) {
      drawCount++;
      map.set(arr[i], drawCount);
    }
  }
  return map;
});

const filteredItems = computed(() => {
  const search = efStore.filterSearchText.toLowerCase();
  const rarity = efStore.filterRarity;
  const isFree = efStore.filterIsFree;

  return items.value.filter((item) => {
    if (search) {
      const name = isDraw(item)
        ? getItemName(item).toLowerCase()
        : getGiftDisplayName(item).toLowerCase();
      if (!name.includes(search)) return false;
    }
    if (rarity > 0 && item.rarity !== rarity) return false;
    if (isFree === 0 && item.isFree) return false;
    if (isFree === 1 && !item.isFree) return false;
    return true;
  });
});

const totalPages = computed(() =>
  Math.max(1, Math.ceil(filteredItems.value.length / efStore.historyPageSize)),
);

// 数据源或筛选条件变更时采用淡入淡出过渡，并将当前页码钳制在有效范围内
watch(
  [items, () => efStore.filterSearchText, () => efStore.filterRarity, () => efStore.filterIsFree],
  () => {
    pageTransitionMode.value = 'fade';
    const clamped = Math.min(Math.max(1, efStore.currentHistoryPage), totalPages.value);
    if (efStore.currentHistoryPage !== clamped) {
      efStore.currentHistoryPage = clamped;
    }
  },
);

const currentPage = computed(() =>
  Math.min(Math.max(1, efStore.currentHistoryPage), totalPages.value),
);

const pageItems = computed(() => {
  const start = (currentPage.value - 1) * efStore.historyPageSize;
  return filteredItems.value.slice(start, start + efStore.historyPageSize);
});

const hasAnyData = computed(() => efStore.hasActiveData);

const hasActiveFilter = computed(() =>
  Boolean(
    localSearch.value.trim() ||
      efStore.filterSearchText ||
      efStore.filterRarity > 0 ||
      efStore.filterIsFree !== -1,
  ),
);

const isFilteredEmpty = computed(
  () => hasAnyData.value && hasActiveFilter.value && filteredItems.value.length === 0,
);

// 多页状态下固定为每页行数高度，消除末页条数较少时翻页栏上下跳动
const stageMinRows = computed(() => {
  if (!hasAnyData.value || filteredItems.value.length === 0) return 0;
  return totalPages.value > 1 ? efStore.historyPageSize : pageItems.value.length;
});

const pageTransitionName = computed(() => `history-page-${pageTransitionMode.value}`);

const pageRenderKey = computed(
  () =>
    `${efStore.currentTab}_${efStore.currentPoolKey || ''}_${currentPage.value}_${efStore.filterRarity}_${efStore.filterIsFree}_${efStore.filterSearchText}`,
);

/** 清空全部搜索与筛选条件并回到第一页 */
function resetFilters(): void {
  if (searchTimer !== null) {
    window.clearTimeout(searchTimer);
    searchTimer = null;
  }
  pageTransitionMode.value = 'fade';
  localSearch.value = '';
  efStore.resetFilters();
}

/** 切换星级分段筛选并重置至第一页 */
function selectRarity(rarity: number): void {
  if (efStore.filterRarity === rarity) return;
  pageTransitionMode.value = 'fade';
  efStore.filterRarity = rarity;
  efStore.currentHistoryPage = 1;
}

/** 切换常规 / 免费来源筛选并重置至第一页 */
function onIsFreeChange(e: Event): void {
  pageTransitionMode.value = 'fade';
  efStore.filterIsFree = parseInt((e.target as HTMLSelectElement).value, 10);
  efStore.currentHistoryPage = 1;
}

/** 按相对偏移翻页并同步左右滑动方向（同时通过 `defineExpose` 供全局方向键快捷键调用） */
function changePage(delta: number): void {
  if (!hasAnyData.value) return;
  const next = currentPage.value + delta;
  if (next < 1 || next > totalPages.value) return;
  pageTransitionMode.value = delta > 0 ? 'next' : 'prev';
  efStore.currentHistoryPage = next;
}

// 双击页码内联跳页状态
const editingPage = ref(false);
const pageInputVal = ref('');

async function startEditPage(): Promise<void> {
  if (!hasAnyData.value) return;
  editingPage.value = true;
  pageInputVal.value = String(currentPage.value);
  await nextTick();
  jumpInputRef.value?.focus();
  jumpInputRef.value?.select();
}

/** 校验并提交内联输入的跳转页码，越界时弹出提示 */
function confirmPageJump(): void {
  if (!editingPage.value) return;
  const parsed = parseInt(pageInputVal.value, 10);
  editingPage.value = false;
  if (Number.isNaN(parsed) || parsed < 1 || parsed > totalPages.value) {
    appStore.showSnackbar({
      message: t('pagination.invalidPage', { total: totalPages.value }),
      type: 'warning',
    });
    return;
  }
  if (parsed !== currentPage.value) {
    pageTransitionMode.value = 'fade';
    efStore.currentHistoryPage = parsed;
  }
}

function onJumpKeydown(e: KeyboardEvent): void {
  if (e.key === 'Enter') {
    e.preventDefault();
    confirmPageJump();
  } else if (e.key === 'Escape') {
    e.preventDefault();
    editingPage.value = false;
  }
}

function onJumpInput(e: Event): void {
  const target = e.target as HTMLInputElement;
  pageInputVal.value = target.value.replace(/[^0-9]/g, '');
}

function getPoolLabel(item: GachaRecord): string {
  if (isAll.value) {
    return formatPoolLabel(makePoolKey(item.poolName, item.poolVersion));
  }
  return formatPoolLabel(efStore.currentPoolKey || makePoolKey(item.poolName, item.poolVersion));
}

function getDisplayNum(item: GachaRecord, idx: number): string {
  const num =
    originalNumberMap.value.get(item) ??
    filteredItems.value.length - ((currentPage.value - 1) * efStore.historyPageSize + idx);
  return String(num).padStart(2, '0');
}

function getRarityClass(rarity: number): string {
  if (rarity === 6) return 'history-rarity--6';
  if (rarity === 5) return 'history-rarity--5';
  if (rarity === 4) return 'history-rarity--4';
  return '';
}

function getRowClasses(item: GachaRecord): Record<string, boolean> {
  if (!isDraw(item)) {
    return { 'history-row--gift': true };
  }
  return {
    'history-row--r6': item.rarity === 6,
    'history-row--r5': item.rarity === 5,
  };
}

onBeforeUnmount(() => {
  if (searchTimer !== null) window.clearTimeout(searchTimer);
});

defineExpose({
  changePage,
});
</script>

<template>
  <section ref="sectionRef" class="history-section">
    <!-- 标题与快捷筛选栏 -->
    <div class="section-title">
      <span>{{ t('history.title') }}</span>
      <div class="history-filter-bar">
        <span
          v-if="hasAnyData"
          class="history-filter-count"
          :class="{ 'history-filter-count--filtered': hasActiveFilter }"
        >
          {{ t('history.matchCount', { matched: filteredItems.length, total: items.length }) }}
        </span>

        <div class="history-rarity-seg" role="group" aria-label="按星级筛选">
          <button
            v-for="opt in RARITY_OPTIONS"
            :key="opt.value"
            type="button"
            class="history-rarity-seg__btn"
            :class="[
              `history-rarity-seg__btn--${opt.tone}`,
              { active: efStore.filterRarity === opt.value },
            ]"
            @click="selectRarity(opt.value)"
          >
            {{ 'labelKey' in opt ? t(opt.labelKey) : opt.label }}
          </button>
        </div>

        <input
          v-model="localSearch"
          type="text"
          :placeholder="t('history.searchPlaceholder')"
        />

        <select :value="efStore.filterIsFree" @change="onIsFreeChange">
          <option value="-1">{{ t('history.filterAllSimple') }}</option>
          <option value="0">{{ t('history.paid') }}</option>
          <option value="1">{{ t('history.free') }}</option>
        </select>

        <button
          v-if="hasActiveFilter"
          type="button"
          class="history-reset-btn"
          :title="t('history.resetFilterTip')"
          @click="resetFilters"
        >
          {{ t('history.resetFilter') }}
        </button>
      </div>
    </div>

    <!-- 五列网格列表与无回流翻页容器 -->
    <div class="history-table-container">
      <div class="history-grid-head">
        <span>{{ t('history.colNumber') }}</span>
        <span>{{ dataType === 'char' ? t('table.character') : t('table.weapon') }}</span>
        <span>{{ t('history.colRarity') }}</span>
        <span>{{ t('history.colPool') }}</span>
        <span class="history-cell-center">{{ t('history.colIsFree') }}</span>
      </div>

      <div
        class="history-list-stage"
        :style="stageMinRows > 0 ? { '--history-min-rows': stageMinRows } : undefined"
      >
        <Transition :name="pageTransitionName" mode="out-in">
          <div v-if="!hasAnyData || pageItems.length === 0" key="empty" class="history-empty-state">
            <template v-if="isFilteredEmpty">
              <span class="history-empty-state__text">{{ t('history.noMatch') }}</span>
              <button
                type="button"
                class="history-empty-state__btn"
                @click="resetFilters"
              >
                {{ t('history.clearFiltersBtn') }}
              </button>
            </template>
            <span v-else class="history-empty-state__text">
              {{ isAll && !hasAnyData ? t('noData.allPoolsHistory') : t('noData.history') }}
            </span>
          </div>

          <div
            v-else
            :key="pageRenderKey"
            class="history-page"
            :class="{ 'history-page--partial': stageMinRows > 0 && pageItems.length < stageMinRows }"
          >
            <div
              v-for="(item, idx) in pageItems"
              :key="`${item.poolId}_${item.gachaTs}_${item.seqId}_${idx}`"
              class="history-row"
              :class="getRowClasses(item)"
            >
              <template v-if="!isDraw(item)">
                <span class="history-cell history-muted-cell">-</span>
                <span class="history-cell">
                  <span class="history-name-cell">
                    <AssetIcon
                      :src="metaStore.getGiftIconUrl(dataType, item)"
                      :name="getGiftDisplayName(item)"
                      :rarity="item.kind === 'gift_weapon' ? (item.rarity || 6) : 0"
                      :size="28"
                      :variant="item.kind === 'gift_weapon' ? 'default' : 'gift-item'"
                    />
                    <span class="history-name-cell__text">{{ getGiftDisplayName(item) }}</span>
                    <span class="history-gift-badge">{{ t('history.giftBadge') }}</span>
                  </span>
                </span>
                <span class="history-cell history-gift-stars">☆☆☆☆☆☆</span>
                <span class="history-cell history-muted-cell">[ {{ getPoolLabel(item) }} ]</span>
                <span class="history-cell history-cell-center history-muted-cell">—</span>
              </template>

              <template v-else>
                <span class="history-cell history-muted-cell">{{ getDisplayNum(item, idx) }}</span>
                <span class="history-cell">
                  <span class="history-name-cell">
                    <AssetIcon
                      :src="metaStore.getItemIconUrl(dataType, getItemId(item), getItemName(item))"
                      :name="getItemName(item)"
                      :rarity="item.rarity"
                      :size="28"
                    />
                    <span class="history-name-cell__text">{{ getItemName(item) }}</span>
                  </span>
                </span>
                <span class="history-cell" :class="getRarityClass(item.rarity)">
                  {{ '★'.repeat(Math.max(0, item.rarity)) }}
                </span>
                <span class="history-cell history-muted-cell">[ {{ getPoolLabel(item) }} ]</span>
                <span class="history-cell history-cell-center">
                  <span v-if="item.isFree" class="history-free-badge">
                    {{ t('history.yes') }}
                  </span>
                  <span v-else class="history-muted-cell">—</span>
                </span>
              </template>
            </div>
          </div>
        </Transition>
      </div>

      <!-- 分页控制栏（支持双击页码内联跳转） -->
      <div class="pagination-controls">
        <button
          type="button"
          class="page-btn"
          :disabled="!hasAnyData || currentPage <= 1"
          @click="changePage(-1)"
        >
          {{ t('pagination.prev') }}
        </button>

        <span class="page-indicator" title="双击可快速跳转页码" @dblclick="startEditPage">
          <template v-if="editingPage">
            <span class="page-jump-wrap">
              <input
                ref="jumpInputRef"
                :value="pageInputVal"
                type="text"
                inputmode="numeric"
                class="page-jump-input"
                @input="onJumpInput"
                @keydown="onJumpKeydown"
                @blur="confirmPageJump"
              />
              <span class="page-jump-total">/ {{ totalPages }}</span>
            </span>
          </template>
          <template v-else>
            {{ t('pagination.page') }} {{ hasAnyData ? currentPage : 0 }} /
            {{ hasAnyData ? totalPages : 0 }} {{ t('pagination.pageUnit') }}
          </template>
        </span>

        <button
          type="button"
          class="page-btn"
          :disabled="!hasAnyData || currentPage >= totalPages"
          @click="changePage(1)"
        >
          {{ t('pagination.next') }}
        </button>
      </div>
    </div>
  </section>
</template>
