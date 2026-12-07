<script setup lang="ts">
import { useAppStore } from '@/stores/app';
import { APP_VERSION_DISPLAY } from '@/utils/constants';

const appStore = useAppStore();
</script>

<template>
  <div
    v-if="appStore.loadingPhase !== 'hidden'"
    class="loading-overlay"
    :class="{
      show: appStore.loadingPhase === 'shown' || appStore.loadingPhase === 'exiting',
      exiting: appStore.loadingPhase === 'exiting',
    }"
  >
    <div class="loading-grid-bg"></div>
    <div class="loading-content">
      <div class="logo-wrapper">
        <div class="logo-ring"></div>
        <div class="logo-brackets"></div>
        <div class="loading-logo"></div>
        <div class="scan-line"></div>
      </div>
      <div class="text-wrapper">
        <div class="loading-text">{{ appStore.loadingMainText }}</div>
        <div class="loading-subtext">{{ appStore.loadingSubText }}</div>
      </div>
      <div class="tech-progress-track">
        <div class="tech-progress-bar"></div>
      </div>
      <div class="tech-stat-row">
        <span>MEM: <span class="ls-val-primary">ALLOCATING</span></span>
        <span>NET: <span class="ls-val-accent">CONNECTED</span></span>
        <span>VER: <span class="ls-val-muted">{{ APP_VERSION_DISPLAY }}</span></span>
      </div>
    </div>
  </div>
</template>
