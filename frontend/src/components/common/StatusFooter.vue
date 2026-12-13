<script setup lang="ts">
import { computed } from 'vue';
import { useAppStore } from '@/stores/app';
import { useEndFieldStore } from '@/stores/endfield';
import { useMetadataStore } from '@/stores/metadata';
import { formatUidDisplay } from '@/utils/cardRenderer';

const appStore = useAppStore();
const efStore = useEndFieldStore();
const metaStore = useMetadataStore();

const statusLabel = computed(() => {
  if (appStore.isFetching) return 'SYNCING';
  if (appStore.appLoaded) return 'ONLINE';
  return 'STANDBY';
});

const isStatusActive = computed(() => appStore.isFetching || appStore.appLoaded);

const serverLabel = computed(() => {
  if (!appStore.appLoaded) return 'STANDBY';
  if (efStore.tempExportData) return 'TEMP_JSON';
  const raw = (efStore.currentServerType || '').toLowerCase();
  if (raw === 'official' || raw === '官服') return 'OFFICIAL';
  if (raw === 'bilibili' || raw === 'b服') return 'BILIBILI';
  return efStore.currentServerType ? efStore.currentServerType.toUpperCase() : 'LOCAL';
});

const uidLabel = computed(() => {
  if (!appStore.appLoaded || !efStore.currentUid) return '';
  return formatUidDisplay(efStore.currentUid, 'masked').replace(/^UID\s+/, '');
});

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
      STATUS:
      <span
        class="footer-status-val"
        :class="{ 'footer-status-val--standby': !isStatusActive }"
      >
        {{ statusLabel }}
      </span>
    </div>
    <div class="footer-block">SERVER: {{ serverLabel }}</div>
    <div v-if="uidLabel" class="footer-block">UID: {{ uidLabel }}</div>
    <div v-if="metaLabel" class="footer-block">{{ metaLabel }}</div>
    <div class="footer-block footer-block--right">
      © HYPERGRYPH // ENDFIELD TERMINAL UI
    </div>
  </footer>
</template>
