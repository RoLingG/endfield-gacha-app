/** 单个干员或武器的元数据与本地图标索引 */
export interface AssetMeta {
  id: string;
  name: string;
  rarity: number;
  iconPath?: string;
  iconHash?: string;
  profession?: string;
  property?: string;
}

/** 单个卡池的横幅图片、列表小图标与 UP 资源索引 */
export interface PoolAssetMeta {
  poolId: string;
  poolName: string;
  poolType: string;
  gachaType: string;
  up6Id?: string;
  up6Name?: string;
  iconPath?: string;
  iconHash?: string;
  bannerPath?: string;
  bannerHash?: string;
  fallbackImageUrl?: string;
}

/** 非抽卡赠礼条目图标相对路径与哈希表 */
export interface GiftIndex {
  schemaVersion: number;
  intelBookIcon?: string;
  operatorTokenIcon?: string;
  weaponBoxIcon?: string;
  iconHashes?: Record<string, string>;
}

/** 终末地元数据总索引（按 ID 与名称双索引映射） */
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

/** 元数据同步源定义 */
export interface MetadataSourceDef {
  id: string;
  name: string;
  baseUrl: string;
}

/** 本地元数据缓存状态摘要 */
export interface MetadataStatus {
  packageVersion: string;
  generatedAt: string;
  source: string;
  localDir: string;
  fileCount: number;
  hasLocalCache: boolean;
  sources: MetadataSourceDef[];
}

/** 元数据同步完成后的统计结果 */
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

/** 元数据同步过程中的实时进度事件载荷 */
export interface MetadataSyncProgress {
  done: number;
  total: number;
  path?: string;
}
