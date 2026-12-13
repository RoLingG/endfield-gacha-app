<script setup lang="ts">
import { ref, watch } from 'vue';
import type { LocalArchive } from '@/types/endfield';
import { useAppStore } from '@/stores/app';
import { useEndFieldStore } from '@/stores/endfield';
import { wailsApi } from '@/services/wails';
import { SNACKBAR_AUTO_CLOSE } from '@/utils/constants';
import { t } from '@/i18n';

const appStore = useAppStore();
const efStore = useEndFieldStore();

const archives = ref<LocalArchive[]>([]);
const isLoading = ref(false);
const loadError = ref('');
const switchingKey = ref('');

// 递增序号守卫，防止弹窗反复开关时旧的扫描结果覆盖新列表
let loadSeq = 0;

function formatArchiveTime(ts: string): string {
  return ts.length > 10 ? ts.replace('_', ' ') : ts;
}

function resolveServerLabel(server: string): string {
  const raw = server.toLowerCase();
  if (raw === 'official' || raw === '官服') return 'OFFICIAL';
  if (raw === 'bilibili' || raw === 'b服') return 'BILIBILI';
  return server.toUpperCase();
}

function isOfficialServer(server: string): boolean {
  const raw = server.toLowerCase();
  return raw === 'official' || raw === '官服';
}

function isCurrentArchive(uid: string, server: string): boolean {
  return (
    !efStore.tempExportData &&
    efStore.currentUid === uid &&
    efStore.currentServerType === server
  );
}

/** 扫描本地数据目录并刷新可切换的存档列表 */
async function loadArchives(): Promise<void> {
  const seq = ++loadSeq;
  isLoading.value = true;
  loadError.value = '';
  try {
    const list = await wailsApi.checkLocalFiles();
    if (seq !== loadSeq) return;
    archives.value = Array.isArray(list) ? list : [];
  } catch (err) {
    if (seq !== loadSeq) return;
    console.error('Failed to scan local archives:', err);
    archives.value = [];
    loadError.value = t('archives.loadFailed');
  } finally {
    if (seq === loadSeq) {
      isLoading.value = false;
    }
  }
}

watch(
  () => appStore.archiveSwitcherOpen,
  (open) => {
    if (!open) {
      loadSeq++;
      switchingKey.value = '';
      return;
    }
    void loadArchives();
  },
);

async function handleSwitch(uid: string, server: string): Promise<void> {
  if (switchingKey.value || isCurrentArchive(uid, server)) return;
  switchingKey.value = `${uid}_${server}`;
  try {
    await efStore.switchLocalArchive(server, uid);
    appStore.closeArchiveSwitcher();
    appStore.showSnackbar({
      message: t('snackbar.archiveSwitched', {
        uid,
        server: resolveServerLabel(server),
      }),
      type: 'success',
    });
  } catch (err) {
    console.error('Failed to switch local archive:', err);
    appStore.showSnackbar({
      message: t('snackbar.archiveSwitchFailed') + String(err),
      type: 'error',
      autoCloseDelay: SNACKBAR_AUTO_CLOSE,
    });
  } finally {
    switchingKey.value = '';
  }
}
</script>

<template>
  <Teleport to="body">
    <div
      v-if="appStore.archiveSwitcherOpen"
      class="archive-switcher-backdrop"
      @click.self="appStore.closeArchiveSwitcher()"
    >
      <div class="archive-switcher-modal" role="dialog" aria-modal="true">
        <div class="corner-top-left"></div>
        <div class="corner-bottom-right"></div>

        <div class="archive-switcher-header">
          <span class="archive-switcher-title">{{ t('archives.title') }}</span>
          <button
            type="button"
            class="export-card-close"
            @click="appStore.closeArchiveSwitcher()"
          >
            ×
          </button>
        </div>

        <div class="archive-switcher-body">
          <div v-if="isLoading" class="archive-switcher-status">
            {{ t('archives.loading') }}
          </div>
          <div v-else-if="loadError" class="archive-switcher-status">
            {{ loadError }}
          </div>
          <div v-else-if="archives.length === 0" class="archive-switcher-status">
            {{ t('archives.empty') }}
          </div>
          <div v-else class="archive-switcher-list">
            <template v-for="arc in archives" :key="`${arc.uid}_${arc.timestamp}`">
              <button
                v-for="server in arc.servers"
                :key="`${arc.uid}_${arc.timestamp}_${server}`"
                type="button"
                class="archive-switcher-item"
                :class="{ 'is-current': isCurrentArchive(arc.uid, server) }"
                :disabled="Boolean(switchingKey) || isCurrentArchive(arc.uid, server)"
                @click="handleSwitch(arc.uid, server)"
              >
                <span class="archive-switcher-info">
                  <span class="archive-switcher-uid">UID: {{ arc.uid }}</span>
                  <span class="archive-switcher-time">
                    DATE: {{ formatArchiveTime(arc.timestamp) }}
                  </span>
                </span>
                <span class="archive-switcher-tags">
                  <span
                    v-if="isCurrentArchive(arc.uid, server)"
                    class="archive-current-badge"
                  >
                    {{ t('archives.currentBadge') }}
                  </span>
                  <span
                    class="archive-srv-tag"
                    :class="
                      isOfficialServer(server)
                        ? 'archive-srv-tag--official'
                        : 'archive-srv-tag--bilibili'
                    "
                  >
                    {{ resolveServerLabel(server) }}
                  </span>
                </span>
              </button>
            </template>
          </div>
        </div>

        <div class="archive-switcher-footer">
          <span class="archive-switcher-hint">{{ t('archives.localOnlyHint') }}</span>
          <button
            type="button"
            class="ef-dialog-btn ef-dialog-btn--cancel"
            @click="appStore.closeArchiveSwitcher()"
          >
            {{ t('archives.closeBtn') }}
          </button>
        </div>
      </div>
    </div>
  </Teleport>
</template>
