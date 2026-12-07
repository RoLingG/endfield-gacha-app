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

// Race-free animation guards matching docs/pool-selector-animation-fix.md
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

function getPoolIcon(poolKey: string): string {
  const poolId = getPoolIdForKey(poolKey);
  const upName = getUpName(poolKey);
  return metaStore.getPoolUpIconUrl(dataType.value, poolId, poolKey, upName);
}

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

function setWrapperVisibility(visible: boolean): void {
  const el = wrapperRef.value;
  if (!el) return;

  // Detach stale listeners & pending rAF before changing direction
  cleanupWrapperAnim();
  const seq = ++animSeq;

  if (visible) {
    const menu = menuRef.value;
    if (menu) menu.style.transition = '';

    // Content stays in DOM when collapsed (height: 0px; overflow: hidden),
    // so scrollHeight already yields the exact target height with zero layout flash.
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
    // Commit start frame BEFORE enabling transition (prevents frame-0 jump!)
    void el.offsetHeight;

    el.style.transition =
      'height .25s ease-out, opacity .20s ease-out, margin-bottom .25s ease-in';

    const onEnd = (e: TransitionEvent) => {
      if (e.propertyName !== 'height') return;
      // Guard against stale transitionend after rapid direction reversal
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

    // Disable pool-menu's max-height transition so it never fights wrapper collapse
    closeMenu(true);

    // Use offsetHeight (actual rendered height) as collapse start value — NOT scrollHeight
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
      // Drop z-index only after collapse finishes so lower popovers never bleed through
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

// flush: 'post' guarantees pool content is updated in DOM before measuring scrollHeight
watch(
  () => efStore.shouldShowPoolSelector,
  (visible) => {
    setWrapperVisibility(visible);
  },
  { flush: 'post' },
);

// Close dropdown cleanly when switching between char/weapon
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
                v-if="getPoolIcon(currentPoolKey)"
                :src="getPoolIcon(currentPoolKey)"
                :name="getUpName(currentPoolKey) || currentPoolKey"
                :rarity="6"
                :size="24"
              />
              <span class="pool-display__text">{{ formatPoolLabel(currentPoolKey) }}</span>
            </span>
          </Transition>
        </div>

        <div ref="menuRef" class="pool-menu" :class="{ show: menuOpen }">
          <div
            v-for="poolKey in poolKeys"
            :key="poolKey"
            class="pool-menu-item"
            :class="{ active: poolKey === currentPoolKey }"
            @click="selectPool(poolKey)"
          >
            <span class="pool-menu-item__left">
              <AssetIcon
                v-if="getPoolIcon(poolKey)"
                :src="getPoolIcon(poolKey)"
                :name="getUpName(poolKey) || poolKey"
                :rarity="6"
                :size="24"
              />
              <span class="pool-menu-item__name">{{ formatPoolLabel(poolKey) }}</span>
            </span>
            <span v-if="getUpName(poolKey)" class="pool-menu-item__up">
              {{ getUpName(poolKey) }}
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
