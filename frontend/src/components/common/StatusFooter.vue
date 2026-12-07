<script setup lang="ts">
import { computed } from 'vue';
import { useMetadataStore } from '@/stores/metadata';

const metaStore = useMetadataStore();

const metaLabel = computed(() => {
  const ver = metaStore.status?.packageVersion;
  if (!ver) return '';
  const src = metaStore.status?.source === 'local' ? 'LOCAL' : 'BUNDLED';
  return `META: ${src} (${ver})`;
});
</script>

<template>
  <footer class="system-footer">
    <div class="footer-block">
      STATUS: <span style="color: var(--ef-yellow)">ONLINE</span>
    </div>
    <div class="footer-block">SERVER: ENDFIELD_CN_01</div>
    <div v-if="metaLabel" class="footer-block">{{ metaLabel }}</div>
    <div class="footer-block" style="flex: 1; text-align: right">
      © HYPERGRYPH // ENDFIELD TERMINAL UI
    </div>
  </footer>
</template>
