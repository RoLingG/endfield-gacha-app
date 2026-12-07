import { defineStore } from 'pinia';
import { ref, computed } from 'vue';
import type {
  EndFieldDataType,
  EndFieldTab,
  GachaRecord,
  PoolDataMap,
  TempExportData,
} from '@/types/endfield';
import {
  FALLBACK_CHAR_POOL_CONFIG,
  FALLBACK_WEAPON_POOL_CONFIG,
  FALLBACK_POOL_ORDER,
  SNACKBAR_AUTO_CLOSE,
  HISTORY_PAGE_SIZE,
} from '@/utils/constants';
import {
  getOrderedPoolKeys,
  groupDataByPool,
  mergeAllPoolsData,
  parsePoolKey,
} from '@/utils/endfieldStats';
import { wailsApi } from '@/services/wails';
import { useAppStore } from './app';
import { useMetadataStore } from './metadata';
import { t } from '@/i18n';

const TAB_ORDER: readonly EndFieldTab[] = ['char', 'weapon', 'all', 'stats'];

export const useEndFieldStore = defineStore('endfield', () => {
  // ---- Session-only auth state (NEVER persisted to disk or localStorage!) ----
  const cachedHgToken = ref('');
  const currentUid = ref('');
  const currentServerType = ref('');

  // ---- Raw gacha data ----
  const charData = ref<PoolDataMap>({});
  const weaponData = ref<PoolDataMap>({});
  const tempExportData = ref<TempExportData | null>(null);

  // ---- Pool config ----
  const poolConfigLoaded = ref(false);
  const poolConfig = ref<Record<string, string>>({});
  const charPoolOrder = ref<string[]>([]);
  const weaponPoolOrder = ref<string[]>([]);

  // ---- Navigation & selection ----
  const currentTab = ref<EndFieldTab>('char');
  const pendingTab = ref<EndFieldTab | null>(null);
  const tabDirection = ref<'forward' | 'backward'>('forward');
  const lastDataType = ref<EndFieldDataType>('char');
  const isAllPoolsMode = ref(false);
  const comingFromStats = ref(false);
  const selectedPoolByType = ref<Record<EndFieldDataType, string | null>>({
    char: null,
    weapon: null,
  });

  // ---- History pagination & filters ----
  const currentHistoryPage = ref(1);
  const historyPageSize = HISTORY_PAGE_SIZE;
  const filterSearchText = ref('');
  const filterRarity = ref(0);
  const filterIsFree = ref(-1);

  // ---- Computed views ----
  const visualTab = computed<EndFieldTab>(() => pendingTab.value ?? currentTab.value);

  const activeDataType = computed<EndFieldDataType>(() => {
    if (currentTab.value === 'char' || currentTab.value === 'weapon') {
      return currentTab.value;
    }
    return lastDataType.value;
  });

  const activeDataMap = computed<PoolDataMap>(() =>
    activeDataType.value === 'weapon' ? weaponData.value : charData.value,
  );

  const activePoolOrder = computed<string[]>(() =>
    activeDataType.value === 'weapon' ? weaponPoolOrder.value : charPoolOrder.value,
  );

  // Ordered from newest to oldest for display in PoolSelector
  const orderedPoolKeysDesc = computed<string[]>(() =>
    getOrderedPoolKeys(activeDataMap.value, activePoolOrder.value).reverse(),
  );

  const currentPoolKey = computed<string | null>(() => {
    const type = activeDataType.value;
    const keys = orderedPoolKeysDesc.value;
    if (keys.length === 0) return null;
    const saved = selectedPoolByType.value[type];
    if (saved && keys.includes(saved)) return saved;
    return keys[0]; // newest pool
  });

  const currentPoolItems = computed<GachaRecord[]>(() => {
    const key = currentPoolKey.value;
    if (!key) return [];
    return activeDataMap.value[key] || [];
  });

  const allPoolsMergedItems = computed<GachaRecord[]>(() =>
    mergeAllPoolsData(activeDataMap.value, activePoolOrder.value),
  );

  const activeItems = computed<GachaRecord[]>(() => {
    if (currentTab.value === 'all' || (currentTab.value === 'stats' && isAllPoolsMode.value)) {
      return allPoolsMergedItems.value;
    }
    return currentPoolItems.value;
  });

  const shouldShowPoolSelector = computed<boolean>(() => {
    if (currentTab.value === 'all') return false;
    if (currentTab.value === 'stats' && isAllPoolsMode.value) return false;
    return true;
  });

  const hasActiveData = computed<boolean>(() => {
    if (currentTab.value === 'all' || (currentTab.value === 'stats' && isAllPoolsMode.value)) {
      return allPoolsMergedItems.value.length > 0;
    }
    return Object.keys(activeDataMap.value).length > 0 && currentPoolItems.value.length > 0;
  });

  // ---- Actions ----
  function setCurrentPool(poolKey: string, type: EndFieldDataType = activeDataType.value): void {
    if (selectedPoolByType.value[type] !== poolKey) {
      selectedPoolByType.value[type] = poolKey;
      currentHistoryPage.value = 1;
    }
  }

  function resetFilters(): void {
    filterSearchText.value = '';
    filterRarity.value = 0;
    filterIsFree.value = -1;
    currentHistoryPage.value = 1;
  }

  function applyTabCommit(nextTab: EndFieldTab): void {
    comingFromStats.value = currentTab.value === 'stats' && nextTab !== 'stats';
    currentTab.value = nextTab;
    currentHistoryPage.value = 1;
    if (nextTab === 'char' || nextTab === 'weapon') {
      lastDataType.value = nextTab;
      isAllPoolsMode.value = false;
    } else if (nextTab === 'all') {
      isAllPoolsMode.value = true;
    }
    // Note: when nextTab === 'stats', preserve previous isAllPoolsMode!
  }

  function switchTab(nextTab: EndFieldTab, immediate = false): void {
    const activeTarget = pendingTab.value ?? currentTab.value;
    if (activeTarget === nextTab) return;

    const prevIdx = TAB_ORDER.indexOf(activeTarget);
    const nextIdx = TAB_ORDER.indexOf(nextTab);
    tabDirection.value = nextIdx >= prevIdx ? 'forward' : 'backward';

    if (immediate) {
      pendingTab.value = null;
      applyTabCommit(nextTab);
      return;
    }

    pendingTab.value = nextTab;
  }

  function commitPendingTab(): void {
    const nextTab = pendingTab.value;
    pendingTab.value = null;
    if (!nextTab || nextTab === currentTab.value) return;
    applyTabCommit(nextTab);
  }

  async function loadPoolConfig(force = false): Promise<Record<string, string>> {
    if (poolConfigLoaded.value && !force) return poolConfig.value;
    const appStore = useAppStore();
    try {
      const config = await wailsApi.getPoolConfig();
      if (config && (config.charPools?.length > 0 || config.weaponPools?.length > 0)) {
        const nextMap: Record<string, string> = {};
        const cOrder: string[] = [];
        const wOrder: string[] = [];
        for (const p of config.charPools || []) {
          nextMap[p.poolName] = p.up6Name;
          cOrder.push(p.poolName);
        }
        for (const p of config.weaponPools || []) {
          nextMap[p.poolName] = p.up6Name;
          wOrder.push(p.poolName);
        }
        poolConfig.value = nextMap;
        charPoolOrder.value = cOrder;
        weaponPoolOrder.value = wOrder;
        poolConfigLoaded.value = true;
      } else {
        console.warn('Pool config is empty, using fallback');
        poolConfig.value = { ...FALLBACK_CHAR_POOL_CONFIG, ...FALLBACK_WEAPON_POOL_CONFIG };
        charPoolOrder.value = [...FALLBACK_POOL_ORDER];
        weaponPoolOrder.value = [];
        poolConfigLoaded.value = true;
        appStore.showSnackbar({
          message: t('snackbar.emptyPools'),
          type: 'warning',
          autoCloseDelay: SNACKBAR_AUTO_CLOSE,
        });
      }
    } catch (err) {
      console.warn('Failed to load pool config, using fallback:', err);
      poolConfig.value = { ...FALLBACK_CHAR_POOL_CONFIG, ...FALLBACK_WEAPON_POOL_CONFIG };
      charPoolOrder.value = [...FALLBACK_POOL_ORDER];
      weaponPoolOrder.value = [];
      poolConfigLoaded.value = true;
    }
    return poolConfig.value;
  }

  async function updatePoolConfig(): Promise<void> {
    const appStore = useAppStore();
    try {
      const msg = await wailsApi.updatePoolConfig();
      await loadPoolConfig(true);
      // Also refresh metadata index so any new official fallback images are picked up
      await useMetadataStore().loadIndex();
      appStore.showSnackbar({
        message: '[SUCCESS] ' + msg,
        type: 'success',
      });
    } catch (err) {
      console.error('Failed to update pool config:', err);
      appStore.showSnackbar({
        message: t('snackbar.updateFailed') + String(err),
        type: 'error',
        autoCloseDelay: SNACKBAR_AUTO_CLOSE,
      });
    }
  }

  async function initFromLocalArchive(serverName: string, uid: string): Promise<void> {
    const appStore = useAppStore();
    const metaStore = useMetadataStore();

    currentUid.value = uid;
    currentServerType.value = serverName;
    appStore.updateLoadingText(t('login.status.readingLocal'));

    const dataStruct = await wailsApi.loadLocalGachaHistory(uid, serverName);
    const charGrouped = dataStruct?.char || {};
    const weaponGrouped = dataStruct?.weapon || {};

    try {
      await updatePoolConfig();
    } catch (err) {
      console.warn('Auto-update pool config failed:', err);
    }

    await Promise.all([
      loadPoolConfig(),
      metaStore.autoSyncDuringLoading((main, sub) => {
        appStore.updateLoadingText(main, sub);
      }),
    ]);

    charData.value = charGrouped;
    weaponData.value = weaponGrouped;
    tempExportData.value = null;
    selectedPoolByType.value = { char: null, weapon: null };
    currentTab.value = 'char';
    pendingTab.value = null;
    tabDirection.value = 'forward';
    lastDataType.value = 'char';
    isAllPoolsMode.value = false;
    resetFilters();

    appStore.updateLoadingText(t('login.status.dataReceived'));
    appStore.isFetching = false;
    await appStore.finishLoadingToApp();
  }

  async function loadTempImport(dataType: EndFieldDataType, jsonData: string): Promise<void> {
    const appStore = useAppStore();
    const metaStore = useMetadataStore();

    let rawList: GachaRecord[] = JSON.parse(jsonData);
    if (!Array.isArray(rawList)) {
      const wrapped = rawList as unknown as { list?: GachaRecord[] };
      rawList = Array.isArray(wrapped?.list) ? wrapped.list : [];
    }
    const grouped = groupDataByPool(rawList);

    if (dataType === 'char') {
      charData.value = grouped;
      weaponData.value = {};
    } else {
      weaponData.value = grouped;
      charData.value = {};
    }
    tempExportData.value = { type: dataType, jsonData };
    selectedPoolByType.value = { char: null, weapon: null };
    currentTab.value = dataType;
    pendingTab.value = null;
    tabDirection.value = 'forward';
    lastDataType.value = dataType;
    isAllPoolsMode.value = false;
    resetFilters();

    await new Promise((r) => setTimeout(r, 500));
    await Promise.all([
      loadPoolConfig(),
      metaStore.autoSyncDuringLoading((main, sub) => {
        appStore.updateLoadingText(main, sub);
      }),
    ]);
    appStore.updateLoadingText(t('login.status.dataParsed'));
    await appStore.finishLoadingToApp();
  }

  function resetAll(): void {
    const appStore = useAppStore();
    cachedHgToken.value = '';
    currentUid.value = '';
    currentServerType.value = '';
    charData.value = {};
    weaponData.value = {};
    tempExportData.value = null;
    currentTab.value = 'char';
    pendingTab.value = null;
    tabDirection.value = 'forward';
    lastDataType.value = 'char';
    isAllPoolsMode.value = false;
    comingFromStats.value = false;
    selectedPoolByType.value = { char: null, weapon: null };
    resetFilters();
    appStore.appLoaded = false;
    appStore.isFetching = false;
    appStore.hideLoadingImmediate();
  }

  function getUpNameForPool(poolKey?: string): string | null {
    if (!poolKey) return null;
    const baseName = parsePoolKey(poolKey).name;
    return poolConfig.value[baseName] || null;
  }

  return {
    cachedHgToken,
    currentUid,
    currentServerType,
    charData,
    weaponData,
    tempExportData,
    poolConfigLoaded,
    poolConfig,
    charPoolOrder,
    weaponPoolOrder,
    currentTab,
    pendingTab,
    visualTab,
    tabDirection,
    lastDataType,
    isAllPoolsMode,
    comingFromStats,
    selectedPoolByType,
    currentHistoryPage,
    historyPageSize,
    filterSearchText,
    filterRarity,
    filterIsFree,
    activeDataType,
    activeDataMap,
    activePoolOrder,
    orderedPoolKeysDesc,
    currentPoolKey,
    currentPoolItems,
    allPoolsMergedItems,
    activeItems,
    shouldShowPoolSelector,
    hasActiveData,
    setCurrentPool,
    resetFilters,
    switchTab,
    commitPendingTab,
    loadPoolConfig,
    updatePoolConfig,
    initFromLocalArchive,
    loadTempImport,
    resetAll,
    getUpNameForPool,
  };
});
