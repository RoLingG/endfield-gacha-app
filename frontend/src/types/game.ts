export type GameId = 'endfield' | 'arknights';

export type ThemeMode = 'night' | 'day';

export type SnackbarType = 'info' | 'success' | 'warning' | 'error';

export interface SnackbarAction {
  label: string;
  onClick: () => void;
}

export interface SnackbarItem {
  id: number;
  message: string;
  type: SnackbarType;
  closeable: boolean;
  leaving: boolean;
  action?: SnackbarAction;
}

export interface DialogRequest {
  headline: string;
  description: string;
  cancelText: string;
  confirmText: string;
  danger?: boolean;
  resolve: (confirmed: boolean) => void;
}
