import { onMounted, onBeforeUnmount } from 'vue';

/** 全局键盘快捷键回调集合 */
export interface KeyboardHandlers {
  onReload: () => void;
  onCycleTab: () => void;
  onPrevPage: () => void;
  onNextPage: () => void;
  onEscape: () => void;
  isAppLoaded: () => boolean;
  isModalOpen?: () => boolean;
}

/**
 * 注册应用级键盘快捷键监听，自动忽略表单输入控件内的按键。
 * 支持 `Ctrl+R` 重载、`Escape` 关闭弹窗或菜单，以及主界面无弹窗时的 `Tab` 切页与方向键翻页。
 */
export function useKeyboard(handlers: KeyboardHandlers): void {
  function onKeydown(e: KeyboardEvent): void {
    if (e.key === 'Escape') {
      if (e.defaultPrevented) return;
      handlers.onEscape();
      return;
    }

    const target = e.target as HTMLElement | null;
    const tag = target?.tagName;
    if (tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT') return;

    if (e.ctrlKey && e.key === 'r') {
      e.preventDefault();
      handlers.onReload();
      return;
    }

    if (!handlers.isAppLoaded()) return;
    if (handlers.isModalOpen?.()) return;

    if (e.key === 'Tab') {
      e.preventDefault();
      handlers.onCycleTab();
      return;
    }

    if (e.key === 'ArrowLeft') {
      e.preventDefault();
      handlers.onPrevPage();
      return;
    }

    if (e.key === 'ArrowRight') {
      e.preventDefault();
      handlers.onNextPage();
      return;
    }
  }

  onMounted(() => {
    document.addEventListener('keydown', onKeydown);
  });

  onBeforeUnmount(() => {
    document.removeEventListener('keydown', onKeydown);
  });
}
