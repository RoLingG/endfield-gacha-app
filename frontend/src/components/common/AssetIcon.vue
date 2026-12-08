<script setup lang="ts">
import { ref, watch, computed } from 'vue';

const props = withDefaults(
  defineProps<{
    src?: string;
    name?: string;
    rarity?: number;
    size?: number;
    variant?: 'default' | 'gift-item';
  }>(),
  {
    src: '',
    name: '',
    rarity: 0,
    size: 28,
    variant: 'default',
  },
);

const loadFailed = ref(false);

watch(
  () => props.src,
  () => {
    loadFailed.value = false;
  },
);

const variantClasses = computed(() => {
  const classes: string[] = [];
  if (props.variant === 'gift-item') {
    classes.push('asset-icon--gift-item');
  }
  if (props.rarity === 6) classes.push('asset-icon--r6');
  else if (props.rarity === 5) classes.push('asset-icon--r5');
  else if (props.rarity === 4) classes.push('asset-icon--r4');
  return classes;
});

const initial = computed(() => {
  const trimmed = (props.name || '?').trim();
  return trimmed ? trimmed.charAt(0).toUpperCase() : '?';
});

const boxStyle = computed(() => ({
  width: `${props.size}px`,
  height: `${props.size}px`,
  minWidth: `${props.size}px`,
}));

const fallbackFontStyle = computed(() => ({
  fontSize: `${Math.max(10, Math.round(props.size * 0.44))}px`,
}));
</script>

<template>
  <span class="asset-icon" :class="variantClasses" :style="boxStyle">
    <img
      v-if="src && !loadFailed"
      class="asset-icon__img"
      :src="src"
      :alt="name"
      loading="lazy"
      decoding="async"
      @error="loadFailed = true"
    />
    <span v-else class="asset-icon__fallback" :style="fallbackFontStyle">
      {{ initial }}
    </span>
  </span>
</template>
