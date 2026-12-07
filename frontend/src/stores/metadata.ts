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

function buildAssetUrl(relPath?: string, hash?: string, cacheBust?: number): string {
  if (!relPath) return '';
  const cleanPath = relPath.replace(/^\/+/, '');
  const version = hash ? hash.slice(0, 10) : String(cacheBust || '');
  return version ? `/metadata/${cleanPath}?v=${version}` : `/metadata/${cleanPath}`;
}

export const useMetadataStore = defineStore('metadata', () => {
  const index = ref<EndFieldMetadataIndex | null>(null);
  const status = ref<MetadataStatus | null>(null);
  const isSyncing = ref(false);
  const hasAutoSyncedThisSession = ref(false);
  const syncProgress = ref<MetadataSyncProgress>({ done: 0, total: 0 });
  const cacheBust = ref<number>(Date.now());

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

    // 1. gift_intel_book: 寻访情报书
    if (kind === 'gift_intel_book') {
      const rel = (poolId && gifts?.charPoolIntelBookIcons?.[poolId]) || gifts?.intelBookIcon;
      return buildGiftAssetUrl(rel);
    }

    // 2. gift_operator_token: 概率提升干员信物（含联合池自选信物箱）
    if (kind === 'gift_operator_token') {
      if (poolId && gifts?.charPoolTokenIcons?.[poolId]) {
        return buildGiftAssetUrl(gifts.charPoolTokenIcons[poolId]);
      }
      const charId =
        record.charId ||
        resolvePoolMeta('char', poolId, record.poolName)?.up6Id ||
        '';
      if (charId && gifts?.charTokenIcons?.[charId]) {
        return buildGiftAssetUrl(gifts.charTokenIcons[charId]);
      }
      if (poolId.startsWith('joint_') && gifts?.jointTokenBoxIcon) {
        return buildGiftAssetUrl(gifts.jointTokenBoxIcon);
      }
      // Day-0 fallback: operator avatar from ArkMetaData
      if (charId || record.charName) {
        return getItemIconUrl('char', charId, record.charName);
      }
      return '';
    }

    // 3. gift_weapon_box: 补充武库箱
    if (kind === 'gift_weapon_box') {
      const rel =
        (poolId && gifts?.weaponPoolBoxIcons?.[poolId]) ||
        gifts?.defaultWeaponBoxIcon;
      return buildGiftAssetUrl(rel);
    }

    // 4. gift_weapon: 赠送武器（直接复用 ArkMetaData 武器图标）
    if (kind === 'gift_weapon') {
      const wpnId =
        record.weaponId ||
        (poolId && gifts?.weaponPoolGiftWeapons?.[poolId]) ||
        resolvePoolMeta('weapon', poolId, record.poolName)?.up6Id ||
        '';
      const wpnName = record.weaponName || record.nameText || '';
      return getItemIconUrl('weapon', wpnId, wpnName);
    }

    // 5. Legacy/unknown gift row fallback
    if (dataType === 'weapon') {
      return buildGiftAssetUrl(
        (poolId && gifts?.weaponPoolBoxIcons?.[poolId]) || gifts?.defaultWeaponBoxIcon,
      );
    }
    return buildGiftAssetUrl(gifts?.intelBookIcon);
  }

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
      // Also try scanning pools directly by poolName
      if (pools) {
        for (const p of Object.values(pools)) {
          if (p.poolName === baseName) return p;
        }
      }
    }
    return null;
  }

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
  };
});
