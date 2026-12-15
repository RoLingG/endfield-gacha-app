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
  LAST_ARCHIVE_STORAGE_KEY,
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

/** 上次打开的本地存档指针（仅存 UID 与区服标识，绝不记录任何登录凭据） */
export interface LastArchiveRef {
  uid: string;
  serverType: string;
}

/** 读取上次成功打开的本地存档指针，存储异常或格式不合法时返回 `null` */
export function readLastArchive(): LastArchiveRef | null {
  try {
    const raw = localStorage.getItem(LAST_ARCHIVE_STORAGE_KEY);
    if (!raw) return null;
    const parsed = JSON.parse(raw) as Partial<LastArchiveRef> | null;
    const uid = typeof parsed?.uid === 'string' ? parsed.uid.trim() : '';
    const serverType = typeof parsed?.serverType === 'string' ? parsed.serverType.trim() : '';
    if (!uid || !serverType) return null;
    return { uid, serverType };
  } catch {
    return null;
  }
}

/** 记录最近成功加载的本地存档指针，供下次启动或重载后一键继续 */
export function saveLastArchive(uid: string, serverType: string): void {
  const cleanUid = uid.trim();
  const cleanServer = serverType.trim();
  if (!cleanUid || !cleanServer) return;
  try {
    localStorage.setItem(
      LAST_ARCHIVE_STORAGE_KEY,
      JSON.stringify({ uid: cleanUid, serverType: cleanServer }),
    );
  } catch {
    // WebView 隐私/受限存储环境下静默跳过，不影响正常使用
  }
}

/** 清除已失效的上次存档记录（如对应本地目录已被删除） */
export function clearLastArchive(): void {
  try {
    localStorage.removeItem(LAST_ARCHIVE_STORAGE_KEY);
  } catch {
    // 静默忽略
  }
}

/** 终末地核心业务 Store：管理抽卡数据、卡池配置、页签切换动画协同与历史筛选状态 */
export const useEndFieldStore = defineStore('endfield', () => {
  // ---- 会话级认证状态（仅驻留内存，严禁写入磁盘或 localStorage）----
  const cachedHgToken = ref('');
  const currentUid = ref('');
  const currentServerType = ref('');

  // ---- 原始抽卡数据 ----
  const charData = ref<PoolDataMap>({});
  const weaponData = ref<PoolDataMap>({});
  const tempExportData = ref<TempExportData | null>(null);

  // ---- 卡池 UP 映射与时间顺序配置 ----
  const poolConfigLoaded = ref(false);
  const poolConfig = ref<Record<string, string>>({});
  const charPoolOrder = ref<string[]>([]);
  const weaponPoolOrder = ref<string[]>([]);

  // ---- 页签导航与卡池选择 ----
  const currentTab = ref<EndFieldTab>('char');
  const pendingTab = ref<EndFieldTab | null>(null);
  const tabDirection = ref<'forward' | 'backward'>('forward');
  const tabTransitionMode = ref<'slide' | 'fade'>('slide');
  const lastDataType = ref<EndFieldDataType>('char');
  const isAllPoolsMode = ref(false);
  const comingFromStats = ref(false);
  const selectedPoolByType = ref<Record<EndFieldDataType, string | null>>({
    char: null,
    weapon: null,
  });

  // ---- 历史记录分页与筛选 ----
  const currentHistoryPage = ref(1);
  const historyPageSize = HISTORY_PAGE_SIZE;
  const filterSearchText = ref('');
  const filterRarity = ref(0);
  const filterIsFree = ref(-1);
  // 跨面板联动触发计数：点击 6★ 标签时递增，通知历史列表平滑滚入视口
  const historyScrollToken = ref(0);

  // ---- 派生视图状态 ----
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

  // 按最新到最旧倒序排列，供卡池下拉选择器展示
  const orderedPoolKeysDesc = computed<string[]>(() =>
    getOrderedPoolKeys(activeDataMap.value, activePoolOrder.value).reverse(),
  );

  const currentPoolKey = computed<string | null>(() => {
    const type = activeDataType.value;
    const keys = orderedPoolKeysDesc.value;
    if (keys.length === 0) return null;
    const saved = selectedPoolByType.value[type];
    if (saved && keys.includes(saved)) return saved;
    return keys[0];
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
    if (currentTab.value === 'all' || pendingTab.value === 'all') return false;
    return !(currentTab.value === 'stats' && isAllPoolsMode.value);
  });

  const hasActiveData = computed<boolean>(() => {
    if (currentTab.value === 'all' || (currentTab.value === 'stats' && isAllPoolsMode.value)) {
      return allPoolsMergedItems.value.length > 0;
    }
    return Object.keys(activeDataMap.value).length > 0 && currentPoolItems.value.length > 0;
  });

  // ---- 核心 Actions ----

  /** 切换指定维度下当前选中的卡池，并重置历史表格页码 */
  function setCurrentPool(poolKey: string, type: EndFieldDataType = activeDataType.value): void {
    if (selectedPoolByType.value[type] !== poolKey) {
      selectedPoolByType.value[type] = poolKey;
      currentHistoryPage.value = 1;
    }
  }

  /** 重置历史表格搜索与筛选条件 */
  function resetFilters(): void {
    filterSearchText.value = '';
    filterRarity.value = 0;
    filterIsFree.value = -1;
    currentHistoryPage.value = 1;
  }

  /** 点击 6★ 标签联动筛选历史列表；再次点击同一项则自动取消筛选 */
  function toggleHistoryItemFilter(name: string, rarity = 6): void {
    const clean = name.trim();
    if (!clean) return;
    if (
      filterSearchText.value === clean &&
      filterRarity.value === rarity &&
      filterIsFree.value === -1
    ) {
      resetFilters();
      return;
    }
    filterSearchText.value = clean;
    filterRarity.value = rarity;
    filterIsFree.value = -1;
    currentHistoryPage.value = 1;
    historyScrollToken.value++;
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
    // 切入 stats 时保留进入前的 isAllPoolsMode，以区分单池统计与全池统计
  }

  /**
   * 发起页签切换并计算滑动方向与过渡模式。
   * 顶部高度不变的同级切换沿用水平滑动，涉及顶部收放时改用纯淡入淡出避免斜向位移感；
   * `immediate` 为 true 时跳过过渡直接生效。
   */
  function switchTab(nextTab: EndFieldTab, immediate = false): void {
    const activeTarget = pendingTab.value ?? currentTab.value;
    if (activeTarget === nextTab) return;

    const prevIdx = TAB_ORDER.indexOf(activeTarget);
    const nextIdx = TAB_ORDER.indexOf(nextTab);
    tabDirection.value = nextIdx >= prevIdx ? 'forward' : 'backward';

    const prevIsSingle = activeTarget === 'char' || activeTarget === 'weapon';
    const nextIsSingle = nextTab === 'char' || nextTab === 'weapon';
    tabTransitionMode.value = prevIsSingle === nextIsSingle ? 'slide' : 'fade';

    if (immediate) {
      pendingTab.value = null;
      applyTabCommit(nextTab);
      return;
    }

    pendingTab.value = nextTab;
  }

  /** 提交待生效的页签切换（由视图层离场动画结束后触发） */
  function commitPendingTab(): void {
    const nextTab = pendingTab.value;
    pendingTab.value = null;
    if (!nextTab || nextTab === currentTab.value) return;
    applyTabCommit(nextTab);
  }

  /** 加载卡池 UP 映射与排序配置；为空或异常时自动回退至内置兜底配置 */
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

  /** 请求后端刷新卡池配置，并同步重载内存配置与元数据索引（拾取新官方兜底图） */
  async function updatePoolConfig(): Promise<void> {
    const appStore = useAppStore();
    try {
      const msg = await wailsApi.updatePoolConfig();
      await loadPoolConfig(true);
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

  /**
   * 从本地存档初始化主视图数据。
   * 依次读取本地角色/武器记录、尝试静默更新卡池配置、并行加载配置与执行会话首次元数据自动同步，
   * 完成后重置导航与筛选状态并退场进入主界面。
   */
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
    tabTransitionMode.value = 'slide';
    lastDataType.value = 'char';
    isAllPoolsMode.value = false;
    resetFilters();
    saveLastArchive(uid, serverName);

    appStore.updateLoadingText(t('login.status.dataReceived'));
    appStore.isFetching = false;
    await appStore.finishLoadingToApp();
  }

  /** 在主视图内原地切换本地存档，仅重载数据与视图状态，不触发全屏加载幕布 */
  async function switchLocalArchive(serverName: string, uid: string): Promise<void> {
    const dataStruct = await wailsApi.loadLocalGachaHistory(uid, serverName);
    await loadPoolConfig();

    const charGrouped = dataStruct?.char || {};
    const weaponGrouped = dataStruct?.weapon || {};
    const defaultType: EndFieldDataType =
      Object.keys(charGrouped).length === 0 && Object.keys(weaponGrouped).length > 0
        ? 'weapon'
        : 'char';

    currentUid.value = uid;
    currentServerType.value = serverName;
    charData.value = charGrouped;
    weaponData.value = weaponGrouped;
    tempExportData.value = null;
    selectedPoolByType.value = { char: null, weapon: null };
    currentTab.value = defaultType;
    pendingTab.value = null;
    tabDirection.value = 'forward';
    tabTransitionMode.value = 'slide';
    lastDataType.value = defaultType;
    isAllPoolsMode.value = false;
    comingFromStats.value = false;
    resetFilters();
    saveLastArchive(uid, serverName);
  }

  /** 解析外部导入的临时 JSON（兼容纯数组或 `{ list }` 结构）并以单维度预览模式进入主界面 */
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
    tabTransitionMode.value = 'slide';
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

  /** 清空所有会话凭据、抽卡记录与界面状态，回到初始认证页 */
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
    tabTransitionMode.value = 'slide';
    lastDataType.value = 'char';
    isAllPoolsMode.value = false;
    comingFromStats.value = false;
    selectedPoolByType.value = { char: null, weapon: null };
    resetFilters();
    appStore.appLoaded = false;
    appStore.isFetching = false;
    appStore.hideLoadingImmediate();
  }

  /** 按卡池分组 key（自动剥离复刻期数后缀）查询当期 6★ UP 名称 */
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
    tabTransitionMode,
    lastDataType,
    isAllPoolsMode,
    comingFromStats,
    selectedPoolByType,
    currentHistoryPage,
    historyPageSize,
    filterSearchText,
    filterRarity,
    filterIsFree,
    historyScrollToken,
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
    toggleHistoryItemFilter,
    switchTab,
    commitPendingTab,
    loadPoolConfig,
    updatePoolConfig,
    initFromLocalArchive,
    switchLocalArchive,
    loadTempImport,
    resetAll,
    getUpNameForPool,
  };
});
