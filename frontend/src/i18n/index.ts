import zh from '@/locales/zh.json';

type LocaleDict = Record<string, string>;

const locales: Record<string, LocaleDict> = {
  zh,
};

let currentLang = 'zh';

/** 切换当前界面语言（仅接受已注册的语言包） */
export function setLocale(lang: string): void {
  if (locales[lang]) {
    currentLang = lang;
  }
}

/** 获取当前生效的语言标识 */
export function getLocale(): string {
  return currentLang;
}

/** 按文案 key 查询多语言文本，并支持 `{param}` 占位符插值；缺失 key 时原样回退 */
export function t(key: string, params?: Record<string, string | number>): string {
  const dict = locales[currentLang] || zh;
  let str = dict[key] ?? key;
  if (params) {
    for (const [k, v] of Object.entries(params)) {
      str = str.replaceAll(`{${k}}`, String(v));
    }
  }
  return str;
}
