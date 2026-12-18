<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import type { LocalArchive } from '@/types/endfield';
import { useAppStore } from '@/stores/app';
import { useEndFieldStore } from '@/stores/endfield';
import { wailsApi, type ArchiveZipInspectResult } from '@/services/wails';
import { SNACKBAR_AUTO_CLOSE } from '@/utils/constants';
import { t } from '@/i18n';

const appStore = useAppStore();
const efStore = useEndFieldStore();

const archives = ref<LocalArchive[]>([]);
const isLoading = ref(false);
const loadError = ref('');
const switchingKey = ref('');
const isBackingUp = ref(false);
const isRestoring = ref(false);
// 备份包预检发现本地同 UID 存档时暂存，驱动弹窗内联已有存档确认条
const pendingRestore = ref<ArchiveZipInspectResult | null>(null);

// 递增序号守卫，防止弹窗反复开关时旧的扫描结果覆盖新列表
let loadSeq = 0;

const isBusy = computed(
  () => isLoading.value || Boolean(switchingKey.value) || isBackingUp.value || isRestoring.value,
);

const existingUidPreview = computed(() => {
  const uids = pendingRestore.value?.existingUids || [];
  if (uids.length <= 3) return uids.join('、');
  return `${uids.slice(0, 3).join('、')} 等 ${uids.length} 个`;
});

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
    appStore.appLoaded &&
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
      pendingRestore.value = null;
      return;
    }
    pendingRestore.value = null;
    void loadArchives();
  },
);

/** 载入或切换目标本地存档，认证页触发时走完整加载进入主视图，主界面内则原地无缝切换 */
async function handleSwitch(uid: string, server: string): Promise<void> {
  if (isBusy.value || isCurrentArchive(uid, server)) return;
  switchingKey.value = `${uid}_${server}`;
  try {
    if (!appStore.appLoaded) {
      appStore.closeArchiveSwitcher();
      efStore.currentServerType = server;
      appStore.showLoading(
        t('login.status.loadingLocalDb'),
        `TARGET: UID ${uid} // ${server.toUpperCase()}`,
      );
      await efStore.initFromLocalArchive(server, uid);
      return;
    }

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
    if (!appStore.appLoaded) {
      appStore.hideLoadingImmediate();
    }
    appStore.showSnackbar({
      message: t('snackbar.archiveSwitchFailed') + String(err),
      type: 'error',
      autoCloseDelay: SNACKBAR_AUTO_CLOSE,
    });
  } finally {
    switchingKey.value = '';
  }
}

/** 将本地全部有效寻访存档与 poolConfig 一键打包导出为 ZIP 备份 */
async function handleBackupZip(): Promise<void> {
  if (isBusy.value || archives.value.length === 0) return;
  isBackingUp.value = true;
  try {
    // 优先将当前主界面选中的 UID 拼入默认文件名，启动页未选中且仅单份存档时自动回退该 UID
    const activeUid =
      appStore.appLoaded && !efStore.tempExportData && efStore.currentUid
        ? efStore.currentUid
        : archives.value.length === 1
          ? archives.value[0].uid
          : '';
    const res = await wailsApi.exportArchivesZip(activeUid);
    if (res.status === 'cancelled') return;
    appStore.showSnackbar({
      message: t('snackbar.backupSuccess', {
        archives: res.archiveCount,
        files: res.fileCount,
      }),
      type: 'success',
    });
  } catch (err) {
    console.error('Failed to export archives zip:', err);
    appStore.showSnackbar({
      message: t('snackbar.backupFailed') + String(err),
      type: 'error',
      autoCloseDelay: SNACKBAR_AUTO_CLOSE,
    });
  } finally {
    isBackingUp.value = false;
  }
}

/** 选取本地备份 ZIP 并预检本地已有存档，无同名 UID 时直接恢复，存在时展示内联确认条 */
async function handleRestorePick(): Promise<void> {
  if (isBusy.value) return;
  isRestoring.value = true;
  pendingRestore.value = null;
  try {
    const inspect = await wailsApi.inspectArchivesZip();
    if (inspect.status === 'cancelled') return;

    if (!inspect.existingUids || inspect.existingUids.length === 0) {
      await executeRestore(inspect.zipPath, false, []);
      return;
    }
    pendingRestore.value = inspect;
  } catch (err) {
    console.error('Failed to inspect backup zip:', err);
    appStore.showSnackbar({
      message: t('snackbar.restoreFailed') + String(err),
      type: 'error',
      autoCloseDelay: SNACKBAR_AUTO_CLOSE,
    });
  } finally {
    isRestoring.value = false;
  }
}

/** 执行备份 ZIP 恢复并刷新存档列表，若当前展示中的存档被覆盖则原地重载视图 */
async function executeRestore(
  zipPath: string,
  overwrite: boolean,
  existingUids: string[],
): Promise<void> {
  isRestoring.value = true;
  try {
    const res = await wailsApi.restoreArchivesZip(zipPath, overwrite);
    pendingRestore.value = null;
    await loadArchives();

    if (res.poolConfigUpdated > 0) {
      await efStore.loadPoolConfig(true);
    }

    if (
      appStore.appLoaded &&
      overwrite &&
      efStore.currentUid &&
      efStore.currentServerType &&
      existingUids.includes(efStore.currentUid)
    ) {
      await efStore.switchLocalArchive(efStore.currentServerType, efStore.currentUid);
    }

    const msg =
      res.skippedCount > 0
        ? t('snackbar.restorePartialSuccess', {
            restored: res.restoredCount,
            skipped: res.skippedCount,
          })
        : t('snackbar.restoreSuccess', { restored: res.restoredCount });
    appStore.showSnackbar({
      message: msg,
      type: 'success',
    });
  } catch (err) {
    console.error('Failed to restore backup zip:', err);
    appStore.showSnackbar({
      message: t('snackbar.restoreFailed') + String(err),
      type: 'error',
      autoCloseDelay: SNACKBAR_AUTO_CLOSE,
    });
  } finally {
    isRestoring.value = false;
  }
}

/** 确认内联提示条的恢复策略（仅补全缺失或覆盖已有） */
async function confirmPendingRestore(overwrite: boolean): Promise<void> {
  const target = pendingRestore.value;
  if (!target || isRestoring.value) return;
  await executeRestore(target.zipPath, overwrite, target.existingUids || []);
}

function cancelPendingRestore(): void {
  pendingRestore.value = null;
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

        <!-- 弹窗标题栏 -->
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

        <!-- 本地存档列表区 -->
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
                :disabled="isBusy || isCurrentArchive(arc.uid, server)"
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

        <!-- 备份包内存在与本地同 UID 存档时展示的内联确认条 -->
        <div v-if="pendingRestore" class="archive-conflict-bar">
          <div class="archive-conflict-bar__info">
            <div class="archive-conflict-bar__head">{{ t('archives.conflictHead') }}</div>
            <div class="archive-conflict-bar__desc">
              {{
                t('archives.conflictDesc', {
                  total: pendingRestore.archiveCount,
                  conflict: pendingRestore.existingUids.length,
                  uids: existingUidPreview,
                })
              }}
            </div>
          </div>
          <div class="archive-conflict-bar__actions">
            <button
              v-if="pendingRestore.newArchiveCount > 0"
              type="button"
              class="archive-tool-btn archive-tool-btn--accent"
              :disabled="isRestoring"
              @click="confirmPendingRestore(false)"
            >
              {{ t('archives.restoreSkipBtn', { count: pendingRestore.newArchiveCount }) }}
            </button>
            <button
              type="button"
              class="archive-tool-btn archive-tool-btn--danger"
              :disabled="isRestoring"
              @click="confirmPendingRestore(true)"
            >
              {{ t('archives.restoreOverwriteBtn') }}
            </button>
            <button
              type="button"
              class="archive-tool-btn"
              :disabled="isRestoring"
              @click="cancelPendingRestore"
            >
              {{ t('archives.restoreCancelBtn') }}
            </button>
          </div>
        </div>

        <!-- 底部 ZIP 备份恢复与关闭操作栏 -->
        <div class="archive-switcher-footer">
          <div class="archive-backup-actions">
            <button
              type="button"
              class="archive-tool-btn archive-tool-btn--accent"
              :disabled="isBusy || archives.length === 0"
              :title="t('archives.backupZipTip')"
              @click="handleBackupZip"
            >
              {{ isBackingUp ? t('archives.backingUp') : t('archives.backupZipBtn') }}
            </button>
            <button
              type="button"
              class="archive-tool-btn"
              :disabled="isBusy"
              :title="t('archives.restoreZipTip')"
              @click="handleRestorePick"
            >
              {{ isRestoring ? t('archives.restoring') : t('archives.restoreZipBtn') }}
            </button>
          </div>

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
