<script setup lang="ts">
// 预留多游戏切换插槽（供后续接入明日方舟视图），当前仅启用终末地时保持隐藏
defineProps<{
  visible?: boolean;
}>();
</script>

<template>
  <div v-if="visible" class="game-switcher-slot"></div>
</template>
