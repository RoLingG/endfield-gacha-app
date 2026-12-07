<script setup lang="ts">
// Reserved multi-game switcher slot for Phase 2 (Arknights merge).
// Currently hidden while only Endfield is enabled.
defineProps<{
  visible?: boolean;
}>();
</script>

<template>
  <div v-if="visible" class="game-switcher-slot"></div>
</template>
