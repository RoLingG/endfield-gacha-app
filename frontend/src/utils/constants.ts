// ---- 游戏机制与货币换算常量 ----
export const JADE_PER_PULL = 500;           // 1 抽 = 500 嵌晶玉
export const JADE_PER_STONE = 75;           // 1 衍质原石 = 75 嵌晶玉
export const WEAPON_QUOTA_PER_TEN = 1980;   // 10 连武器 = 1980 武库配额
export const WEAPON_QUOTA_6STAR = 2000;     // 角色池 6★ → 2000 武库配额
export const WEAPON_QUOTA_5STAR = 200;      // 角色池 5★ → 200 武库配额
export const WEAPON_QUOTA_4STAR = 20;       // 角色池 4★ → 20 武库配额
export const SPARK_TIER1 = 120;             // 大保底第一阶段阈值
export const SPARK_TIER2 = 240;             // 大保底第二阶段阈值
export const INTEL_BOOK_TIER = 60;          // 特许寻访的寻访情报书触发抽数
export const RUSH_RECRUIT_TIERS = [30, 60, 90] as const; // 重构寻访的加急招募三档触发抽数
export const RUSH_RECRUIT_MAX = 90;         // 加急招募仅生效 1 次，90 抽后无下一档

// ---- 角色池概率模型（官方规则）----
export const PITY_BOOST_START = 65;         // 软保底概率提升起始抽数
export const CHAR_BASE_RATE = 0.8;          // 角色池 6★ 基础概率（%）
export const CHAR_HARD_PITY = 80;           // 角色池 6★ 硬保底上限

// ---- 模型 A：角色池出货速度（单次出货间隔分布）----
export const CHAR_PITY_MU = 53.90;          // 角色池理论平均出货抽数
export const CHAR_PITY_SIGMA = 23.04;       // 角色池单次出货间隔标准差

// ---- 模型 A：武器池出货速度 ----
export const WEAPON_PITY_MU = 24.0;         // 武器池理论平均出货件数（= 2.40 次申领）
export const WEAPON_PITY_SIGMA = 12.2;      // 武器池单次出货间隔标准差（= 1.22 次申领）

// ---- 武器池建模参数 ----
export const WEAPON_BASE_RATE = 4.0;        // 武器池 6★ 单件基础概率（%）
export const WEAPON_PULLS_PER_CLAIM = 10;   // 每次申领获得件数
export const WEAPON_CLAIM_HARD_PITY = 4;    // 连续 3 次申领未出则第 4 次必出（= 40 件）

// ---- 模型 B：UP 命中（出 6★ 时命中 UP 的条件占比）----
export const CHAR_UP_RATE = 0.5;            // 角色池出 6★ 时 UP 占比
export const WEAPON_UP_RATE = 0.25;         // 武器池出 6★ 时 UP 占比

// ---- UI 与本地存储常量 ----
export const SNACKBAR_AUTO_CLOSE = 4500;    // Snackbar 自动关闭延迟（ms）
export const UPDATE_CHECK_DELAY = 3000;     // 启动后延迟检测新版本（ms）
export const UPDATE_SNACKBAR_DELAY = 15000; // 更新提示停留时长（ms）
export const HISTORY_PAGE_SIZE = 10;
export const THEME_STORAGE_KEY = 'ef-theme';
export const LAST_ARCHIVE_STORAGE_KEY = 'ef-last-archive';
export const APP_VERSION_DISPLAY = __APP_VERSION__; // 取自 wails.json 的 info.productVersion

/** 兜底角色卡池 UP 映射表（后端配置加载失败时使用） */
export const FALLBACK_CHAR_POOL_CONFIG: Record<string, string> = {
  '熔火灼痕': '莱万汀',
  '轻飘飘的信使': '洁尔佩塔',
  '热烈色彩': '伊冯',
  '河流的女儿': '汤汤',
  '狼珀': '洛茜',
  '春雷动，万物生': '庄方宜',
  '拳出无悔': '弭弗',
  '逐罪者': '卡缪',
  '临渊望北': '诀',
  '晨星于此闪耀': '梨诺',
  '冬猎': '提弗洛斯',
  '绚丽异彩': '伊冯',
};

/** 兜底武器卡池 UP 映射表（后端配置加载失败时使用） */
export const FALLBACK_WEAPON_POOL_CONFIG: Record<string, string> = {
  '坚冰申领': '赫拉芬格',
  '星声申领': '沧溟星梦',
  '远途申领': '不知归',
  '崇山申领': '负山',
  '雷鸣申领': '大雷斑',
  '熔铸申领': '熔铸火焰',
  '迅行申领': '使命必达',
  '绘涂申领': '艺术暴君',
  '新芽申领': '落草',
  '绯珀申领': '狼之绯',
  '行舟申领': '孤舟',
  '绛结申领': '赤缨',
  '染赤申领': '镀红祝福',
  '军列申领': '四二式·肃阵',
  '明曜申领': '曜夜的首演',
  '幽寒申领': '寒夜幽影',
  '点绘申领': '艺术暴君',
};

/** 兜底角色卡池时间顺序（从旧到新，用于跨池保底继承与排序） */
export const FALLBACK_POOL_ORDER: string[] = [
  '熔火灼痕',
  '轻飘飘的信使',
  '热烈色彩',
  '河流的女儿',
  '狼珀',
  '春雷动，万物生',
  '拳出无悔',
  '逐罪者',
  '临渊望北',
  '晨星于此闪耀',
  '冬猎',
  '绚丽异彩',
];
