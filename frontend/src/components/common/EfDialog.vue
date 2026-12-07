<script setup lang="ts">
import { useAppStore } from '@/stores/app';

const appStore = useAppStore();

function onBackdropClick(): void {
  appStore.closeDialog(false);
}
</script>

<template>
  <Teleport to="body">
    <div
      v-if="appStore.activeDialog"
      class="ef-dialog-backdrop"
      @click.self="onBackdropClick"
    >
      <div class="ef-dialog-panel" role="dialog" aria-modal="true">
        <div class="corner-top-left"></div>
        <div class="corner-bottom-right"></div>
        <div class="ef-dialog-headline">
          {{ appStore.activeDialog.headline }}
        </div>
        <div class="ef-dialog-desc">
          {{ appStore.activeDialog.description }}
        </div>
        <div class="ef-dialog-actions">
          <button
            type="button"
            class="ef-dialog-btn ef-dialog-btn--cancel"
            @click="appStore.closeDialog(false)"
          >
            {{ appStore.activeDialog.cancelText }}
          </button>
          <button
            type="button"
            class="ef-dialog-btn"
            :class="
              appStore.activeDialog.danger
                ? 'ef-dialog-btn--danger'
                : 'ef-dialog-btn--confirm'
            "
            @click="appStore.closeDialog(true)"
          >
            {{ appStore.activeDialog.confirmText }}
          </button>
        </div>
      </div>
    </div>
  </Teleport>
</template>
