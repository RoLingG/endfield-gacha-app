import { defineStore } from 'pinia';
import { ref } from 'vue';
import Chart from 'chart.js/auto';
import type {
  GameId,
  ThemeMode,
  SnackbarItem,
  SnackbarType,
  SnackbarAction,
  DialogRequest,
} from '@/types/game';
import {
  SNACKBAR_AUTO_CLOSE,
  THEME_STORAGE_KEY,
  UPDATE_SNACKBAR_DELAY,
} from '@/utils/constants';
import { wailsApi } from '@/services/wails';
import { t } from '@/i18n';

export type LoadingPhase = 'hidden' | 'entering' | 'shown' | 'exiting';

const THEME_CONFIGS: Record<
  ThemeMode,
  {
    vars: Record<string, string>;
    chartTextColor: string;
    chartFontFamily: string;
    chartBorderColor: string;
  }
> = {
  day: {
    vars: {
      '--ef-accent': '#d9b500',
      '--ef-text-strong': '#1f1f1f',
      '--ef-text-muted': '#777',
      '--ef-divider': '#cfcfc7',
      '--ef-empty': '#777',
    },
    chartTextColor: '#1f1f1f',
    chartFontFamily: "'Consolas', 'Monaco', monospace",
    chartBorderColor: '#333333',
  },
  night: {
    vars: {
      '--ef-accent': '#fffa00',
      '--ef-text-strong': '#cccccc',
      '--ef-text-muted': '#666',
      '--ef-divider': '#333',
      '--ef-empty': '#444',
    },
    chartTextColor: '#ffffff',
    chartFontFamily: "'Consolas', 'Monaco', monospace",
    chartBorderColor: '#333333',
  },
};

let snackbarIdSeq = 0;
let loadingSeq = 0;

export const useAppStore = defineStore('app', () => {
  // Multi-game state (Phase 2 reserves 'arknights')
  const activeGame = ref<GameId>('endfield');
  const theme = ref<ThemeMode>('night');
  const themeVersion = ref(0);
  const isMaximized = ref(false);

  // Loading & Fetching state
  const isFetching = ref(false);
  const loadingPhase = ref<LoadingPhase>('hidden');
  const loadingMainText = ref('SYSTEM SYNCHRONIZING...');
  const loadingSubText = ref('ACCESSING HG_WEBVIEW_LOG // SECURE');

  // App loaded (main view vs auth card)
  const appLoaded = ref(false);

  // Snackbars & Dialog
  const snackbars = ref<SnackbarItem[]>([]);
  const activeDialog = ref<DialogRequest | null>(null);

  function setGame(game: GameId): void {
    activeGame.value = game;
    document.body.setAttribute('data-game', game);
  }

  function applyTheme(next: ThemeMode): void {
    theme.value = next;
    const cfg = THEME_CONFIGS[next] || THEME_CONFIGS.night;
    const body = document.body;
    const rootStyle = document.documentElement.style;

    if (next === 'day') {
      body.classList.add('theme-day');
    } else {
      body.classList.remove('theme-day');
    }

    for (const [k, v] of Object.entries(cfg.vars)) {
      rootStyle.setProperty(k, v);
    }

    Chart.defaults.color = cfg.chartTextColor;
    Chart.defaults.borderColor = cfg.chartBorderColor;
    Chart.defaults.font.family = cfg.chartFontFamily;

    themeVersion.value++;
  }

  function initTheme(): void {
    const saved = (localStorage.getItem(THEME_STORAGE_KEY) as ThemeMode | null) || 'night';
    applyTheme(saved === 'day' ? 'day' : 'night');
  }

  function toggleTheme(): void {
    const next: ThemeMode = theme.value === 'day' ? 'night' : 'day';
    localStorage.setItem(THEME_STORAGE_KEY, next);
    const doc = document as Document & {
      startViewTransition?: (cb: () => void) => {
        ready?: Promise<void>;
        finished?: Promise<void>;
      };
    };
    if (typeof doc.startViewTransition === 'function') {
      const vt = doc.startViewTransition(() => {
        applyTheme(next);
      });
      vt?.ready?.catch(() => {});
      vt?.finished?.catch(() => {});
    } else {
      applyTheme(next);
    }
    if (typeof window.onThemeChanged === 'function') {
      window.onThemeChanged(next);
    }
  }

  function showSnackbar(options: {
    message: string;
    type?: SnackbarType;
    autoCloseDelay?: number;
    closeable?: boolean;
    action?: SnackbarAction;
  }): number {
    const id = ++snackbarIdSeq;
    const item: SnackbarItem = {
      id,
      message: options.message,
      type: options.type ?? 'info',
      closeable: options.closeable ?? false,
      leaving: false,
      action: options.action,
    };
    snackbars.value.push(item);

    const delay = options.autoCloseDelay ?? SNACKBAR_AUTO_CLOSE;
    window.setTimeout(() => {
      dismissSnackbar(id);
    }, delay);

    return id;
  }

  function dismissSnackbar(id: number): void {
    const item = snackbars.value.find((s) => s.id === id);
    if (!item || item.leaving) return;
    item.leaving = true;
    window.setTimeout(() => {
      snackbars.value = snackbars.value.filter((s) => s.id !== id);
    }, 520);
  }

  function confirmDialog(options: {
    headline: string;
    description: string;
    cancelText?: string;
    confirmText?: string;
    danger?: boolean;
  }): Promise<boolean> {
    return new Promise((resolve) => {
      activeDialog.value = {
        headline: options.headline,
        description: options.description,
        cancelText: options.cancelText ?? t('dialog.cancel'),
        confirmText: options.confirmText ?? t('dialog.confirm'),
        danger: options.danger ?? false,
        resolve,
      };
    });
  }

  function closeDialog(confirmed: boolean): void {
    const dlg = activeDialog.value;
    activeDialog.value = null;
    if (dlg) {
      dlg.resolve(confirmed);
    }
  }

  function showLoading(mainText: string, subText: string): void {
    const seq = ++loadingSeq;
    loadingMainText.value = mainText;
    loadingSubText.value = subText;
    loadingPhase.value = 'entering';
    requestAnimationFrame(() => {
      requestAnimationFrame(() => {
        if (seq !== loadingSeq) return;
        if (loadingPhase.value === 'entering') {
          loadingPhase.value = 'shown';
        }
      });
    });
  }

  function updateLoadingText(mainText?: string, subText?: string): void {
    if (mainText !== undefined) loadingMainText.value = mainText;
    if (subText !== undefined) loadingSubText.value = subText;
  }

  async function finishLoadingToApp(): Promise<void> {
    const seq = ++loadingSeq;
    loadingPhase.value = 'exiting';
    // Stage 1 (0..400ms): progress track collapses
    // Stage 2 (400..800ms): logo & text exit
    await new Promise((r) => setTimeout(r, 780));
    if (seq !== loadingSeq) return;
    // Mount main view underneath right as the curtain lifts (800..1400ms)
    appLoaded.value = true;
    await new Promise((r) => setTimeout(r, 650));
    if (seq !== loadingSeq) return;
    // Curtain is 100% off-screen at translateY(-100%); unmount cleanly with zero slide-back
    loadingPhase.value = 'hidden';
  }

  function hideLoadingImmediate(): void {
    loadingSeq++;
    loadingPhase.value = 'hidden';
  }

  async function checkAppUpdate(silent: boolean): Promise<void> {
    try {
      const info = await wailsApi.checkUpdate();
      if (!info?.latestVersion) {
        if (!silent) {
          showSnackbar({
            message: t('update.checkFailed'),
            type: 'warning',
            closeable: true,
          });
        }
        return;
      }
      if (info.hasUpdate) {
        showSnackbar({
          message: t('update.available', { latest: info.latestVersion }),
          type: 'info',
          autoCloseDelay: UPDATE_SNACKBAR_DELAY,
          closeable: true,
          action: {
            label: t('update.gotoDownload'),
            onClick: () => wailsApi.openExternalUrl(info.releaseUrl),
          },
        });
      } else if (!silent) {
        showSnackbar({
          message: t('update.upToDate', { current: info.currentVersion }),
          type: 'success',
        });
      }
    } catch (err) {
      console.warn('Update check failed:', err);
      if (!silent) {
        showSnackbar({
          message: t('update.checkFailed'),
          type: 'warning',
          closeable: true,
        });
      }
    }
  }

  return {
    activeGame,
    theme,
    themeVersion,
    isMaximized,
    isFetching,
    loadingPhase,
    loadingMainText,
    loadingSubText,
    appLoaded,
    snackbars,
    activeDialog,
    setGame,
    applyTheme,
    initTheme,
    toggleTheme,
    showSnackbar,
    dismissSnackbar,
    confirmDialog,
    closeDialog,
    showLoading,
    updateLoadingText,
    finishLoadingToApp,
    hideLoadingImmediate,
    checkAppUpdate,
  };
});
