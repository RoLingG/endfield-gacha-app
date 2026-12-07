export type EndFieldTab = 'char' | 'weapon' | 'all' | 'stats';
export type EndFieldDataType = 'char' | 'weapon';

export interface GachaRecord {
  kind?: string;
  nameText?: string;
  charId?: string;
  charName?: string;
  weaponId?: string;
  weaponName?: string;
  weaponType?: string;
  poolId: string;
  poolName: string;
  poolVersion?: number;
  rarity: number;
  isFree?: boolean;
  isNew: boolean;
  gachaTs: string;
  seqId: string;
}

export type PoolDataMap = Record<string, GachaRecord[]>;

export interface PoolConfig {
  poolId: string;
  poolName: string;
  poolType: string;
  up6Name: string;
  up6CharId?: string;
  up6WeaponId?: string;
  up6Image?: string;
  up6Banner?: string;
  gachaType: string;
  lastUpdate: string;
}

export interface PoolConfigList {
  charPools: PoolConfig[];
  weaponPools: PoolConfig[];
  lastUpdate: string;
}

export interface PlayerBindingInfo {
  uid: string;
  nickName: string;
  level: number;
  channelName: string;
  isOfficial: boolean;
  serverType: string;
}

export interface LocalArchive {
  uid: string;
  timestamp: string;
  path: string;
  servers: string[];
}

export interface UpdateInfo {
  currentVersion: string;
  latestVersion: string;
  releaseUrl: string;
  hasUpdate: boolean;
}

export interface TempExportData {
  type: EndFieldDataType;
  jsonData: string;
}

export interface SixStarDetail {
  id: string;
  name: string;
  isNew: boolean;
  pityText: number | 'FREE';
  poolName?: string;
  poolId?: string;
  inheritedPity?: number;
}

export interface SparkInfo {
  sparkCount: number;
  targetLimit: number;
  subKey: string;
  subParams: Record<string, string | number>;
}

export interface PoolStats {
  total: number;
  notFreeTotal: number;
  sixStarCount: number;
  fiveStarCount: number;
  fourStarCount: number;
  rate: string;
}

export interface AvgPityResult {
  avgPity: number;
  sixStarCount: number;
}

export interface MaxDroughtResult {
  maxDrought: number;
  currentDrought: number;
}

export interface MonthlyStatEntry {
  month: string;
  totalPulls: number;
  sixStarCount: number;
  upCount: number;
  offCount: number;
  rate: string;
}

export interface PityDistribution {
  labels: string[];
  counts: number[];
  upCounts: number[];
  offCounts: number[];
}

export interface OffRateResult {
  sixStarCount: number;
  upCount: number;
  offCount: number;
  offRate: string;
}

export interface PoolProfileCycle {
  id: string;
  pity: number;
  name: string;
  isUp: boolean;
  isNew: boolean;
}

export interface PoolProfile {
  poolName: string;
  total: number;
  deepest: number;
  cycles: PoolProfileCycle[];
  tail: number;
}

export interface RarityStackEntry {
  poolName: string;
  total: number;
  six: number;
  five: number;
  four: number;
}

export interface UpHitRecord {
  poolName: string;
  poolId: string;
  upName: string;
  pulls: number;
  sixStarCount: number;
  upCount: number;
  offCount: number;
  deepest: number;
  rate: number;
  avgPity: number;
  offRate: number;
}

export interface CumulativePoint {
  pull: number;
  six: number;
}

export interface CumulativeCurveResult {
  main: CumulativePoint[];
  rerun: CumulativePoint[];
  maxPulls: number;
  mainTail: number;
  rerunTail: number;
}

export interface WeaponClaimPoint {
  claim: number;
  six: number;
  poolName: string;
  sixThisClaim: number;
}

export interface WeaponClaimCurveResult {
  points: WeaponClaimPoint[];
  claimCount: number;
  sixStarCount: number;
}

export interface ExpectedCurvePoint {
  pull: number;
  expect: number;
}
