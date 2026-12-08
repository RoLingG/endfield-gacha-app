/** 终末地主视图页签类型 */
export type EndFieldTab = 'char' | 'weapon' | 'all' | 'stats';

/** 终末地抽卡数据维度（干员 / 武器） */
export type EndFieldDataType = 'char' | 'weapon';

/**
 * 单条抽卡或赠礼流水记录。
 * `kind` 缺省或为 `'draw'` 表示真实抽卡；`gift_*` 表示寻访情报书、信物、补充武库箱、赠送武器等非抽卡赠礼记录。
 */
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

/** 按卡池分组 key（普通池为池名，复刻池为 `池名#期数`）映射的记录集合 */
export type PoolDataMap = Record<string, GachaRecord[]>;

/** 单个卡池的静态配置及当期 6★ UP 信息 */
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

/** 角色池与武器池配置列表 */
export interface PoolConfigList {
  charPools: PoolConfig[];
  weaponPools: PoolConfig[];
  lastUpdate: string;
}

/** 鹰角账号下绑定的单个服务器角色信息 */
export interface PlayerBindingInfo {
  uid: string;
  nickName: string;
  level: number;
  channelName: string;
  isOfficial: boolean;
  serverType: string;
}

/** 本地历史存档条目 */
export interface LocalArchive {
  uid: string;
  timestamp: string;
  path: string;
  servers: string[];
}

/** 应用版本更新检查结果 */
export interface UpdateInfo {
  currentVersion: string;
  latestVersion: string;
  releaseUrl: string;
  hasUpdate: boolean;
}

/** 临时导入 JSON 预览模式下的导出缓存 */
export interface TempExportData {
  type: EndFieldDataType;
  jsonData: string;
}

/**
 * 单个 6★ 出货详情。
 * `pityText` 为本池付费出货抽数（免费抽为 `'FREE'`）；`inheritedPity` 仅在同保底链首金继承上池水位时存在。
 */
export interface SixStarDetail {
  id: string;
  name: string;
  isNew: boolean;
  pityText: number | 'FREE';
  poolName?: string;
  poolId?: string;
  inheritedPity?: number;
}

/** 角色限定池大保底（120 / 240 抽）与情报书 / 加急招募阶段进度 */
export interface SparkInfo {
  sparkCount: number;
  targetLimit: number;
  subKey: string;
  subParams: Record<string, string | number>;
}

/** 卡池基础汇总统计（已排除赠礼记录；`notFreeTotal` 额外排除免费抽） */
export interface PoolStats {
  total: number;
  notFreeTotal: number;
  sixStarCount: number;
  fiveStarCount: number;
  fourStarCount: number;
  rate: string;
}

/** 6★ 平均出货抽数统计结果 */
export interface AvgPityResult {
  avgPity: number;
  sixStarCount: number;
}

/** 最长连续未出 6★ 与当前连续未出抽数 */
export interface MaxDroughtResult {
  maxDrought: number;
  currentDrought: number;
}

/** 单月抽卡统计条目 */
export interface MonthlyStatEntry {
  month: string;
  totalPulls: number;
  sixStarCount: number;
  upCount: number;
  offCount: number;
  rate: string;
}

/** 6★ 出货水位区间分布（每 10 抽一档，共 8 档） */
export interface PityDistribution {
  labels: string[];
  counts: number[];
  upCounts: number[];
  offCounts: number[];
}

/** 6★ UP 与歪率统计结果 */
export interface OffRateResult {
  sixStarCount: number;
  upCount: number;
  offCount: number;
  offRate: string;
}

/** 单池剖面中的单次 6★ 出货周期 */
export interface PoolProfileCycle {
  id: string;
  pity: number;
  name: string;
  isUp: boolean;
  isNew: boolean;
}

/** 单池出货周期剖面数据（含当前未出 6★ 的尾部抽数 `tail`） */
export interface PoolProfile {
  poolName: string;
  total: number;
  deepest: number;
  cycles: PoolProfileCycle[];
  tail: number;
}

/** 单池各星级出货数量堆叠条目 */
export interface RarityStackEntry {
  poolName: string;
  total: number;
  six: number;
  five: number;
  four: number;
}

/** 按卡池聚合的 UP 命中战绩记录 */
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

/** 角色池累计出货曲线单个采样点 */
export interface CumulativePoint {
  pull: number;
  six: number;
}

/** 角色池累计 6★ 曲线结果（区分主线特许链 `main` 与重构复刻链 `rerun`） */
export interface CumulativeCurveResult {
  main: CumulativePoint[];
  rerun: CumulativePoint[];
  maxPulls: number;
  mainTail: number;
  rerunTail: number;
}

/** 武器池按申领次数聚合的累计出货采样点 */
export interface WeaponClaimPoint {
  claim: number;
  six: number;
  poolName: string;
  sixThisClaim: number;
}

/** 武器池申领累计 6★ 曲线结果 */
export interface WeaponClaimCurveResult {
  points: WeaponClaimPoint[];
  claimCount: number;
  sixStarCount: number;
}

/** 理论期望累计 6★ 曲线采样点 */
export interface ExpectedCurvePoint {
  pull: number;
  expect: number;
}
