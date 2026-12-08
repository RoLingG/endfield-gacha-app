<script setup lang="ts">
import { ref, computed, watch, onMounted, onBeforeUnmount } from 'vue';
import { useEndFieldStore } from '@/stores/endfield';
import { useMetadataStore } from '@/stores/metadata';
import { formatPoolLabel, parsePoolKey } from '@/utils/endfieldStats';
import { t } from '@/i18n';
import AssetIcon from '@/components/common/AssetIcon.vue';

const efStore = useEndFieldStore();
const metaStore = useMetadataStore();

const wrapperRef = ref<HTMLElement | null>(null);
const dropdownRef = ref<HTMLElement | null>(null);
const menuRef = ref<HTMLElement | null>(null);

const menuOpen = ref(false);
const wrapperElevated = ref(false);

// 无竞态展开/折叠动画守卫（设计约束参见 docs/pool-selector-animation-fix.md）
let animSeq = 0;
let activeRaf: number | null = null;
let activeWrapperEnd: ((e: TransitionEvent) => void) | null = null;
let activeCollapseFallback: number | null = null;
let activeMenuEnd: ((e: TransitionEvent) => void) | null = null;
let menuCloseFallbackTimer: number | null = null;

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

function cleanupWrapperAnim(): void {
  if (activeRaf !== null) {
    cancelAnimationFrame(activeRaf);
    activeRaf = null;
  }
  if (activeCollapseFallback !== null) {
    window.clearTimeout(activeCollapseFallback);
    activeCollapseFallback = null;
  }
  const el = wrapperRef.value;
  if (el && activeWrapperEnd) {
    el.removeEventListener('transitionend', activeWrapperEnd);
    activeWrapperEnd = null;
  }
}

function cleanupMenuCloseListeners(): void {
  const menu = menuRef.value;
  if (menu && activeMenuEnd) {
    menu.removeEventListener('transitionend', activeMenuEnd);
    activeMenuEnd = null;
  }
  if (menuCloseFallbackTimer !== null) {
    window.clearTimeout(menuCloseFallbackTimer);
    menuCloseFallbackTimer = null;
  }
}

function openMenu(): void {
  cleanupMenuCloseListeners();
  const menu = menuRef.value;
  if (menu) {
    menu.style.transition = '';
  }
  wrapperElevated.value = true;
  menuOpen.value = true;
}

function closeMenu(immediate = false): void {
  cleanupMenuCloseListeners();
  const menu = menuRef.value;
  if (!menuOpen.value) {
    if (immediate) wrapperElevated.value = false;
    return;
  }

  if (immediate) {
    if (menu) {
      menu.style.transition = 'none';
    }
    menuOpen.value = false;
    return;
  }

  menuOpen.value = false;
  if (!menu) {
    wrapperElevated.value = false;
    return;
  }

  const handler = (e: TransitionEvent) => {
    if (e.propertyName !== 'max-height') return;
    cleanupMenuCloseListeners();
    if (!menuOpen.value) {
      wrapperElevated.value = false;
    }
  };
  activeMenuEnd = handler;
  menu.addEventListener('transitionend', handler);

  menuCloseFallbackTimer = window.setTimeout(() => {
    cleanupMenuCloseListeners();
    if (!menuOpen.value) {
      wrapperElevated.value = false;
    }
  }, 350);
}

function toggleMenu(): void {
  if (menuOpen.value) {
    closeMenu(false);
  } else {
    openMenu();
  }
}

function selectPool(poolKey: string): void {
  efStore.setCurrentPool(poolKey, dataType.value);
  closeMenu(false);
}

/** 驱动卡池选择器容器的展开/折叠动画，避免快速切页时的高度跳变与层级穿帮 */
function setWrapperVisibility(visible: boolean): void {
  const el = wrapperRef.value;
  if (!el) return;

  // 切换动画方向前先清理旧监听器与未执行的 rAF
  cleanupWrapperAnim();
  const seq = ++animSeq;

  if (visible) {
    const menu = menuRef.value;
    if (menu) menu.style.transition = '';

    // 折叠态内容始终保留在 DOM 中（height: 0; overflow: hidden），scrollHeight 即为精确目标高度
    const startH = el.offsetHeight;
    const targetH = el.scrollHeight;

    el.dataset.poolSelState = 'shown';
    el.style.overflow = 'hidden';
    el.style.transition = 'none';
    el.style.height = `${startH}px`;
    if (startH === 0) {
      el.style.marginBottom = '0px';
      el.style.opacity = '0';
    }
    // 开启 transition 前强制回流提交起始帧，防止首帧瞬跳
    void el.offsetHeight;

    el.style.transition =
      'height .25s ease-out, opacity .20s ease-out, margin-bottom .25s ease-in';

    const onEnd = (e: TransitionEvent) => {
      if (e.propertyName !== 'height') return;
      // 防止快速反向切换后过期 transitionend 误清内联样式
      if (seq !== animSeq || el.dataset.poolSelState !== 'shown') return;
      el.removeEventListener('transitionend', onEnd);
      activeWrapperEnd = null;
      el.style.height = '';
      el.style.overflow = '';
      el.style.transition = '';
    };
    activeWrapperEnd = onEnd;
    el.addEventListener('transitionend', onEnd);

    activeRaf = requestAnimationFrame(() => {
      activeRaf = null;
      if (seq !== animSeq || el.dataset.poolSelState !== 'shown') return;
      el.style.height = `${targetH}px`;
      el.style.opacity = '1';
      el.style.marginBottom = '20px';
      el.style.pointerEvents = '';
    });
  } else {
    el.dataset.poolSelState = 'hidden';

    // 禁用下拉菜单自身 max-height 过渡，避免与外层容器折叠互相干扰
    closeMenu(true);

    // 必须使用实际渲染高度 offsetHeight（而非 scrollHeight）作为折叠起点
    const startH = el.offsetHeight;
    el.style.transition = 'none';
    el.style.overflow = 'hidden';
    el.style.height = `${startH}px`;
    el.style.pointerEvents = 'none';
    void el.offsetHeight;

    el.style.transition =
      'height .25s ease-in, opacity .20s ease-out, margin-bottom .25s ease-in';

    const finishCollapse = () => {
      if (seq !== animSeq || el.dataset.poolSelState !== 'hidden') return;
      if (activeWrapperEnd) {
        el.removeEventListener('transitionend', activeWrapperEnd);
        activeWrapperEnd = null;
      }
      if (activeCollapseFallback !== null) {
        window.clearTimeout(activeCollapseFallback);
        activeCollapseFallback = null;
      }
      // 待折叠完成后再降回 z-index，避免下方浮层在折叠途中穿透
      wrapperElevated.value = false;
    };

    const onEnd = (e: TransitionEvent) => {
      if (e.propertyName !== 'height') return;
      finishCollapse();
    };
    activeWrapperEnd = onEnd;
    el.addEventListener('transitionend', onEnd);
    activeCollapseFallback = window.setTimeout(finishCollapse, 300);

    activeRaf = requestAnimationFrame(() => {
      activeRaf = null;
      if (seq !== animSeq || el.dataset.poolSelState !== 'hidden') return;
      el.style.height = '0px';
      el.style.opacity = '0';
      el.style.marginBottom = '0px';
    });
  }
}

// flush: 'post' 确保测量 scrollHeight 前卡池 DOM 已完成更新
watch(
  () => efStore.shouldShowPoolSelector,
  (visible) => {
    setWrapperVisibility(visible);
  },
  { flush: 'post' },
);

// 切换角色/武器维度时立即收起下拉菜单并复位层级
watch(
  () => efStore.activeDataType,
  () => {
    closeMenu(true);
    wrapperElevated.value = false;
  },
);

function onDocumentClick(e: MouseEvent): void {
  const dd = dropdownRef.value;
  if (dd && !dd.contains(e.target as Node)) {
    closeMenu(false);
  }
}

onMounted(() => {
  document.addEventListener('click', onDocumentClick);
  const el = wrapperRef.value;
  if (!el) return;
  if (efStore.shouldShowPoolSelector) {
    el.dataset.poolSelState = 'shown';
    el.style.opacity = '1';
    el.style.marginBottom = '20px';
  } else {
    el.dataset.poolSelState = 'hidden';
    el.style.height = '0px';
    el.style.opacity = '0';
    el.style.marginBottom = '0px';
    el.style.overflow = 'hidden';
    el.style.pointerEvents = 'none';
  }
});

onBeforeUnmount(() => {
  document.removeEventListener('click', onDocumentClick);
  cleanupWrapperAnim();
  cleanupMenuCloseListeners();
});

defineExpose({
  closeMenu: () => closeMenu(false),
});
</script>

<template>
  <div
    ref="wrapperRef"
    class="pool-selector-wrapper"
    :class="{ 'pool-selector-wrapper--open': wrapperElevated }"
  >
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

        <div ref="menuRef" class="pool-menu" :class="{ show: menuOpen }">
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

    <div
      v-else
      style="color: #666; padding: 10px; font-weight: bold; font-size: 18px"
    >
      {{ t('noData.pool') }}
    </div>
  </div>
</template>
