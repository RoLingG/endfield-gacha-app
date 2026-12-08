import {
  SPARK_TIER1,
  SPARK_TIER2,
  INTEL_BOOK_TIER,
  RUSH_RECRUIT_TIERS,
  RUSH_RECRUIT_MAX,
  PITY_BOOST_START,
  CHAR_BASE_RATE,
  CHAR_HARD_PITY,
  CHAR_PITY_MU,
  CHAR_PITY_SIGMA,
  WEAPON_PITY_MU,
  WEAPON_PITY_SIGMA,
  WEAPON_BASE_RATE,
  WEAPON_PULLS_PER_CLAIM,
  WEAPON_CLAIM_HARD_PITY,
  CHAR_UP_RATE,
  WEAPON_UP_RATE,
} from './constants';
import type {
  GachaRecord,
  PoolDataMap,
  SixStarDetail,
  SparkInfo,
  PoolStats,
  AvgPityResult,
  MaxDroughtResult,
  MonthlyStatEntry,
  PityDistribution,
  OffRateResult,
  PoolProfile,
  RarityStackEntry,
  UpHitRecord,
  CumulativeCurveResult,
  WeaponClaimCurveResult,
  ExpectedCurvePoint,
} from '@/types/endfield';

/** 空卡池统计默认值 */
export const DEFAULT_EMPTY_POOL_STATS: PoolStats = {
  total: 0,
  notFreeTotal: 0,
  sixStarCount: 0,
  fiveStarCount: 0,
  fourStarCount: 0,
  rate: '0.00',
};

/** 空平均出货抽数默认值 */
export const DEFAULT_AVG_PITY: AvgPityResult = { avgPity: 0, sixStarCount: 0 };

/** 空最长连续未出统计默认值 */
export const DEFAULT_MAX_DROUGHT: MaxDroughtResult = { maxDrought: 0, currentDrought: 0 };

/** 空歪率统计默认值 */
export const DEFAULT_OFF_RATE: OffRateResult = {
  sixStarCount: 0,
  upCount: 0,
  offCount: 0,
  offRate: '0.0',
};

/** 创建空的 8 档水位区间分布对象（每 10 抽一档，1-10 至 71-80） */
export function createEmptyPityDistribution(): PityDistribution {
  return {
    labels: ['1-10', '11-20', '21-30', '31-40', '41-50', '51-60', '61-70', '71-80'],
    counts: [0, 0, 0, 0, 0, 0, 0, 0],
    upCounts: [0, 0, 0, 0, 0, 0, 0, 0],
    offCounts: [0, 0, 0, 0, 0, 0, 0, 0],
  };
}

/** 生成卡池分组 key：复刻池为 `池名#期数`（如 `绚丽异彩#1`），普通池保持池名原样 */
export function makePoolKey(poolName: string, poolVersion?: number): string {
  return poolVersion && poolVersion > 0 ? `${poolName}#${poolVersion}` : poolName;
}

/** 将卡池分组 key 转为展示文案：复刻池格式化为 `池名 #期数`，普通池原样返回 */
export function formatPoolLabel(key: string): string {
  const parsed = parsePoolKey(key);
  return parsed.version > 0 ? `${parsed.name} #${parsed.version}` : parsed.name;
}

/** 从分组 key 还原原始池名与期数；普通池返回 `{ name: key, version: 0 }` */
export function parsePoolKey(key: string): { name: string; version: number } {
  if (!key) return { name: '', version: 0 };
  const idx = key.lastIndexOf('#');
  if (idx < 0) return { name: key, version: 0 };
  const version = Number(key.slice(idx + 1));
  if (!Number.isInteger(version) || version <= 0) return { name: key, version: 0 };
  return { name: key.slice(0, idx), version };
}

/** 将扁平抽卡流水按卡池分组 key 归类为 `PoolDataMap` */
export function groupDataByPool(flatList: GachaRecord[]): PoolDataMap {
  const grouped: PoolDataMap = {};
  if (!flatList || flatList.length === 0) return grouped;
  for (const item of flatList) {
    const pool = makePoolKey(item.poolName, item.poolVersion) || 'UNKNOWN';
    if (!grouped[pool]) {
      grouped[pool] = [];
    }
    grouped[pool].push(item);
  }
  return grouped;
}

/** 统一读取记录对应的干员名或武器名 */
export function getItemName(item: GachaRecord): string {
  return item.charName || item.weaponName || 'UNKNOWN';
}

/** 统一读取记录对应的干员 ID 或武器 ID */
export function getItemId(item: GachaRecord): string {
  return item.charId || item.weaponId || '';
}

/**
 * 判断流水是否为真实抽卡记录。
 * 排除 `kind` 非 `'draw'` 的赠礼条目（如 `gift_intel_book`、`gift_operator_token` 等），
 * 并防御性过滤旧版武器存档中 `kind` 丢失且 `charId`/`weaponId` 均空、`rarity === 0` 的赠礼流水。
 */
export function isDraw(item: GachaRecord): boolean {
  if (item.kind && item.kind !== 'draw') return false;
  if (!item.charId && !item.weaponId && item.rarity === 0) return false;
  return true;
}

/** 获取非抽卡赠礼记录的多语言兜底文案 key（当记录缺少 `nameText` 时使用） */
export function getGiftFallbackKey(item: GachaRecord): string {
  switch (item.kind) {
    case 'gift_intel_book':
      return 'history.giftIntelBook';
    case 'gift_operator_token':
      return 'history.giftOperatorToken';
    case 'gift_weapon_box':
      return 'history.giftWeaponBox';
    case 'gift_weapon':
      return 'history.giftWeapon';
    default:
      return 'history.giftGeneric';
  }
}

/** 不参与跨池水位继承及汇总概率统计的特殊卡池（常驻池与新手池） */
const EXCLUDED_FROM_PITY = ['standard', 'beginner'];

/** 判断是否为武器池（含官方接口拼写 `weponbox_` 及复刻武器池 `rerun_wpn_`） */
export function isWeaponPool(poolId?: string): boolean {
  if (!poolId) return false;
  return (
    poolId.startsWith('weaponbox_') ||
    poolId.startsWith('weponbox_') ||
    poolId.startsWith('rerun_wpn_')
  );
}

/** 判断是否为角色重构复刻池（拥有独立保底链） */
export function isRerunCharPool(poolId?: string): boolean {
  return !!poolId?.startsWith('rerun_chr_');
}

/** 判断是否为限定武器池（用于武器申领曲线统计） */
export function isLimitedWeaponPool(poolId?: string): boolean {
  return !!poolId?.startsWith('weponbox_') || !!poolId?.startsWith('rerun_wpn_');
}

function isPityExcluded(poolId?: string): boolean {
  return (!!poolId && EXCLUDED_FROM_PITY.includes(poolId)) || isWeaponPool(poolId);
}

type PityChain = 'main' | 'rerun_char';

/** 解析卡池所属跨池保底链：常驻/新手/武器池独立计算返回 `null`，复刻角色池归入 `rerun_char`，其余限定角色池归入 `main` */
function getPityChain(poolId?: string): PityChain | null {
  if (!poolId) return null;
  if (isPityExcluded(poolId)) return null;
  if (poolId.startsWith('rerun_chr_')) return 'rerun_char';
  return 'main';
}

function getEmptyChainPity(): Record<PityChain, number> {
  return { main: 0, rerun_char: 0 };
}

function getStatPityKey(poolId?: string): string {
  const chain = getPityChain(poolId);
  return chain ?? `solo:${poolId || ''}`;
}

function isStatsExcluded(poolId?: string): boolean {
  return !!poolId && EXCLUDED_FROM_PITY.includes(poolId);
}

function sortByTimeAsc(items: GachaRecord[]): GachaRecord[] {
  return [...items].sort(
    (a, b) => Number(a.gachaTs) - Number(b.gachaTs) || Number(a.seqId) - Number(b.seqId),
  );
}

/** 按卡池配置顺序排列 `dataMap` 的 key（从旧到新，同池复刻按期数升序，未配置池追加在末尾） */
export function getOrderedPoolKeys(dataMap: PoolDataMap, poolOrder: string[]): string[] {
  const dataKeys = Object.keys(dataMap);
  const ordered: string[] = [];
  const used = new Set<string>();
  for (const orderName of poolOrder) {
    const matched = dataKeys.filter((k) => parsePoolKey(k).name === orderName);
    matched.sort((a, b) => parsePoolKey(a).version - parsePoolKey(b).version);
    for (const k of matched) {
      ordered.push(k);
      used.add(k);
    }
  }
  for (const k of dataKeys) {
    if (!used.has(k)) ordered.push(k);
  }
  return ordered;
}

/**
 * 计算卡池 6★ 出货详情列表。
 * 业务口径：
 * - 仅统计真实抽卡（排除 `gift_*` 赠礼记录）；免费抽 6★ 展示为 `'FREE'` 且不重置保底水位。
 * - 主线限定角色池（`main`）与复刻角色池（`rerun_char`）各自跨池继承保底；常驻、新手及武器池各自独立计数。
 * - 单池视图可传入全量记录 `allItems`，用于计算该池首个付费 6★ 继承自上池的水位 `inheritedPity`。
 */
export function calculateSixStarDetails(
  items: GachaRecord[],
  reverse = false,
  allItems?: GachaRecord[],
): SixStarDetail[] {
  if (!items || !Array.isArray(items) || items.length === 0) return [];

  const pitySource = allItems || items;
  const sorted = sortByTimeAsc(pitySource);

  const pools: Record<string, GachaRecord[]> = {};
  const poolOrder: string[] = [];
  for (const item of sorted) {
    const key = makePoolKey(item.poolName, item.poolVersion);
    if (!pools[key]) {
      pools[key] = [];
      poolOrder.push(key);
    }
    pools[key].push(item);
  }

  const displayPools = new Set(items.map((i) => makePoolKey(i.poolName, i.poolVersion)));

  const allDetails: SixStarDetail[] = [];
  const chainPity = getEmptyChainPity();

  for (const key of poolOrder) {
    const firstItem = pools[key][0];
    const chain = getPityChain(firstItem?.poolId);

    if (!chain) {
      let poolPity = 0;
      const details: SixStarDetail[] = [];
      for (const item of pools[key]) {
        if (!isDraw(item)) continue;
        if (item.rarity === 6 && displayPools.has(key)) {
          const detail: SixStarDetail = {
            id: getItemId(item),
            name: getItemName(item),
            isNew: item.isNew,
            pityText: item.isFree ? 'FREE' : ++poolPity,
            poolId: item.poolId,
          };
          if (item.poolName) detail.poolName = makePoolKey(item.poolName, item.poolVersion);
          details.push(detail);
          if (!item.isFree) poolPity = 0;
        } else if (!item.isFree) {
          poolPity++;
        }
      }
      if (reverse) details.reverse();
      allDetails.push(...details);
    } else {
      const details: SixStarDetail[] = [];
      const inheritedPity = chainPity[chain];
      let poolPity = 0;
      let firstSixStar = true;
      for (const item of pools[key]) {
        if (!isDraw(item)) continue;
        if (item.rarity === 6) {
          if (displayPools.has(key)) {
            const detail: SixStarDetail = {
              id: getItemId(item),
              name: getItemName(item),
              isNew: item.isNew,
              pityText: item.isFree ? 'FREE' : ++poolPity,
              poolId: item.poolId,
            };
            if (item.poolName) detail.poolName = makePoolKey(item.poolName, item.poolVersion);
            if (!item.isFree && firstSixStar && inheritedPity > 0) {
              detail.inheritedPity = inheritedPity;
            }
            details.push(detail);
          } else if (!item.isFree) {
            poolPity++;
          }
          firstSixStar = false;
          if (!item.isFree) {
            chainPity[chain] = 0;
            poolPity = 0;
          }
        } else if (!item.isFree) {
          chainPity[chain]++;
          poolPity++;
        }
      }
      if (reverse) details.reverse();
      allDetails.push(...details);
    }
  }
  return allDetails;
}

function nextRushTier(count: number): number {
  return RUSH_RECRUIT_TIERS.find((tier) => count < tier) ?? RUSH_RECRUIT_MAX;
}

/**
 * 计算限定角色池大保底（120 / 240 抽）与附属奖励阶段进度。
 * 仅计入付费真实抽卡（排除免费抽与赠礼）；特许池展示寻访情报书进度，重构复刻池展示加急招募三档进度。
 * 参数 `reversed` 需按时间正序排列。
 */
export function calculateSparkInfo(
  reversed: GachaRecord[],
  targetUp: string,
  poolId = '',
): SparkInfo {
  const isRerun = isRerunCharPool(poolId);
  let sparkCount = 0;
  let sparkConsumed = false;
  for (const item of reversed) {
    if (!isDraw(item)) continue;
    if (!item.isFree) sparkCount++;
    const name = getItemName(item);
    if (name === targetUp && !item.isFree && sparkCount <= SPARK_TIER1) {
      sparkConsumed = true;
    }
  }

  let targetLimit: number;
  let subKey: string;
  let subParams: Record<string, string | number> = {};
  if (sparkCount >= SPARK_TIER2) {
    targetLimit = SPARK_TIER2;
    subKey = 'spark.maxReached';
  } else if (sparkCount > SPARK_TIER1) {
    targetLimit = SPARK_TIER2;
    subKey = 'spark.nextTarget';
    subParams = { tier: SPARK_TIER2 };
  } else {
    targetLimit = sparkConsumed ? SPARK_TIER2 : SPARK_TIER1;
    if (isRerun) {
      if (sparkCount >= RUSH_RECRUIT_MAX) {
        subKey = 'spark.rushMaxed';
      } else {
        subKey = 'spark.rushRecruit';
        subParams = { count: sparkCount, tier: nextRushTier(sparkCount) };
      }
    } else if (sparkCount < INTEL_BOOK_TIER) {
      subKey = 'spark.intelBook';
      subParams = { count: sparkCount, tier: INTEL_BOOK_TIER };
    } else if (sparkConsumed) {
      subKey = 'spark.tier1Consumed';
      subParams = { tier1: SPARK_TIER1, tier2: SPARK_TIER2 };
    } else {
      subKey = 'spark.intelBookObtained';
    }
  }

  return { sparkCount, targetLimit, subKey, subParams };
}

/** 按时间顺序计算每个卡池的当前剩余水位（同保底链跨池继承，排除免费抽与赠礼记录） */
export function calculatePerPoolPity(
  dataMap: PoolDataMap,
  poolOrder: string[],
): Record<string, number> {
  const perPoolPity: Record<string, number> = {};
  const chainPity = getEmptyChainPity();
  const allPoolNames = getOrderedPoolKeys(dataMap, poolOrder);

  for (const poolName of allPoolNames) {
    if (!dataMap[poolName]) continue;
    const chain = getPityChain(dataMap[poolName][0]?.poolId);
    const items = sortByTimeAsc(dataMap[poolName]);

    if (!chain) {
      let poolPity = 0;
      for (const item of items) {
        if (!isDraw(item) || item.isFree) continue;
        poolPity++;
        if (item.rarity === 6) poolPity = 0;
      }
      perPoolPity[poolName] = poolPity;
      continue;
    }

    for (const item of items) {
      if (!isDraw(item) || item.isFree) continue;
      chainPity[chain]++;
      if (item.rarity === 6) chainPity[chain] = 0;
    }
    perPoolPity[poolName] = chainPity[chain];
  }

  return perPoolPity;
}

/** 计算角色池在当前水位 `currentPity` 下的下一抽 6★ 概率（百分比，65 抽起每抽 +5%，第 80 抽 100%） */
export function calcSingleProb(currentPity: number): number {
  if (currentPity >= CHAR_HARD_PITY - 1) {
    return 100;
  }
  if (currentPity >= PITY_BOOST_START) {
    const extraRate = (currentPity - (PITY_BOOST_START - 1)) * 5;
    return Math.min(CHAR_BASE_RATE + extraRate, 100);
  }
  return CHAR_BASE_RATE;
}

/** 计算角色池从 `basePity` 起连续 `pulls` 抽内至少出一次 6★ 的累计概率（百分比） */
export function calcCumulatedProb(basePity: number, pulls: number): number {
  let probNoSix = 1;
  for (let k = 1; k <= pulls; k++) {
    const p = calcSingleProb(basePity + k) / 100;
    probNoSix *= 1 - p;
  }
  return (1 - probNoSix) * 100;
}

/** 计算角色限定池软保底概率提升阶段的展示颜色与单抽/十连出率文案 */
export function calculatePityBoost(
  currentPity: number,
  poolId: string | undefined,
  isWeapon: boolean,
): { pityColor: string; pitySubText: string } {
  if (
    !isWeapon &&
    currentPity >= PITY_BOOST_START &&
    (!poolId || !EXCLUDED_FROM_PITY.includes(poolId))
  ) {
    const singlePullProb = calcSingleProb(currentPity);
    const tenPullProb = calcCumulatedProb(currentPity, 10);
    return {
      pityColor: '#ff5722',
      pitySubText: `1x: ${singlePullProb.toFixed(1)}% // 10x: ${tenPullProb.toFixed(1)}%`,
    };
  }
  return {
    pityColor: 'var(--ef-yellow)',
    pitySubText: 'SINCE LAST 6★',
  };
}

/** 计算卡池基础汇总统计（排除赠礼记录；`notFreeTotal` 额外排除免费抽） */
export function calculatePoolStats(items: GachaRecord[]): PoolStats {
  if (!items || !Array.isArray(items) || items.length === 0) {
    return { ...DEFAULT_EMPTY_POOL_STATS };
  }
  const drawItems = items.filter(isDraw);
  const total = drawItems.length;
  const notFreeTotal = drawItems.filter((item) => !item.isFree).length;
  const sixStarCount = drawItems.filter((i) => i.rarity === 6).length;
  const fiveStarCount = drawItems.filter((i) => i.rarity === 5).length;
  const fourStarCount = drawItems.filter((i) => i.rarity === 4).length;
  const rate = total > 0 ? ((sixStarCount / total) * 100).toFixed(2) : '0.00';
  return { total, notFreeTotal, sixStarCount, fiveStarCount, fourStarCount, rate };
}

/** 按卡池配置顺序倒序（新池 → 旧池）合并全部卡池记录，供全池视图使用 */
export function mergeAllPoolsData(dataMap: PoolDataMap, poolOrder: string[]): GachaRecord[] {
  if (!dataMap || typeof dataMap !== 'object' || Object.keys(dataMap).length === 0) return [];

  const dataKeys = Object.keys(dataMap);
  const merged: GachaRecord[] = [];
  const used = new Set<string>();
  for (let i = poolOrder.length - 1; i >= 0; i--) {
    const matched = dataKeys.filter((k) => parsePoolKey(k).name === poolOrder[i]);
    matched.sort((a, b) => parsePoolKey(a).version - parsePoolKey(b).version);
    for (const k of matched) {
      merged.push(...dataMap[k]);
      used.add(k);
    }
  }
  for (const k of dataKeys) {
    if (!used.has(k)) merged.push(...dataMap[k]);
  }
  return merged;
}

/** 计算付费 6★ 平均出货抽数（按保底链跨池累计，排除常驻/新手池、免费抽与赠礼） */
export function calculateAvgPity(items: GachaRecord[]): AvgPityResult {
  if (!items || !Array.isArray(items) || items.length === 0) return { ...DEFAULT_AVG_PITY };

  const sorted = sortByTimeAsc(items);
  const chainPity: Record<string, number> = {};
  let sixCount = 0;
  const pityList: number[] = [];
  for (const item of sorted) {
    if (!isDraw(item) || item.isFree) continue;
    const key = getStatPityKey(item.poolId);
    chainPity[key] = (chainPity[key] || 0) + 1;
    if (item.rarity === 6) {
      if (!isStatsExcluded(item.poolId)) {
        pityList.push(chainPity[key]);
        sixCount++;
      }
      chainPity[key] = 0;
    }
  }
  const avgPity =
    pityList.length > 0
      ? +(pityList.reduce((a, b) => a + b, 0) / pityList.length).toFixed(1)
      : 0;
  return { avgPity, sixStarCount: sixCount };
}

/**
 * 计算历史最长连续未出 6★ 抽数与主线池当前连续未出抽数。
 * `maxDrought` 仅统计已出 6★ 之间的历史间隔；排除常驻/新手池、免费抽与赠礼。
 */
export function calculateMaxDrought(items: GachaRecord[]): MaxDroughtResult {
  if (!items || !Array.isArray(items) || items.length === 0) return { ...DEFAULT_MAX_DROUGHT };

  const sorted = sortByTimeAsc(items);
  const chainStreak: Record<string, number> = {};
  let maxDrought = 0;
  for (const item of sorted) {
    if (!isDraw(item) || item.isFree || isStatsExcluded(item.poolId)) continue;
    const key = getStatPityKey(item.poolId);
    if (item.rarity === 6) {
      if ((chainStreak[key] || 0) > maxDrought) maxDrought = chainStreak[key];
      chainStreak[key] = 0;
    } else {
      chainStreak[key] = (chainStreak[key] || 0) + 1;
    }
  }
  return { maxDrought, currentDrought: chainStreak.main || 0 };
}

/** 按自然月聚合抽数、6★ 数量及 UP/歪拆解（排除常驻/新手池与赠礼记录） */
export function calculateMonthlyStats(
  items: GachaRecord[],
  poolConfig: Record<string, string> = {},
): MonthlyStatEntry[] {
  if (!items || !Array.isArray(items) || items.length === 0) return [];

  const monthMap = new Map<
    string,
    { totalPulls: number; sixStarCount: number; upCount: number; offCount: number }
  >();
  for (const item of items) {
    if (!isDraw(item) || isStatsExcluded(item.poolId)) continue;
    const date = new Date(Number(item.gachaTs));
    if (Number.isNaN(date.getTime())) continue;
    const month = date.toISOString().slice(0, 7);
    if (!monthMap.has(month)) {
      monthMap.set(month, { totalPulls: 0, sixStarCount: 0, upCount: 0, offCount: 0 });
    }
    const entry = monthMap.get(month)!;
    entry.totalPulls++;
    if (item.rarity === 6) {
      entry.sixStarCount++;
      const upName = poolConfig[item.poolName];
      if (upName && getItemName(item) === upName) {
        entry.upCount++;
      } else {
        entry.offCount++;
      }
    }
  }
  const result: MonthlyStatEntry[] = [];
  for (const [month, data] of monthMap) {
    result.push({
      month,
      totalPulls: data.totalPulls,
      sixStarCount: data.sixStarCount,
      upCount: data.upCount,
      offCount: data.offCount,
      rate:
        data.sixStarCount > 0
          ? ((data.sixStarCount / data.totalPulls) * 100).toFixed(2) + '%'
          : '0.00%',
    });
  }
  result.sort((a, b) => a.month.localeCompare(b.month));
  return result;
}

/** 按每 10 抽一档统计付费 6★ 的水位分布及 UP/歪拆解（排除常驻/新手池、免费抽与赠礼） */
export function calculatePityDistribution(
  items: GachaRecord[],
  poolConfig: Record<string, string> = {},
): PityDistribution {
  if (!items || !Array.isArray(items) || items.length === 0) return createEmptyPityDistribution();

  const sorted = sortByTimeAsc(items);
  const buckets = [0, 0, 0, 0, 0, 0, 0, 0];
  const upBuckets = [0, 0, 0, 0, 0, 0, 0, 0];
  const offBuckets = [0, 0, 0, 0, 0, 0, 0, 0];
  const chainStreak: Record<string, number> = {};
  for (const item of sorted) {
    if (!isDraw(item) || item.isFree) continue;
    const key = getStatPityKey(item.poolId);
    chainStreak[key] = (chainStreak[key] || 0) + 1;
    if (item.rarity === 6) {
      if (!isStatsExcluded(item.poolId)) {
        const bucketIndex = Math.min(Math.floor((chainStreak[key] - 1) / 10), 7);
        buckets[bucketIndex]++;
        const upName = poolConfig[item.poolName];
        if (upName && getItemName(item) === upName) {
          upBuckets[bucketIndex]++;
        } else {
          offBuckets[bucketIndex]++;
        }
      }
      chainStreak[key] = 0;
    }
  }
  return {
    labels: ['1-10', '11-20', '21-30', '31-40', '41-50', '51-60', '61-70', '71-80'],
    counts: buckets,
    upCounts: upBuckets,
    offCounts: offBuckets,
  };
}

/** 基于平均出货抽数的正态近似 Z 分数评估出货速度欧非等级；6★ 样本数不足 3 个时返回 `null` */
export function calculateLuckLevel(
  avgPity: number,
  sixStarCount: number,
  isWeapon: boolean,
): string | null {
  if (sixStarCount < 3) return null;
  const mu = isWeapon ? WEAPON_PITY_MU : CHAR_PITY_MU;
  const sigma = isWeapon ? WEAPON_PITY_SIGMA : CHAR_PITY_SIGMA;
  const z = (avgPity - mu) / (sigma / Math.sqrt(sixStarCount));
  if (z < -1.5) return 'stats.luckEmp';
  if (z < -0.5) return 'stats.luckAbove';
  if (z < 0.5) return 'stats.luckNormal';
  if (z < 1.5) return 'stats.luckBelow';
  return 'stats.luckBad';
}

/** 基于 UP 命中占比的正态近似 Z 分数评估 UP 命中欧非等级；6★ 样本数不足 3 个时返回 `null` */
export function calculateUpLevel(
  upCount: number,
  sixStarCount: number,
  isWeapon: boolean,
): string | null {
  if (sixStarCount < 3) return null;
  const p = isWeapon ? WEAPON_UP_RATE : CHAR_UP_RATE;
  const z = (upCount / sixStarCount - p) / Math.sqrt((p * (1 - p)) / sixStarCount);
  if (z > 1.5) return 'stats.luckEmp';
  if (z > 0.5) return 'stats.luckAbove';
  if (z > -0.5) return 'stats.luckNormal';
  if (z > -1.5) return 'stats.luckBelow';
  return 'stats.luckBad';
}

/** 统计已配置 UP 目标卡池的 6★ 歪率（排除常驻/新手池与赠礼，含免费抽 6★） */
export function calculateOffRate(
  items: GachaRecord[],
  poolConfig: Record<string, string> = {},
): OffRateResult {
  if (!items || !Array.isArray(items) || items.length === 0) return { ...DEFAULT_OFF_RATE };

  let sixStarCount = 0;
  let upCount = 0;
  let offCount = 0;
  for (const item of items) {
    if (!isDraw(item) || item.rarity !== 6 || isStatsExcluded(item.poolId)) continue;
    const upName = poolConfig[item.poolName];
    if (!upName) continue;
    sixStarCount++;
    if (getItemName(item) === upName) upCount++;
    else offCount++;
  }
  const offRate = sixStarCount > 0 ? ((offCount / sixStarCount) * 100).toFixed(1) : '0.0';
  return { sixStarCount, upCount, offCount, offRate };
}

/** 生成各卡池的付费出货周期剖面（仅计付费真实抽卡，含未出 6★ 的尾部抽数 `tail`） */
export function calculatePoolProfile(
  dataMap: PoolDataMap,
  poolOrder: string[],
  poolConfig: Record<string, string> = {},
): PoolProfile[] {
  const profiles: PoolProfile[] = [];
  if (!dataMap || typeof dataMap !== 'object') return profiles;

  const poolNames = getOrderedPoolKeys(dataMap, poolOrder);
  for (const poolName of poolNames) {
    const items = dataMap[poolName];
    if (!items || items.length === 0) continue;

    const drawItems = items.filter((i) => isDraw(i) && !i.isFree);
    const total = drawItems.length;
    if (total === 0) continue;

    const sorted = sortByTimeAsc(drawItems);
    const upName = poolConfig[parsePoolKey(poolName).name];

    let streak = 0;
    let deepest = 0;
    const cycles: PoolProfile['cycles'] = [];
    for (const item of sorted) {
      streak++;
      if (item.rarity === 6) {
        cycles.push({
          id: getItemId(item),
          pity: streak,
          name: getItemName(item),
          isUp: !!(upName && getItemName(item) === upName),
          isNew: !!item.isNew,
        });
        if (streak > deepest) deepest = streak;
        streak = 0;
      }
    }
    profiles.push({
      poolName,
      total,
      deepest,
      cycles,
      tail: streak,
    });
  }
  return profiles;
}

/** 按卡池顺序汇总 6★/5★/4★ 出货数量堆叠数据（排除赠礼记录） */
export function calculateRarityStack(
  dataMap: PoolDataMap,
  poolOrder: string[],
): RarityStackEntry[] {
  const stacks: RarityStackEntry[] = [];
  if (!dataMap || typeof dataMap !== 'object') return stacks;

  const poolNames = getOrderedPoolKeys(dataMap, poolOrder);
  for (const poolName of poolNames) {
    const items = dataMap[poolName];
    if (!items || !Array.isArray(items) || items.length === 0) continue;
    const stats = calculatePoolStats(items);
    stacks.push({
      poolName,
      total: stats.total,
      six: stats.sixStarCount,
      five: stats.fiveStarCount,
      four: stats.fourStarCount,
    });
  }
  return stacks;
}

/** 按卡池聚合 UP 命中战绩表（仅计配置了 UP 目标的池子，排除免费抽与赠礼，保底间隔跨池继承） */
export function calculateUpHitRecords(
  items: GachaRecord[],
  poolConfig: Record<string, string> = {},
): UpHitRecord[] {
  if (!items || !Array.isArray(items) || items.length === 0) return [];

  const sorted = sortByTimeAsc(items.filter((item) => isDraw(item) && !item.isFree));

  const recordMap = new Map<
    string,
    {
      poolName: string;
      poolId: string;
      upName: string;
      sixStarCount: number;
      upCount: number;
      offCount: number;
      deepest: number;
      pulls: number;
      pitySum: number;
    }
  >();

  const ensureRow = (poolKey: string, poolId: string, upName: string) => {
    if (!recordMap.has(poolKey)) {
      recordMap.set(poolKey, {
        poolName: poolKey,
        poolId,
        upName,
        sixStarCount: 0,
        upCount: 0,
        offCount: 0,
        deepest: 0,
        pulls: 0,
        pitySum: 0,
      });
    }
    return recordMap.get(poolKey)!;
  };

  let lastPoolId = '';
  let currentUp: string | null = null;
  const chainStreak: Record<string, number> = {};

  for (const item of sorted) {
    if (item.poolId !== lastPoolId) {
      lastPoolId = item.poolId;
      currentUp = poolConfig[item.poolName] || null;
    }
    const key = getStatPityKey(item.poolId);
    chainStreak[key] = (chainStreak[key] || 0) + 1;
    const streak = chainStreak[key];
    if (currentUp) {
      ensureRow(makePoolKey(item.poolName, item.poolVersion), item.poolId, currentUp).pulls++;
    }

    if (item.rarity === 6) {
      const upName = poolConfig[item.poolName];
      if (!upName) {
        chainStreak[key] = 0;
        continue;
      }
      const rec = ensureRow(makePoolKey(item.poolName, item.poolVersion), item.poolId, upName);
      rec.sixStarCount++;
      rec.pitySum += streak;
      if (getItemName(item) === upName) rec.upCount++;
      else rec.offCount++;
      if (streak > rec.deepest) rec.deepest = streak;
      chainStreak[key] = 0;
    }
  }

  return [...recordMap.values()].map((rec) => ({
    poolName: rec.poolName,
    poolId: rec.poolId,
    upName: rec.upName,
    pulls: rec.pulls,
    sixStarCount: rec.sixStarCount,
    upCount: rec.upCount,
    offCount: rec.offCount,
    deepest: rec.deepest,
    rate: rec.pulls > 0 ? +((rec.sixStarCount / rec.pulls) * 100).toFixed(2) : 0,
    avgPity: rec.sixStarCount > 0 ? +(rec.pitySum / rec.sixStarCount).toFixed(1) : 0,
    offRate: rec.sixStarCount > 0 ? +((rec.offCount / rec.sixStarCount) * 100).toFixed(0) : 0,
  }));
}

/** 构建角色池累计付费抽数与累计 6★ 曲线（分别追踪主线链 `main` 与复刻链 `rerun`） */
export function calculateCumulativeCurve(items: GachaRecord[]): CumulativeCurveResult {
  const empty: CumulativeCurveResult = {
    main: [],
    rerun: [],
    maxPulls: 0,
    mainTail: 0,
    rerunTail: 0,
  };
  if (!items || !Array.isArray(items) || items.length === 0) return empty;

  const sorted = sortByTimeAsc(
    items.filter((item) => isDraw(item) && !item.isFree && !isStatsExcluded(item.poolId)),
  );

  const chains: Record<
    PityChain,
    { points: { pull: number; six: number }[]; cum: number; six: number; streak: number }
  > = {
    main: { points: [{ pull: 0, six: 0 }], cum: 0, six: 0, streak: 0 },
    rerun_char: { points: [{ pull: 0, six: 0 }], cum: 0, six: 0, streak: 0 },
  };

  for (const item of sorted) {
    const chain = getPityChain(item.poolId);
    if (!chain) continue;
    const c = chains[chain];
    c.streak++;
    if (item.rarity === 6) {
      c.cum += c.streak;
      c.six++;
      c.points.push({ pull: c.cum, six: c.six });
      c.streak = 0;
    }
  }

  return {
    main: chains.main.points,
    rerun: chains.rerun_char.points,
    maxPulls: Math.max(chains.main.cum, chains.rerun_char.cum),
    mainTail: chains.main.streak,
    rerunTail: chains.rerun_char.streak,
  };
}

/** 按同一 `gachaTs` 聚合武器限定池每次申领（十连）的累计 6★ 曲线（排除免费与赠礼） */
export function calculateWeaponClaimCurves(items: GachaRecord[]): WeaponClaimCurveResult {
  if (!items || !Array.isArray(items) || items.length === 0) {
    return { points: [], claimCount: 0, sixStarCount: 0 };
  }

  const sorted = sortByTimeAsc(
    items.filter((item) => isDraw(item) && !item.isFree && isLimitedWeaponPool(item.poolId)),
  );

  const claims: { ts: string; poolName: string; six: number }[] = [];
  for (const item of sorted) {
    const last = claims[claims.length - 1];
    if (last && last.ts === item.gachaTs) {
      if (item.rarity === 6) last.six++;
      continue;
    }
    claims.push({
      ts: item.gachaTs,
      poolName: item.poolName || item.poolId,
      six: item.rarity === 6 ? 1 : 0,
    });
  }

  const points = [{ claim: 0, six: 0, poolName: '', sixThisClaim: 0 }];
  let cumSix = 0;
  claims.forEach((c, i) => {
    cumSix += c.six;
    points.push({ claim: i + 1, six: cumSix, poolName: c.poolName, sixThisClaim: c.six });
  });

  return { points, claimCount: claims.length, sixStarCount: cumSix };
}

/** 计算理论期望累计 6★ 曲线（角色池按更新过程动态规划，武器池按 4 次申领保底周期线性期望） */
export function calculateExpectedCurve(maxPulls: number, isWeapon = false): ExpectedCurvePoint[] {
  return isWeapon ? buildWeaponExpectedCurve(maxPulls) : buildCharExpectedCurve(maxPulls);
}

function buildCharExpectedCurve(maxPulls: number): ExpectedCurvePoint[] {
  const curve: ExpectedCurvePoint[] = [{ pull: 0, expect: 0 }];
  if (!maxPulls || maxPulls <= 0) return curve;

  const pOf = (k: number) => calcSingleProb(k - 1) / 100;

  const alive: number[] = [1];
  for (let k = 1; k <= CHAR_HARD_PITY; k++) {
    alive[k] = alive[k - 1] * (1 - pOf(k));
  }

  const q = new Array<number>(maxPulls + 1).fill(0);
  const start = new Array<number>(maxPulls + 1).fill(0);
  start[1] = 1;

  for (let n = 1; n <= maxPulls; n++) {
    if (start[n] <= 0) continue;
    for (let k = 1; k <= CHAR_HARD_PITY && n + k - 1 <= maxPulls; k++) {
      const hitAt = n + k - 1;
      const pHit = start[n] * alive[k - 1] * pOf(k);
      q[hitAt] += pHit;
      if (hitAt + 1 <= maxPulls) start[hitAt + 1] += pHit;
    }
  }

  let expect = 0;
  for (let n = 1; n <= maxPulls; n++) {
    expect += q[n];
    curve.push({ pull: n, expect: +expect.toFixed(4) });
  }
  return curve;
}

function buildWeaponExpectedCurve(maxPulls: number): ExpectedCurvePoint[] {
  const curve: ExpectedCurvePoint[] = [{ pull: 0, expect: 0 }];
  if (!maxPulls || maxPulls <= 0) return curve;

  const per = WEAPON_PULLS_PER_CLAIM;
  const p0 = 1 - Math.pow(1 - WEAPON_BASE_RATE / 100, per);

  const claimDist: { claim: number; pmf: number }[] = [];
  let alive = 1;
  for (let n = 1; n <= WEAPON_CLAIM_HARD_PITY; n++) {
    const p = n === WEAPON_CLAIM_HARD_PITY ? 1 : p0;
    claimDist.push({ claim: n, pmf: alive * p });
    alive *= 1 - p;
  }

  const avgCyclePieces = claimDist.reduce((sum, d) => sum + d.claim * per * d.pmf, 0);
  const perPieceExpect = 1 / avgCyclePieces;

  let expect = 0;
  for (let n = 1; n <= maxPulls; n++) {
    expect += perPieceExpect;
    curve.push({ pull: n, expect: +expect.toFixed(4) });
  }
  return curve;
}

/** 统计已配置 UP 目标卡池的 6★ 总数与 UP 命中数（排除常驻/新手池与赠礼记录） */
export function calculateUpStats(
  items: GachaRecord[],
  poolConfig: Record<string, string> = {},
): { upCount: number; sixStarCount: number } {
  let upCount = 0;
  let sixStarCount = 0;
  for (const item of items) {
    if (!isDraw(item) || item.rarity !== 6 || isStatsExcluded(item.poolId)) continue;
    const upName = poolConfig[item.poolName];
    if (!upName) continue;
    sixStarCount++;
    if (getItemName(item) === upName) upCount++;
  }
  return { upCount, sixStarCount };
}
