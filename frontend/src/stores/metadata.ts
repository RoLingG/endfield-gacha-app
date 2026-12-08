import { defineStore } from 'pinia';
import { ref } from 'vue';
import type {
  AssetMeta,
  EndFieldMetadataIndex,
  MetadataStatus,
  MetadataSyncProgress,
  PoolAssetMeta,
} from '@/types/metadata';
import type { GachaRecord } from '@/types/endfield';
import { wailsApi } from '@/services/wails';
import { parsePoolKey } from '@/utils/endfieldStats';
import { useAppStore } from './app';
import { t } from '@/i18n';
import { SNACKBAR_AUTO_CLOSE } from '@/utils/constants';

/** 拼接本地 `/metadata/` 资源 URL；优先附带内容哈希前 10 位作为稳定缓存版本参数 */
function buildAssetUrl(relPath?: string, hash?: string, cacheBust?: number): string {
  if (!relPath) return '';
  const cleanPath = relPath.replace(/^\/+/, '');
  const version = hash ? hash.slice(0, 10) : String(cacheBust || '');
  return version ? `/metadata/${cleanPath}?v=${version}` : `/metadata/${cleanPath}`;
}

/** 元数据与美术资产 Store：管理索引加载、自动/手动增量同步及角色/武器/卡池/赠礼图标 URL 解析 */
export const useMetadataStore = defineStore('metadata', () => {
  const index = ref<EndFieldMetadataIndex | null>(null);
  const status = ref<MetadataStatus | null>(null);
  const isSyncing = ref(false);
  const hasAutoSyncedThisSession = ref(false);
  const syncProgress = ref<MetadataSyncProgress>({ done: 0, total: 0 });
  const cacheBust = ref<number>(Date.now());

  /** 并行拉取当前元数据总索引与本地缓存状态 */
  async function loadIndex(): Promise<void> {
    try {
      const [idx, st] = await Promise.all([
        wailsApi.getEndFieldMetadataIndex(),
        wailsApi.getMetadataStatus(),
      ]);
      index.value = idx;
      status.value = st;
    } catch (err) {
      console.warn('Failed to load metadata index:', err);
    }
  }

  /**
   * 在全屏加载遮罩期间执行会话级首次自动同步（幂等且并发互斥）。
   * 同步异常为非致命错误：自动回退至本地缓存或内置兜底索引，仅在无本地缓存时弹出离线提示。
   */
  async function autoSyncDuringLoading(
    onStatus?: (main?: string, sub?: string) => void,
  ): Promise<void> {
    if (hasAutoSyncedThisSession.value || isSyncing.value) {
      if (!index.value) {
        await loadIndex();
      }
      return;
    }

    const appStore = useAppStore();
    isSyncing.value = true;
    syncProgress.value = { done: 0, total: 0 };
    onStatus?.(t('login.status.syncingAssets'), t('login.status.checkingAssets'));

    const off = wailsApi.onEvent('metadata-sync-progress', (payload: unknown) => {
      if (payload && typeof payload === 'object') {
        const p = payload as MetadataSyncProgress & {
          completed?: number;
          current?: string;
          stage?: string;
          message?: string;
        };
        const done = p.done ?? p.completed ?? 0;
        const total = p.total ?? 0;
        syncProgress.value = {
          done,
          total,
          path: p.path ?? p.current,
        };
        if (p.stage === 'downloading' && total > 0) {
          const sub = p.message || `SYNCING ASSETS (${done}/${total})`;
          onStatus?.(t('login.status.syncingAssets'), sub);
        } else if (p.stage === 'manifest' && p.message) {
          onStatus?.(t('login.status.syncingAssets'), p.message);
        }
      }
    });

    try {
      const res = await wailsApi.syncMetadataAuto();
      hasAutoSyncedThisSession.value = true;
      if (res && (res.downloaded > 0 || res.updated)) {
        cacheBust.value = Date.now();
      }
      await loadIndex();
    } catch (err) {
      console.warn('Auto metadata sync failed (non-fatal):', err);
      await loadIndex();
      if (!status.value?.hasLocalCache) {
        appStore.showSnackbar({
          message: t('snackbar.metaAutoSyncOffline'),
          type: 'warning',
          autoCloseDelay: SNACKBAR_AUTO_CLOSE,
        });
      }
    } finally {
      off();
      isSyncing.value = false;
    }
  }

  /** 手动触发元数据全量校验与增量同步，完成后刷新缓存戳并弹出结果提示 */
  async function syncEndFieldMetadata(customBaseURL = ''): Promise<void> {
    if (isSyncing.value) return;
    const appStore = useAppStore();
    isSyncing.value = true;
    syncProgress.value = { done: 0, total: 0 };

    const off = wailsApi.onEvent('metadata-sync-progress', (payload: unknown) => {
      if (payload && typeof payload === 'object') {
        const p = payload as MetadataSyncProgress & { completed?: number; current?: string };
        syncProgress.value = {
          done: p.done ?? p.completed ?? 0,
          total: p.total ?? 0,
          path: p.path ?? p.current,
        };
      }
    });

    try {
      const res = await wailsApi.syncMetadata(customBaseURL);
      hasAutoSyncedThisSession.value = true;
      cacheBust.value = Date.now();
      await loadIndex();

      if (res.downloaded > 0 || res.updated) {
        appStore.showSnackbar({
          message: t('snackbar.metaSynced', {
            downloaded: res.downloaded,
            version: res.packageVersion || '-',
          }),
          type: 'success',
        });
      } else {
        appStore.showSnackbar({
          message: t('snackbar.metaUpToDate', {
            version: res.packageVersion || '-',
          }),
          type: 'success',
        });
      }
    } catch (err) {
      console.error('Metadata sync failed:', err);
      appStore.showSnackbar({
        message: t('snackbar.metaSyncFailed') + String(err),
        type: 'error',
        autoCloseDelay: SNACKBAR_AUTO_CLOSE,
      });
    } finally {
      off();
      isSyncing.value = false;
    }
  }

  /** 按 ID 优先、名称映射回退查找干员元数据 */
  function resolveCharacterMeta(id?: string, name?: string): AssetMeta | null {
    const idx = index.value;
    if (!idx) return null;
    if (id && idx.characters?.[id]) return idx.characters[id];
    if (name) {
      const mappedId = idx.charNameToId?.[name];
      if (mappedId && idx.characters?.[mappedId]) return idx.characters[mappedId];
    }
    return null;
  }

  /** 按 ID 优先、名称映射回退查找武器元数据 */
  function resolveWeaponMeta(id?: string, name?: string): AssetMeta | null {
    const idx = index.value;
    if (!idx) return null;
    if (id && idx.weapons?.[id]) return idx.weapons[id];
    if (name) {
      const mappedId = idx.weaponNameToId?.[name];
      if (mappedId && idx.weapons?.[mappedId]) return idx.weapons[mappedId];
    }
    return null;
  }

  /** 获取干员或武器的本地图标 URL */
  function getItemIconUrl(
    kind: 'char' | 'weapon',
    id?: string,
    name?: string,
  ): string {
    const meta =
      kind === 'weapon'
        ? resolveWeaponMeta(id, name)
        : resolveCharacterMeta(id, name);
    if (!meta?.iconPath) return '';
    return buildAssetUrl(meta.iconPath, meta.iconHash, cacheBust.value);
  }

  function buildGiftAssetUrl(relPath?: string): string {
    if (!relPath) return '';
    const hash = index.value?.gifts?.iconHashes?.[relPath];
    return buildAssetUrl(relPath, hash, cacheBust.value);
  }

  /**
   * 解析非抽卡赠礼条目的图标 URL。
   * 依次按 4 类标准赠礼（寻访情报书 / 干员信物 / 补充武库箱 / 赠送武器）解析，
   * 对缺少 `kind` 的旧版历史赠礼按维度回退至武库箱或情报书图标。
   */
  function getGiftIconUrl(
    dataType: 'char' | 'weapon',
    record: GachaRecord,
  ): string {
    const idx = index.value;
    if (!idx) return '';
    const gifts = idx.gifts;
    const kind = record.kind || '';
    const poolMeta = resolvePoolMeta(dataType, record.poolId, record.poolName);
    const poolId = record.poolId || poolMeta?.poolId || '';

    // 1. gift_intel_book：寻访情报书（内嵌官方 PNG）
    if (kind === 'gift_intel_book') {
      return buildGiftAssetUrl(gifts?.intelBookIcon);
    }

    // 2. gift_operator_token：概率提升干员信物（优先官方信物 PNG，缺省复用干员头像）
    if (kind === 'gift_operator_token') {
      if (gifts?.operatorTokenIcon) {
        return buildGiftAssetUrl(gifts.operatorTokenIcon);
      }
      const charId =
        record.charId ||
        resolvePoolMeta('char', poolId, record.poolName)?.up6Id ||
        '';
      if (charId || record.charName) {
        return getItemIconUrl('char', charId, record.charName);
      }
      return '';
    }

    // 3. gift_weapon_box：补充武库箱（内嵌官方 PNG）
    if (kind === 'gift_weapon_box') {
      return buildGiftAssetUrl(gifts?.weaponBoxIcon);
    }

    // 4. gift_weapon：赠送武器（复用 ArkMetaData 武器图标）
    if (kind === 'gift_weapon') {
      const wpnId =
        record.weaponId ||
        resolvePoolMeta('weapon', poolId, record.poolName)?.up6Id ||
        '';
      const wpnName = record.weaponName || record.nameText || '';
      return getItemIconUrl('weapon', wpnId, wpnName);
    }

    // 5. 旧版/未知赠礼记录兜底
    if (dataType === 'weapon') {
      return buildGiftAssetUrl(gifts?.weaponBoxIcon);
    }
    return buildGiftAssetUrl(gifts?.intelBookIcon);
  }

  /** 按 `poolId` 优先、基础池名映射及线性扫描回退查找卡池元数据 */
  function resolvePoolMeta(
    kind: 'char' | 'weapon',
    poolId?: string,
    poolKey?: string,
  ): PoolAssetMeta | null {
    const idx = index.value;
    if (!idx) return null;
    const pools = kind === 'weapon' ? idx.weaponPools : idx.charPools;
    if (poolId && pools?.[poolId]) {
      return pools[poolId];
    }
    if (poolKey) {
      const baseName = parsePoolKey(poolKey).name;
      const mappedId = idx.poolNameToId?.[baseName];
      if (mappedId && pools?.[mappedId]) {
        return pools[mappedId];
      }
      if (pools) {
        for (const p of Object.values(pools)) {
          if (p.poolName === baseName) return p;
        }
      }
    }
    return null;
  }

  /** 解析卡池横幅图主地址（本地缓存）与远程兜底地址 */
  function getPoolBannerUrls(
    kind: 'char' | 'weapon',
    poolId?: string,
    poolKey?: string,
  ): { primary: string; fallback: string; meta: PoolAssetMeta | null } {
    const meta = resolvePoolMeta(kind, poolId, poolKey);
    if (!meta) return { primary: '', fallback: '', meta: null };
    const primary = meta.bannerPath
      ? buildAssetUrl(meta.bannerPath, meta.bannerHash, cacheBust.value)
      : '';
    const fallback = meta.fallbackImageUrl || '';
    return { primary, fallback, meta };
  }

  /** 解析卡池当期 6★ UP 干员/武器头像 URL */
  function getPoolUpIconUrl(
    kind: 'char' | 'weapon',
    poolId?: string,
    poolKey?: string,
    upNameOverride?: string,
  ): string {
    const meta = resolvePoolMeta(kind, poolId, poolKey);
    const id = meta?.up6Id;
    const name = upNameOverride || meta?.up6Name;
    return getItemIconUrl(kind, id, name);
  }

  /** 解析卡池选择器列表的小图标：优先 6★ UP 头像，无单 UP 时回退卡池专属凭证图标 */
  function getPoolListIcon(
    kind: 'char' | 'weapon',
    poolId?: string,
    poolKey?: string,
    upNameOverride?: string,
  ): { url: string; isItemIcon: boolean } {
    const upUrl = getPoolUpIconUrl(kind, poolId, poolKey, upNameOverride);
    if (upUrl) return { url: upUrl, isItemIcon: false };
    const meta = resolvePoolMeta(kind, poolId, poolKey);
    if (meta?.iconPath) {
      return {
        url: buildAssetUrl(meta.iconPath, meta.iconHash, cacheBust.value),
        isItemIcon: true,
      };
    }
    return { url: '', isItemIcon: false };
  }

  return {
    index,
    status,
    isSyncing,
    hasAutoSyncedThisSession,
    syncProgress,
    cacheBust,
    loadIndex,
    autoSyncDuringLoading,
    syncEndFieldMetadata,
    resolveCharacterMeta,
    resolveWeaponMeta,
    getItemIconUrl,
    getGiftIconUrl,
    resolvePoolMeta,
    getPoolBannerUrls,
    getPoolUpIconUrl,
    getPoolListIcon,
  };
});
