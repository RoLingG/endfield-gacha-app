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

const appStore = useAppStore();
const efStore = useEndFieldStore();
const metaStore = useMetadataStore();

const tbodyRef = ref<HTMLTableSectionElement | null>(null);
const jumpInputRef = ref<HTMLInputElement | null>(null);

// 本地搜索输入（300ms 防抖后写入 Store）
const localSearch = ref(efStore.filterSearchText);
let searchTimer: number | null = null;

watch(localSearch, (val) => {
  if (searchTimer !== null) window.clearTimeout(searchTimer);
  searchTimer = window.setTimeout(() => {
    efStore.filterSearchText = val.trim();
    efStore.currentHistoryPage = 1;
  }, 300);
});

watch(
  () => efStore.filterSearchText,
  (val) => {
    if (val === '' && localSearch.value !== '') {
      localSearch.value = '';
    }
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

const displayedPage = ref(1);
const slideClass = ref('');
let isAnimating = false;
let animTimer: number | null = null;
let pendingDirection: 'left' | 'right' | null = null;

watch(
  [items, () => efStore.filterSearchText, () => efStore.filterRarity, () => efStore.filterIsFree],
  () => {
    clearSlideState();
    const clamped = Math.min(Math.max(1, efStore.currentHistoryPage), totalPages.value);
    efStore.currentHistoryPage = clamped;
    displayedPage.value = clamped;
  },
);

const pageItems = computed(() => {
  const page = Math.min(Math.max(1, displayedPage.value), totalPages.value);
  const start = (page - 1) * efStore.historyPageSize;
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

function resetFilters(): void {
  if (searchTimer !== null) {
    window.clearTimeout(searchTimer);
    searchTimer = null;
  }
  localSearch.value = '';
  efStore.filterSearchText = '';
  efStore.filterRarity = 0;
  efStore.filterIsFree = -1;
  efStore.currentHistoryPage = 1;
}

function clearSlideState(): void {
  if (animTimer !== null) {
    window.clearTimeout(animTimer);
    animTimer = null;
  }
  isAnimating = false;
  pendingDirection = null;
  slideClass.value = '';
  if (tbodyRef.value) {
    tbodyRef.value.style.removeProperty('height');
  }
}

function animateToPage(targetPage: number, direction: 'left' | 'right'): void {
  const tbody = tbodyRef.value;
  if (!tbody) {
    displayedPage.value = targetPage;
    return;
  }

  if (isAnimating) {
    if (animTimer !== null) window.clearTimeout(animTimer);
    pendingDirection = direction;
    animTimer = window.setTimeout(() => {
      clearSlideState();
      displayedPage.value = efStore.currentHistoryPage;
      if (pendingDirection) {
        animateToPage(efStore.currentHistoryPage, pendingDirection);
      }
    }, 150);
    return;
  }

  isAnimating = true;
  const outCls = direction === 'left' ? 'history-slide-out-left' : 'history-slide-out-right';
  const inCls = direction === 'left' ? 'history-slide-in-right' : 'history-slide-in-left';

  slideClass.value = outCls;

  const onOutEnd = () => {
    const oldHeight = tbody.offsetHeight;
    displayedPage.value = targetPage;
    slideClass.value = '';

    nextTick(() => {
      const newHeight = tbody.offsetHeight;
      if (oldHeight !== newHeight) {
        tbody.style.height = `${oldHeight}px`;
        slideClass.value = inCls;
        const start = performance.now();
        const duration = 100;
        const step = (now: number) => {
          const progress = Math.min((now - start) / duration, 1);
          const eased = 1 - Math.pow(1 - progress, 3);
          tbody.style.height = `${oldHeight + (newHeight - oldHeight) * eased}px`;
          if (progress < 1) {
            requestAnimationFrame(step);
          } else {
            tbody.style.removeProperty('height');
            slideClass.value = '';
            isAnimating = false;
          }
        };
        requestAnimationFrame(step);
      } else {
        slideClass.value = inCls;
        tbody.addEventListener(
          'animationend',
          () => {
            slideClass.value = '';
            isAnimating = false;
          },
          { once: true },
        );
      }
    });
  };

  tbody.addEventListener('animationend', onOutEnd, { once: true });
}

function changePage(delta: number): void {
  if (!hasAnyData.value) return;
  const next = efStore.currentHistoryPage + delta;
  if (next < 1 || next > totalPages.value) return;
  efStore.currentHistoryPage = next;
  animateToPage(next, delta > 0 ? 'left' : 'right');
}

// 双击页码内联跳页状态
const editingPage = ref(false);
const pageInputVal = ref('');

async function startEditPage(): Promise<void> {
  if (!hasAnyData.value) return;
  editingPage.value = true;
  pageInputVal.value = String(efStore.currentHistoryPage);
  await nextTick();
  jumpInputRef.value?.focus();
  jumpInputRef.value?.select();
}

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
  if (parsed !== efStore.currentHistoryPage) {
    efStore.currentHistoryPage = parsed;
    displayedPage.value = parsed;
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
    filteredItems.value.length - ((displayedPage.value - 1) * efStore.historyPageSize + idx);
  return String(num).padStart(2, '0');
}

function getRarityClass(rarity: number): string {
  if (rarity === 6) return 'history-rarity--6';
  if (rarity === 5) return 'history-rarity--5';
  if (rarity === 4) return 'history-rarity--4';
  return '';
}

function onRarityChange(e: Event): void {
  efStore.filterRarity = parseInt((e.target as HTMLSelectElement).value, 10);
  efStore.currentHistoryPage = 1;
}

function onIsFreeChange(e: Event): void {
  efStore.filterIsFree = parseInt((e.target as HTMLSelectElement).value, 10);
  efStore.currentHistoryPage = 1;
}

onBeforeUnmount(() => {
  if (searchTimer !== null) window.clearTimeout(searchTimer);
  clearSlideState();
});

defineExpose({
  changePage,
});
</script>

<template>
  <div class="history-section">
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
        <input
          v-model="localSearch"
          type="text"
          :placeholder="t('history.searchPlaceholder')"
        />
        <select :value="efStore.filterRarity" @change="onRarityChange">
          <option value="0">{{ t('history.filterAll') }}</option>
          <option value="6">6★</option>
          <option value="5">5★</option>
          <option value="4">4★</option>
        </select>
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

    <div class="history-table-container">
      <table class="ef-table">
        <thead>
          <tr>
            <th>{{ t('history.colNumber') }}</th>
            <th>{{ dataType === 'char' ? t('table.character') : t('table.weapon') }}</th>
            <th>{{ t('history.colRarity') }}</th>
            <th>{{ t('history.colPool') }}</th>
            <th>{{ t('history.colIsFree') }}</th>
          </tr>
        </thead>
        <tbody ref="tbodyRef" class="history-tbody" :class="slideClass">
          <tr v-if="!hasAnyData || pageItems.length === 0">
            <td
              colspan="5"
              style="
                text-align: center;
                color: #666;
                padding: 32px 0;
                font-weight: 600;
                font-size: 14px;
              "
            >
              {{ isAll && !hasAnyData ? t('noData.allPoolsHistory') : t('noData.history') }}
            </td>
          </tr>

          <template v-else>
            <tr
              v-for="(item, idx) in pageItems"
              :key="`${item.poolId}_${item.gachaTs}_${item.seqId}_${idx}`"
              :class="{ 'history-gift-row': !isDraw(item) }"
            >
              <template v-if="!isDraw(item)">
                <td class="history-muted-cell">-</td>
                <td>
                  <div class="history-name-cell">
                    <AssetIcon
                      :src="metaStore.getGiftIconUrl(dataType, item)"
                      :name="getGiftDisplayName(item)"
                      :rarity="item.kind === 'gift_weapon' ? (item.rarity || 6) : 0"
                      :size="28"
                      :variant="item.kind === 'gift_weapon' ? 'default' : 'gift-item'"
                    />
                    <span class="history-name-cell__text">{{ getGiftDisplayName(item) }}</span>
                    <span class="history-gift-badge">{{ t('history.giftBadge') }}</span>
                  </div>
                </td>
                <td class="history-gift-stars">☆☆☆☆☆☆</td>
                <td class="history-muted-cell">[ {{ getPoolLabel(item) }} ]</td>
                <td class="history-muted-cell">-</td>
              </template>
              <template v-else>
                <td class="history-muted-cell">{{ getDisplayNum(item, idx) }}</td>
                <td>
                  <div class="history-name-cell">
                    <AssetIcon
                      :src="metaStore.getItemIconUrl(dataType, getItemId(item), getItemName(item))"
                      :name="getItemName(item)"
                      :rarity="item.rarity"
                      :size="28"
                    />
                    <span class="history-name-cell__text">{{ getItemName(item) }}</span>
                  </div>
                </td>
                <td :class="getRarityClass(item.rarity)">
                  {{ '★'.repeat(Math.max(0, item.rarity)) }}
                </td>
                <td class="history-muted-cell">[ {{ getPoolLabel(item) }} ]</td>
                <td class="history-muted-cell">
                  {{ item.isFree ? t('history.yes') : t('history.no') }}
                </td>
              </template>
            </tr>
          </template>
        </tbody>
      </table>

      <div class="pagination-controls">
        <button
          type="button"
          class="page-btn"
          :disabled="!hasAnyData || efStore.currentHistoryPage <= 1"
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
              <span style="color: #666; font-size: 12px">/ {{ totalPages }}</span>
            </span>
          </template>
          <template v-else>
            {{ t('pagination.page') }} {{ hasAnyData ? efStore.currentHistoryPage : 0 }} /
            {{ hasAnyData ? totalPages : 0 }} {{ t('pagination.pageUnit') }}
          </template>
        </span>

        <button
          type="button"
          class="page-btn"
          :disabled="!hasAnyData || efStore.currentHistoryPage >= totalPages"
          @click="changePage(1)"
        >
          {{ t('pagination.next') }}
        </button>
      </div>
    </div>
  </div>
</template>
