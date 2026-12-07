/// <reference types="vite/client" />

declare module '*.vue' {
  import type { DefineComponent } from 'vue';
  const component: DefineComponent<Record<string, unknown>, Record<string, unknown>, unknown>;
  export default component;
}

interface Window {
  runtime?: {
    EventsOn?: (eventName: string, callback: (...data: unknown[]) => void) => () => void;
    EventsOff?: (eventName: string, ...additionalEventNames: string[]) => void;
    BrowserOpenURL?: (url: string) => void;
  };
  onThemeChanged?: (theme: 'night' | 'day') => void;
}
