<script setup lang="ts">
import { ref, nextTick } from 'vue';

const props = withDefaults(
  defineProps<{
    head: string;
    rows?: [string, string][];
    descHtml?: string;
    align?: 'left' | 'right';
  }>(),
  {
    rows: () => [],
    descHtml: '',
    align: 'left',
  },
);

const triggerRef = ref<HTMLElement | null>(null);
const popRef = ref<HTMLElement | null>(null);
const visible = ref(false);
const popStyle = ref<Record<string, string>>({});

/** 基于触发元素视口坐标计算浮层位置，并做左右边界防溢出与底部空间不足时的向上翻转 */
function updatePosition(): void {
  const trigger = triggerRef.value;
  const pop = popRef.value;
  if (!trigger || !pop) return;

  const rect = trigger.getBoundingClientRect();
  const popRect = pop.getBoundingClientRect();
  const margin = 10;

  let left = props.align === 'right' ? rect.right - popRect.width : rect.left;
  if (left + popRect.width > window.innerWidth - margin) {
    left = window.innerWidth - popRect.width - margin;
  }
  if (left < margin) left = margin;

  let top = rect.bottom + 8;
  if (top + popRect.height > window.innerHeight - margin) {
    const above = rect.top - popRect.height - 8;
    if (above >= margin) {
      top = above;
    } else {
      top = Math.max(margin, window.innerHeight - popRect.height - margin);
    }
  }

  popStyle.value = {
    left: `${Math.round(left)}px`,
    top: `${Math.round(top)}px`,
  };
}

async function onEnter(): Promise<void> {
  visible.value = true;
  await nextTick();
  updatePosition();
}

function onLeave(): void {
  visible.value = false;
}
</script>

<template>
  <span
    ref="triggerRef"
    class="cc-info-trigger"
    @mouseenter="onEnter"
    @mouseleave="onLeave"
  >
    <svg viewBox="0 0 16 16" aria-hidden="true">
      <rect x="7.2" y="3.6" width="1.6" height="5.6" rx="0.8" />
      <circle cx="8" cy="11.8" r="1" />
    </svg>
    <Teleport to="body">
      <div
        v-if="visible"
        ref="popRef"
        class="cc-info-pop-teleported"
        :style="popStyle"
      >
        <div class="cc-info-pop__head">{{ head }}</div>
        <div v-for="(row, idx) in rows" :key="idx" class="cc-info-pop__row">
          <span>{{ row[0] }}</span>
          <b>{{ row[1] }}</b>
        </div>
        <template v-if="descHtml">
          <div class="cc-info-pop__sep"></div>
          <div class="cc-info-pop__desc" v-html="descHtml"></div>
        </template>
      </div>
    </Teleport>
  </span>
</template>
