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
import { CHART_FONT_FAMILY } from '@/utils/chartTheme';
import { wailsApi } from '@/services/wails';
import { t } from '@/i18n';

/** 全屏加载遮罩动画阶段 */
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
    chartFontFamily: CHART_FONT_FAMILY,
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
    chartFontFamily: CHART_FONT_FAMILY,
    chartBorderColor: '#333333',
  },
};

let snackbarIdSeq = 0;
let loadingSeq = 0;

/** 全局应用状态 Store：负责主题切换、加载遮罩状态机、消息队列、确认弹窗与版本更新检查 */
export const useAppStore = defineStore('app', () => {
  // 多游戏与全局界面状态（预留 'arknights' 供后续扩展）
  const activeGame = ref<GameId>('endfield');
  const theme = ref<ThemeMode>('night');
  const themeVersion = ref(0);
  const isMaximized = ref(false);

  // 数据抓取与全屏加载遮罩状态
  const isFetching = ref(false);
  const loadingPhase = ref<LoadingPhase>('hidden');
  const loadingMainText = ref('SYSTEM SYNCHRONIZING...');
  const loadingSubText = ref('ACCESSING HG_WEBVIEW_LOG // SECURE');

  // 主视图挂载标记（false 显示认证页，true 显示主分析视图）
  const appLoaded = ref(false);

  // 全局提示队列与浮层弹窗状态
  const snackbars = ref<SnackbarItem[]>([]);
  const activeDialog = ref<DialogRequest | null>(null);
  const exportCardOpen = ref(false);
  const archiveSwitcherOpen = ref(false);

  /** 切换当前游戏标识并同步到 `body[data-game]` 主题作用域 */
  function setGame(game: GameId): void {
    activeGame.value = game;
    document.body.setAttribute('data-game', game);
  }

  /** 应用指定主题，同步 CSS 变量、Chart.js 全局配色并递增 `themeVersion` 通知图表重绘 */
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

  /** 启动时从 `localStorage` 恢复用户主题偏好（缺省为 `'night'`） */
  function initTheme(): void {
    const saved = (localStorage.getItem(THEME_STORAGE_KEY) as ThemeMode | null) || 'night';
    applyTheme(saved === 'day' ? 'day' : 'night');
  }

  /**
   * 切换昼/夜主题并持久化偏好。
   * 优先通过 View Transition API 播放全屏渐变过渡，不支持时自动回退为直接切换，并忽略过渡中断异常。
   */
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

  /** 推入一条自动定时关闭的全局 Snackbar 提示，返回其唯一 ID */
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

  /** 触发指定 Snackbar 的退场动画，并在动画结束后从队列移除 */
  function dismissSnackbar(id: number): void {
    const item = snackbars.value.find((s) => s.id === id);
    if (!item || item.leaving) return;
    item.leaving = true;
    window.setTimeout(() => {
      snackbars.value = snackbars.value.filter((s) => s.id !== id);
    }, 520);
  }

  /** 弹出全局确认对话框并返回用户是否确认的 Promise */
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

  /** 关闭当前确认弹窗并向调用方派发确认结果 */
  function closeDialog(confirmed: boolean): void {
    const dlg = activeDialog.value;
    activeDialog.value = null;
    if (dlg) {
      dlg.resolve(confirmed);
    }
  }

  /** 打开寻访记录分享图预览弹窗 */
  function openExportCard(): void {
    exportCardOpen.value = true;
  }

  /** 关闭寻访记录分享图预览弹窗 */
  function closeExportCard(): void {
    exportCardOpen.value = false;
  }

  /** 打开本地存档切换弹窗 */
  function openArchiveSwitcher(): void {
    archiveSwitcherOpen.value = true;
  }

  /** 关闭本地存档切换弹窗 */
  function closeArchiveSwitcher(): void {
    archiveSwitcherOpen.value = false;
  }

  /** 显示全屏加载遮罩；通过双帧 rAF 触发入场过渡，并用 `loadingSeq` 守卫防止竞态 */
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

  /** 实时更新加载遮罩的主/副文案 */
  function updateLoadingText(mainText?: string, subText?: string): void {
    if (mainText !== undefined) loadingMainText.value = mainText;
    if (subText !== undefined) loadingSubText.value = subText;
  }

  /**
   * 播放加载遮罩退场序列并无缝切入主界面（配合 `loadingSeq` 防止中途被新操作打断后错乱）。
   * 时序与 CSS 退场动画对齐：0..400ms 进度条收起 → 400..800ms 徽标/文案淡出 → 800..1400ms 幕布上拉时挂载主界面，最后卸载遮罩。
   */
  async function finishLoadingToApp(): Promise<void> {
    const seq = ++loadingSeq;
    loadingPhase.value = 'exiting';
    await new Promise((r) => setTimeout(r, 780));
    if (seq !== loadingSeq) return;
    appLoaded.value = true;
    await new Promise((r) => setTimeout(r, 650));
    if (seq !== loadingSeq) return;
    loadingPhase.value = 'hidden';
  }

  /** 立即隐藏加载遮罩并使所有在途的加载/退场序列失效 */
  function hideLoadingImmediate(): void {
    loadingSeq++;
    loadingPhase.value = 'hidden';
  }

  /** 检查应用版本更新；`silent` 为 true 时仅在检测到新版本时弹出下载提示 */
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
    exportCardOpen,
    archiveSwitcherOpen,
    setGame,
    applyTheme,
    initTheme,
    toggleTheme,
    showSnackbar,
    dismissSnackbar,
    confirmDialog,
    closeDialog,
    openExportCard,
    closeExportCard,
    openArchiveSwitcher,
    closeArchiveSwitcher,
    showLoading,
    updateLoadingText,
    finishLoadingToApp,
    hideLoadingImmediate,
    checkAppUpdate,
  };
});
