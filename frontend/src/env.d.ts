/// <reference types="vite/client" />

/** 应用版本号（构建期由 Vite 从根目录 wails.json 的 info.productVersion 注入） */
declare const __APP_VERSION__: string;

declare module '*.vue' {
  import type { DefineComponent } from 'vue';
  const component: DefineComponent<Record<string, unknown>, Record<string, unknown>, unknown>;
  export default component;
}

/** Wails 运行时注入对象与主题切换全局钩子类型声明 */
interface Window {
  runtime?: {
    EventsOn?: (eventName: string, callback: (...data: unknown[]) => void) => () => void;
    EventsOff?: (eventName: string, ...additionalEventNames: string[]) => void;
    BrowserOpenURL?: (url: string) => void;
  };
  onThemeChanged?: (theme: 'night' | 'day') => void;
}
