import { onMounted, onBeforeUnmount } from 'vue';

export interface KeyboardHandlers {
  onReload: () => void;
  onCycleTab: () => void;
  onPrevPage: () => void;
  onNextPage: () => void;
  onEscape: () => void;
  isAppLoaded: () => boolean;
}

export function useKeyboard(handlers: KeyboardHandlers): void {
  function onKeydown(e: KeyboardEvent): void {
    const target = e.target as HTMLElement | null;
    const tag = target?.tagName;
    if (tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT') return;

    if (e.ctrlKey && e.key === 'r') {
      e.preventDefault();
      handlers.onReload();
      return;
    }

    if (e.key === 'Escape') {
      handlers.onEscape();
      return;
    }

    if (!handlers.isAppLoaded()) return;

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
