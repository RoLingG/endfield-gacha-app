/** 支持的游戏标识（预留 `arknights` 供后续扩展） */
export type GameId = 'endfield' | 'arknights';

/** 界面配色主题模式 */
export type ThemeMode = 'night' | 'day';

/** 全局消息提示语义类型 */
export type SnackbarType = 'info' | 'success' | 'warning' | 'error';

/** Snackbar 附带的可交互操作按钮 */
export interface SnackbarAction {
  label: string;
  onClick: () => void;
}

/** 单条 Snackbar 队列项状态 */
export interface SnackbarItem {
  id: number;
  message: string;
  type: SnackbarType;
  closeable: boolean;
  leaving: boolean;
  action?: SnackbarAction;
}

/** 全局确认弹窗请求参数及 Promise 回调 */
export interface DialogRequest {
  headline: string;
  description: string;
  cancelText: string;
  confirmText: string;
  danger?: boolean;
  resolve: (confirmed: boolean) => void;
}
