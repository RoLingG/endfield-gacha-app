import zh from '@/locales/zh.json';

type LocaleDict = Record<string, string>;

const locales: Record<string, LocaleDict> = {
  zh,
};

let currentLang = 'zh';

export function setLocale(lang: string): void {
  if (locales[lang]) {
    currentLang = lang;
  }
}

export function getLocale(): string {
  return currentLang;
}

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
