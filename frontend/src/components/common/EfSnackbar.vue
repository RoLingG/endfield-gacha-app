<script setup lang="ts">
import { useAppStore } from '@/stores/app';
import type { SnackbarItem } from '@/types/game';

const appStore = useAppStore();

function onItemClick(item: SnackbarItem): void {
  if (item.closeable) {
    appStore.dismissSnackbar(item.id);
  }
}

function onActionClick(e: MouseEvent, item: SnackbarItem): void {
  e.stopPropagation();
  item.action?.onClick();
}
</script>

<template>
  <Teleport to="body">
    <div v-if="appStore.snackbars.length > 0" class="app-snackbar-stack">
      <div
        v-for="item in appStore.snackbars"
        :key="item.id"
        class="app-snackbar"
        :class="[
          `app-snackbar--${item.type}`,
          {
            'app-snackbar--out': item.leaving,
            'app-snackbar--with-action': !!item.action,
          },
        ]"
        :style="item.closeable ? { cursor: 'pointer' } : undefined"
        @click="onItemClick(item)"
      >
        <span>{{ item.message }}</span>
        <button
          v-if="item.action"
          type="button"
          class="app-snackbar__action"
          @click="onActionClick($event, item)"
        >
          {{ item.action.label }}
        </button>
      </div>
    </div>
  </Teleport>
</template>
