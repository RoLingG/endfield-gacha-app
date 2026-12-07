import { describe, it, expect } from 'vitest';
import {
  makePoolKey,
  parsePoolKey,
  formatPoolLabel,
  groupDataByPool,
  isDraw,
  getGiftFallbackKey,
  calculateSixStarDetails,
  calculateSparkInfo,
  calculatePerPoolPity,
  calculatePoolStats,
  calculateAvgPity,
  calculateMaxDrought,
  calculatePityDistribution,
  calculateOffRate,
  calculateUpHitRecords,
  calculateCumulativeCurve,
  calculateWeaponClaimCurves,
  calculateExpectedCurve,
  calculateLuckLevel,
  calculateUpLevel,
  calculateUpStats,
} from './endfieldStats';
import type { GachaRecord } from '@/types/endfield';

function makeRecord(overrides: Partial<GachaRecord> = {}): GachaRecord {
  return {
    kind: 'draw',
    charId: 'chr_0003_endminf',
    charName: '管理员',
    poolId: 'special_1_0_1',
    poolName: '熔火灼痕',
    rarity: 4,
    isFree: false,
    isNew: false,
    gachaTs: '1770000000000',
    seqId: '1',
    ...overrides,
  };
}

describe('endfieldStats pool key helpers', () => {
  it('handles normal and rerun pool keys', () => {
    expect(makePoolKey('熔火灼痕', 0)).toBe('熔火灼痕');
    expect(makePoolKey('绚丽异彩', 1)).toBe('绚丽异彩#1');
    expect(parsePoolKey('绚丽异彩#2')).toEqual({ name: '绚丽异彩', version: 2 });
    expect(parsePoolKey('熔火灼痕')).toEqual({ name: '熔火灼痕', version: 0 });
    expect(formatPoolLabel('绚丽异彩#1')).toBe('绚丽异彩 #1');
    expect(formatPoolLabel('熔火灼痕')).toBe('熔火灼痕');
  });
});

describe('endfieldStats pity inheritance & non-draw filtering', () => {
  it('inherits pity across limited char pools, excludes free draws and gift_intel_book, and isolates rerun chain', () => {
    const records: GachaRecord[] = [];
    let ts = 1770000000000;
    // Pool A: 30 paid 4★ + 1 gift_intel_book + 1 free 4★
    for (let i = 1; i <= 30; i++) {
      records.push(makeRecord({ poolId: 'special_1_0_1', poolName: '熔火灼痕', seqId: String(i), gachaTs: String(ts++) }));
    }
    records.push(makeRecord({ kind: 'gift_intel_book', nameText: '寻访情报书', poolId: 'special_1_0_1', poolName: '熔火灼痕', rarity: 0, seqId: '31', gachaTs: String(ts++) }));
    records.push(makeRecord({ isFree: true, poolId: 'special_1_0_1', poolName: '熔火灼痕', seqId: '32', gachaTs: String(ts++) }));

    // Rerun pool: 10 paid 4★ (separate rerun_char chain!)
    for (let i = 1; i <= 10; i++) {
      records.push(makeRecord({ poolId: 'rerun_chr_yvonne', poolName: '绚丽异彩', poolVersion: 1, seqId: String(100 + i), gachaTs: String(ts++) }));
    }

    // Pool B: 9 paid 4★ + 1 paid 6★ (should inherit 30 from Pool A => total 40)
    for (let i = 1; i <= 9; i++) {
      records.push(makeRecord({ poolId: 'special_1_0_2', poolName: '轻飘飘的信使', seqId: String(200 + i), gachaTs: String(ts++) }));
    }
    records.push(
      makeRecord({
        poolId: 'special_1_0_2',
        poolName: '轻飘飘的信使',
        charId: 'chr_0013_aglina',
        charName: '洁尔佩塔',
        rarity: 6,
        isNew: true,
        seqId: '210',
        gachaTs: String(ts++),
      }),
    );

    const grouped = groupDataByPool(records);
    const perPool = calculatePerPoolPity(grouped, ['熔火灼痕', '轻飘飘的信使', '绚丽异彩']);
    expect(perPool['熔火灼痕']).toBe(30);
    expect(perPool['轻飘飘的信使']).toBe(0);
    expect(perPool['绚丽异彩#1']).toBe(10);

    const details = calculateSixStarDetails(grouped['轻飘飘的信使'], true, records);
    expect(details).toHaveLength(1);
    expect(details[0].pityText).toBe(10);
    expect(details[0].inheritedPity).toBe(30);
    expect(details[0].id).toBe('chr_0013_aglina');

    const avg = calculateAvgPity(records);
    expect(avg.sixStarCount).toBe(1);
    expect(avg.avgPity).toBe(40);

    const statsA = calculatePoolStats(grouped['熔火灼痕']);
    expect(statsA.total).toBe(31); // 30 paid + 1 free, excludes gift_intel_book
    expect(statsA.notFreeTotal).toBe(30);
  });

  it('excludes all 4 gift_* kinds and legacy weapon gift rows from draws and maps fallback keys', () => {
    const gifts: GachaRecord[] = [
      makeRecord({ kind: 'gift_intel_book', nameText: '寻访情报书', charId: '', charName: '', rarity: 0, seqId: 'g1' }),
      makeRecord({ kind: 'gift_operator_token', nameText: '莱万汀的信物', charId: '', charName: '', rarity: 0, seqId: 'g2' }),
      makeRecord({ kind: 'gift_weapon_box', nameText: '补充武库箱', poolId: 'weponbox_1_0_1', poolName: '熔铸申领', charId: undefined, charName: undefined, weaponId: '', weaponName: '', rarity: 0, seqId: 'g3' }),
      makeRecord({ kind: 'gift_weapon', nameText: '熔铸火焰', poolId: 'weponbox_1_0_1', poolName: '熔铸申领', charId: undefined, charName: undefined, weaponId: 'wpn_sword_0006', weaponName: '熔铸火焰', rarity: 6, seqId: 'g4' }),
      makeRecord({ kind: undefined, poolId: 'weponbox_1_0_1', poolName: '熔铸申领', charId: undefined, charName: undefined, weaponId: '', weaponName: '', rarity: 0, seqId: 'g5' }),
    ];
    for (const g of gifts) {
      expect(isDraw(g)).toBe(false);
    }
    expect(getGiftFallbackKey(gifts[0])).toBe('history.giftIntelBook');
    expect(getGiftFallbackKey(gifts[1])).toBe('history.giftOperatorToken');
    expect(getGiftFallbackKey(gifts[2])).toBe('history.giftWeaponBox');
    expect(getGiftFallbackKey(gifts[3])).toBe('history.giftWeapon');
    expect(getGiftFallbackKey(gifts[4])).toBe('history.giftGeneric');

    const stats = calculatePoolStats([makeRecord({ seqId: 'd1' }), ...gifts]);
    expect(stats.total).toBe(1);
    expect(stats.sixStarCount).toBe(0);
  });
});

describe('endfieldStats spark & rush recruit', () => {
  it('computes limited spark and intel book tiers', () => {
    const items = Array.from({ length: 50 }, (_, i) =>
      makeRecord({ seqId: String(i + 1), gachaTs: String(1770000000000 + i) }),
    );
    const info = calculateSparkInfo(items, '莱万汀', 'special_1_0_1');
    expect(info.sparkCount).toBe(50);
    expect(info.targetLimit).toBe(120);
    expect(info.subKey).toBe('spark.intelBook');
  });

  it('computes rerun rush recruit tiers', () => {
    const items = Array.from({ length: 35 }, (_, i) =>
      makeRecord({ poolId: 'rerun_chr_yvonne', seqId: String(i + 1), gachaTs: String(1770000000000 + i) }),
    );
    const info = calculateSparkInfo(items, '伊冯', 'rerun_chr_yvonne');
    expect(info.subKey).toBe('spark.rushRecruit');
    expect(info.subParams).toEqual({ count: 35, tier: 60 });
  });
});

describe('endfieldStats curves, off-rate, UP hit records, luck eval', () => {
  it('evaluates off-rate, UP hit records, distribution, cumulative curve, and luck ratings', () => {
    const poolConfig = { '熔火灼痕': '莱万汀' };
    const records: GachaRecord[] = [];
    let ts = 1770000000000;
    // 3 drops at pity 20 (UP), 20 (OFF), 20 (UP) -> avgPity 20 (emp luck!)
    for (let drop = 0; drop < 3; drop++) {
      for (let i = 0; i < 19; i++) {
        records.push(makeRecord({ seqId: String(drop * 20 + i + 1), gachaTs: String(ts++) }));
      }
      records.push(
        makeRecord({
          rarity: 6,
          charName: drop === 1 ? '洁尔佩塔' : '莱万汀',
          seqId: String(drop * 20 + 20),
          gachaTs: String(ts++),
        }),
      );
    }

    expect(calculateOffRate(records, poolConfig)).toEqual({
      sixStarCount: 3,
      upCount: 2,
      offCount: 1,
      offRate: '33.3',
    });

    const upStats = calculateUpStats(records, poolConfig);
    expect(upStats).toEqual({ upCount: 2, sixStarCount: 3 });

    const hitRows = calculateUpHitRecords(records, poolConfig);
    expect(hitRows).toHaveLength(1);
    expect(hitRows[0].pulls).toBe(60);
    expect(hitRows[0].avgPity).toBe(20);
    expect(hitRows[0].deepest).toBe(20);

    const dist = calculatePityDistribution(records, poolConfig);
    expect(dist.counts[1]).toBe(3); // 11-20 bucket
    expect(dist.upCounts[1]).toBe(2);
    expect(dist.offCounts[1]).toBe(1);

    const drought = calculateMaxDrought(records);
    expect(drought.maxDrought).toBe(19);
    expect(drought.currentDrought).toBe(0);

    const curve = calculateCumulativeCurve(records);
    expect(curve.main).toEqual([
      { pull: 0, six: 0 },
      { pull: 20, six: 1 },
      { pull: 40, six: 2 },
      { pull: 60, six: 3 },
    ]);

    expect(calculateLuckLevel(20, 3, false)).toBe('stats.luckEmp');
    expect(calculateLuckLevel(20, 2, false)).toBeNull();
    expect(calculateUpLevel(3, 3, false)).toBe('stats.luckEmp');
  });

  it('aggregates weapon claims by gachaTs and builds expected curve', () => {
    const items: GachaRecord[] = [];
    for (let i = 0; i < 10; i++) {
      items.push(
        makeRecord({
          poolId: 'weponbox_1_0_1',
          poolName: '熔铸申领',
          weaponId: 'wpn_sword_0006',
          weaponName: '熔铸火焰',
          charId: undefined,
          charName: undefined,
          rarity: i === 9 ? 6 : 4,
          gachaTs: '1770000010000',
          seqId: String(i + 1),
        }),
      );
    }
    const weaponCurve = calculateWeaponClaimCurves(items);
    expect(weaponCurve.claimCount).toBe(1);
    expect(weaponCurve.sixStarCount).toBe(1);
    expect(weaponCurve.points[1]).toEqual({
      claim: 1,
      six: 1,
      poolName: '熔铸申领',
      sixThisClaim: 1,
    });

    const expected = calculateExpectedCurve(80, false);
    expect(expected).toHaveLength(81);
    expect(expected[80].expect).toBeGreaterThan(1.2);
  });
});
