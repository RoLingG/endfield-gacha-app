export interface AssetMeta {
  id: string;
  name: string;
  rarity: number;
  iconPath?: string;
  iconHash?: string;
  profession?: string;
  property?: string;
}

export interface PoolAssetMeta {
  poolId: string;
  poolName: string;
  poolType: string;
  gachaType: string;
  up6Id?: string;
  up6Name?: string;
  bannerPath?: string;
  bannerHash?: string;
  fallbackImageUrl?: string;
}

export interface GiftIndex {
  schemaVersion: number;
  generatedAt?: string;
  source?: string;
  intelBookIcon?: string;
  jointTokenBoxIcon?: string;
  defaultWeaponBoxIcon?: string;
  charPoolIntelBookIcons?: Record<string, string>;
  charPoolTokenIcons?: Record<string, string>;
  charTokenIcons?: Record<string, string>;
  weaponPoolBoxIcons?: Record<string, string>;
  weaponPoolGiftWeapons?: Record<string, string>;
  iconHashes?: Record<string, string>;
}

export interface EndFieldMetadataIndex {
  packageVersion: string;
  source: string;
  characters: Record<string, AssetMeta>;
  weapons: Record<string, AssetMeta>;
  charPools: Record<string, PoolAssetMeta>;
  weaponPools: Record<string, PoolAssetMeta>;
  charNameToId: Record<string, string>;
  weaponNameToId: Record<string, string>;
  poolNameToId: Record<string, string>;
  gifts?: GiftIndex;
}

export interface MetadataSourceDef {
  id: string;
  name: string;
  baseUrl: string;
}

export interface MetadataStatus {
  packageVersion: string;
  generatedAt: string;
  source: string;
  localDir: string;
  fileCount: number;
  hasLocalCache: boolean;
  sources: MetadataSourceDef[];
}

export interface MetadataSyncResult {
  sourceName: string;
  sourceBaseUrl: string;
  packageVersion: string;
  totalFiles: number;
  downloaded: number;
  skipped: number;
  removed: number;
  updated: boolean;
  dryRun: boolean;
}

export interface MetadataSyncProgress {
  done: number;
  total: number;
  path?: string;
}
