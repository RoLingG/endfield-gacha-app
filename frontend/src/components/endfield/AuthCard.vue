<script setup lang="ts">
import { ref, computed, watch, onMounted, nextTick } from 'vue';
import type { LocalArchive, PlayerBindingInfo } from '@/types/endfield';
import { useAppStore } from '@/stores/app';
import {
  useEndFieldStore,
  readLastArchive,
  clearLastArchive,
  type LastArchiveRef,
} from '@/stores/endfield';
import { useMetadataStore } from '@/stores/metadata';
import { wailsApi } from '@/services/wails';
import { formatUidDisplay } from '@/utils/cardRenderer';
import { t } from '@/i18n';
import { APP_VERSION_DISPLAY, SNACKBAR_AUTO_CLOSE } from '@/utils/constants';
import logoUrl from '@/assets/images/logo.jpg';

type AuthStep = 'default' | 'token' | 'players' | 'archives';

const appStore = useAppStore();
const efStore = useEndFieldStore();
const metaStore = useMetadataStore();

const mounted = ref(false);
const step = ref<AuthStep>('default');
const errorText = ref('');

// Token 输入状态（仅驻留内存，严禁持久化到磁盘或 localStorage）
const tokenInput = ref('');
const tokenInputRef = ref<HTMLInputElement | null>(null);
const officialBusy = ref(false);
const manualBusy = ref(false);
const localBusy = ref(false);
// 异步认证竞态守卫：用户返回或切换操作时递增，丢弃已过期的回调结果
let authActionSeq = 0;
let probeSeq = 0;

const players = ref<PlayerBindingInfo[]>([]);
const archives = ref<LocalArchive[]>([]);
// 经本地目录核验有效的上次存档指针与当前可用存档总数，驱动 02 槽位弹性分舱形态
const resumeArchive = ref<LastArchiveRef | null>(null);
const localArchiveCount = ref(0);

const deckHeaderText = computed(() => {
  switch (step.value) {
    case 'token':
      return t('login.deckTokenTitle');
    case 'players':
      return t('login.deckPlayersTitle');
    case 'archives':
      return t('login.deckArchivesTitle');
    default:
      return t('login.deckSelectTitle');
  }
});

const metaBadgeText = computed(() => {
  const st = metaStore.status;
  if (!st || st.source === 'none') return 'META: INIT';
  const src = st.source === 'local' ? 'LOCAL' : 'BUNDLED';
  return st.packageVersion ? `META: ${src} (${st.packageVersion})` : `META: ${src}`;
});

const isResumeOfficial = computed(() => {
  const raw = (resumeArchive.value?.serverType || '').toLowerCase();
  return raw === 'official' || raw === '官服';
});

const resumeServerText = computed(() => {
  if (!resumeArchive.value) return '';
  if (isResumeOfficial.value) return t('login.serverOfficialShort');
  const raw = resumeArchive.value.serverType.toLowerCase();
  if (raw === 'bilibili' || raw === 'b服') return t('login.serverBilibiliShort');
  return resumeArchive.value.serverType.toUpperCase();
});

const maskedResumeUid = computed(() => {
  if (!resumeArchive.value) return '';
  return formatUidDisplay(resumeArchive.value.uid, 'masked').replace(/^UID\s+/, '');
});

const formattedArchiveCount = computed(() =>
  String(localArchiveCount.value).padStart(2, '0'),
);

const showElasticResumeBay = computed(
  () => Boolean(resumeArchive.value) && localArchiveCount.value >= 2,
);

/** 静默扫描本地存档并核验上次存档指针是否仍有效，已失效时自动清理缓存 */
async function probeResumeState(): Promise<void> {
  const seq = ++probeSeq;
  const saved = readLastArchive();
  if (!saved) {
    resumeArchive.value = null;
    localArchiveCount.value = 0;
    return;
  }
  try {
    const list = await wailsApi.checkLocalFiles();
    if (seq !== probeSeq) return;
    const safeList = Array.isArray(list) ? list : [];
    const totalSlots = safeList.reduce((sum, arc) => sum + (arc.servers?.length || 0), 0);
    localArchiveCount.value = totalSlots;

    const targetServerLower = saved.serverType.toLowerCase();
    let matchedServer: string | null = null;
    for (const arc of safeList) {
      if (arc.uid !== saved.uid) continue;
      const found = (arc.servers || []).find((s) => s.toLowerCase() === targetServerLower);
      if (found) {
        matchedServer = found;
        break;
      }
    }

    if (matchedServer) {
      resumeArchive.value = { uid: saved.uid, serverType: matchedServer };
    } else {
      clearLastArchive();
      resumeArchive.value = null;
    }
  } catch {
    if (seq === probeSeq) {
      resumeArchive.value = null;
      localArchiveCount.value = 0;
    }
  }
}

onMounted(() => {
  window.setTimeout(() => {
    mounted.value = true;
  }, 80);
  void probeResumeState();
});

// 认证页状态下关闭存档弹窗后重新核验本地目录，及时同步刚通过 ZIP 恢复的存档状态
watch(
  () => appStore.archiveSwitcherOpen,
  (open) => {
    if (!open && !appStore.appLoaded) {
      void probeResumeState();
    }
  },
);

function resetToDefault(): void {
  authActionSeq++;
  step.value = 'default';
  tokenInput.value = '';
  errorText.value = '';
  officialBusy.value = false;
  manualBusy.value = false;
  localBusy.value = false;
  players.value = [];
  archives.value = [];
  efStore.cachedHgToken = '';
  void probeResumeState();
}

/** 处于认证子步骤且未进入全屏加载时返回默认接入页 */
function goBack(): void {
  if (step.value === 'default') return;
  if (appStore.loadingPhase !== 'hidden' || appStore.isFetching) return;
  resetToDefault();
}

async function openTokenInput(): Promise<void> {
  authActionSeq++;
  step.value = 'token';
  errorText.value = '';
  await nextTick();
  tokenInputRef.value?.focus();
}

async function handleOfficialLogin(): Promise<void> {
  if (officialBusy.value) return;
  const seq = ++authActionSeq;
  officialBusy.value = true;
  errorText.value = '';
  try {
    const res = await wailsApi.openOfficialLoginWindow();
    if (seq !== authActionSeq) return;
    efStore.cachedHgToken = res.hgToken;
    if (res.players && res.players.length === 1) {
      await doTokenSync(res.players[0]);
    } else {
      players.value = res.players || [];
      step.value = 'players';
    }
  } catch {
    if (seq === authActionSeq) {
      errorText.value = t('login.error.loginCancelled');
    }
  } finally {
    if (seq === authActionSeq) {
      officialBusy.value = false;
    }
  }
}

async function handleManualConnect(): Promise<void> {
  const token = tokenInput.value.trim();
  if (!token) {
    errorText.value = t('login.error.tokenEmpty');
    return;
  }
  const seq = ++authActionSeq;
  manualBusy.value = true;
  errorText.value = '';
  try {
    const res = await wailsApi.loginAndFetchPlayers(token);
    if (seq !== authActionSeq) return;
    efStore.cachedHgToken = res.hgToken;
    tokenInput.value = '';
    if (res.players && res.players.length === 1) {
      await doTokenSync(res.players[0]);
      return;
    }
    players.value = res.players || [];
    step.value = 'players';
  } catch (err) {
    if (seq !== authActionSeq) return;
    appStore.showSnackbar({
      message: t('snackbar.tokenFailed') + String(err),
      type: 'error',
      autoCloseDelay: SNACKBAR_AUTO_CLOSE,
    });
    errorText.value = 'LOGIN ERR: ' + String(err);
  } finally {
    if (seq === authActionSeq) {
      manualBusy.value = false;
    }
  }
}

async function doTokenSync(player: PlayerBindingInfo): Promise<void> {
  const serverName = player.serverType;
  efStore.currentServerType = serverName;
  appStore.showLoading(
    t('login.status.syncing'),
    `UID: ${player.uid} // ${serverName.toUpperCase()}`,
  );
  appStore.isFetching = true;
  try {
    const res = await wailsApi.syncDataByChoice(
      efStore.cachedHgToken,
      player.uid,
      serverName,
      false,
    );
    if (res === 'success') {
      await efStore.initFromLocalArchive(serverName, player.uid);
    } else {
      appStore.isFetching = false;
      appStore.hideLoadingImmediate();
      errorText.value = 'SYNC ERR: ' + res;
      step.value = 'default';
    }
  } catch (err) {
    appStore.isFetching = false;
    appStore.hideLoadingImmediate();
    errorText.value = 'SYNC ERR: ' + String(err);
    step.value = 'default';
  }
}

/** 一键直接加载上次打开的本地存档 */
async function handleQuickResume(): Promise<void> {
  if (localBusy.value || !resumeArchive.value) return;
  const { uid, serverType } = resumeArchive.value;
  await handleSelectArchive(uid, serverType);
}

/** 打开全部本地存档选择与管理列表（供弹性分舱右翼触发） */
async function handleOpenArchiveList(): Promise<void> {
  if (localBusy.value) return;
  localBusy.value = true;
  errorText.value = '';
  try {
    const list = await wailsApi.checkLocalFiles();
    if (!list || list.length === 0) {
      clearLastArchive();
      resumeArchive.value = null;
      localArchiveCount.value = 0;
      throw t('login.error.noArchives');
    }
    archives.value = list;
    step.value = 'archives';
  } catch (err) {
    console.error(err);
    errorText.value = 'ERR: ' + String(err);
    step.value = 'default';
  } finally {
    localBusy.value = false;
  }
}

async function handleLoadLocal(): Promise<void> {
  if (localBusy.value) return;
  localBusy.value = true;
  errorText.value = '';
  try {
    const list = await wailsApi.checkLocalFiles();
    if (!list || list.length === 0) {
      throw t('login.error.noArchives');
    }
    if (list.length === 1 && list[0].servers.length === 1) {
      const target = list[0];
      const server = target.servers[0];
      appStore.showLoading(
        t('login.status.loadingLocalArchive'),
        `UID: ${target.uid} // ${server.toUpperCase()}`,
      );
      await efStore.initFromLocalArchive(server, target.uid);
      return;
    }
    archives.value = list;
    step.value = 'archives';
  } catch (err) {
    console.error(err);
    errorText.value = 'ERR: ' + String(err);
    step.value = 'default';
  } finally {
    localBusy.value = false;
  }
}

async function handleSelectArchive(uid: string, serverName: string): Promise<void> {
  efStore.currentServerType = serverName;
  appStore.showLoading(
    t('login.status.loadingLocalDb'),
    `TARGET: UID ${uid} // ${serverName.toUpperCase()}`,
  );
  try {
    await efStore.initFromLocalArchive(serverName, uid);
  } catch (err) {
    console.error(err);
    appStore.hideLoadingImmediate();
    errorText.value = 'LOAD ERR: ' + String(err);
    step.value = 'default';
    void probeResumeState();
  }
}

function formatArchiveTime(ts: string): string {
  return ts.length > 10 ? ts.replace('_', ' ') : ts;
}

async function handleDeleteArchive(e: MouseEvent, arc: LocalArchive): Promise<void> {
  e.stopPropagation();
  const displayTime = formatArchiveTime(arc.timestamp);
  const ok = await appStore.confirmDialog({
    headline: t('dialog.confirmDeletion'),
    description: t('dialog.deleteDesc', { uid: arc.uid, time: displayTime }),
    cancelText: t('dialog.cancel'),
    confirmText: t('dialog.delete'),
    danger: true,
  });
  if (!ok) return;

  try {
    const folderName = `${arc.uid}_${arc.timestamp}`;
    await wailsApi.deleteLocalGachaHistory(folderName);
    appStore.showSnackbar({
      message: t('snackbar.archiveDeleted'),
      type: 'success',
    });
    if (resumeArchive.value && resumeArchive.value.uid === arc.uid) {
      clearLastArchive();
      resumeArchive.value = null;
    }
    const remaining = await wailsApi.checkLocalFiles();
    const safeList = Array.isArray(remaining) ? remaining : [];
    localArchiveCount.value = safeList.reduce((sum, item) => sum + (item.servers?.length || 0), 0);
    if (safeList.length === 0) {
      clearLastArchive();
      resumeArchive.value = null;
      archives.value = [];
      step.value = 'default';
    } else {
      archives.value = safeList;
    }
  } catch (err) {
    console.error(err);
    appStore.showSnackbar({
      message: t('snackbar.deleteFailed') + String(err),
      type: 'error',
      autoCloseDelay: SNACKBAR_AUTO_CLOSE,
    });
  }
}

async function handleImportTemp(): Promise<void> {
  errorText.value = '';
  try {
    const res = await wailsApi.importTemporaryJson();
    appStore.showLoading(
      t('login.status.analyzingExternal'),
      `TYPE: ${res.type.toUpperCase()} // TEMPORARY VIEW`,
    );
    await efStore.loadTempImport(res.type, res.jsonData);
  } catch (err) {
    console.error(err);
    appStore.hideLoadingImmediate();
    if (err && !String(err).includes('cancelled')) {
      appStore.showSnackbar({
        message: t('snackbar.importFailed') + String(err),
        type: 'error',
        autoCloseDelay: SNACKBAR_AUTO_CLOSE,
      });
    }
  }
}

defineExpose({ goBack });
</script>

<template>
  <div id="analyzeContainer" :class="{ show: mounted }">
    <!-- 背景战术网格与右上角版本标尺 -->
    <div class="auth-bg-grid" aria-hidden="true"></div>
    <div class="auth-bg-glow" aria-hidden="true"></div>
    <div class="auth-ambient-mark auth-ambient-mark--tr" aria-hidden="true">
      SYS.VER {{ APP_VERSION_DISPLAY }} // READY
    </div>

    <div class="auth-console">
      <div class="corner-top-left"></div>
      <div class="corner-bottom-right"></div>

      <!-- 控制台顶栏状态条 -->
      <div class="auth-console-header">
        <div class="auth-console-header__left">
          <span class="auth-status-dot"></span>
          <span class="auth-console-tag">ENDFIELD // ACCESS_CONSOLE</span>
        </div>
        <div class="auth-console-header__right">
          <span class="auth-meta-pill">{{ metaBadgeText }}</span>
          <span class="auth-ver-pill">v{{ APP_VERSION_DISPLAY }}</span>
        </div>
      </div>

      <!-- 双栏主体 -->
      <div class="auth-console-body">
        <!-- 左侧：品牌标识与说明 -->
        <section class="auth-brand-pane">
          <div class="auth-identity-row">
            <div class="auth-logo-frame">
              <img :src="logoUrl" class="analyze-logo" alt="Endfield Logo" />
              <span class="auth-logo-tick auth-logo-tick--tl"></span>
              <span class="auth-logo-tick auth-logo-tick--br"></span>
            </div>
            <div class="auth-title-block">
              <div class="auth-eyebrow">PROTOCOL // 01</div>
              <h1 class="analyze-title">{{ t('login.terminalAccess') }}</h1>
              <div class="analyze-sub-title">{{ t('login.subtitle') }}</div>
            </div>
          </div>

          <div class="auth-brief-box">
            <div class="auth-brief-header">
              <span>{{ t('login.briefHeader') }}</span>
              <span class="auth-brief-line"></span>
            </div>
            <div class="analyze-desc" v-html="t('login.desc')"></div>
          </div>

          <div class="auth-feature-strip">
            <div class="auth-feature-item">
              <span class="auth-feature-idx">01</span>
              <span class="auth-feature-label">{{ t('login.featureDualServer') }}</span>
            </div>
            <div class="auth-feature-item">
              <span class="auth-feature-idx">02</span>
              <span class="auth-feature-label">{{ t('login.featureLocalFirst') }}</span>
            </div>
            <div class="auth-feature-item">
              <span class="auth-feature-idx">03</span>
              <span class="auth-feature-label">{{ t('login.featureAutoMeta') }}</span>
            </div>
          </div>
        </section>

        <!-- 右侧：接入方式交互面板 -->
        <section class="auth-action-pane">
          <div class="auth-deck-header">
            <Transition name="auth-step" mode="out-in">
              <div :key="step" class="auth-deck-header__inner">
                <span class="auth-deck-title">{{ deckHeaderText }}</span>
                <button
                  v-if="step !== 'default'"
                  type="button"
                  class="auth-back-btn"
                  :title="t('login.back')"
                  :aria-label="t('login.back')"
                  @click="resetToDefault"
                >
                  <svg
                    viewBox="0 0 24 24"
                    fill="none"
                    stroke="currentColor"
                    stroke-width="2"
                    stroke-linecap="round"
                    stroke-linejoin="round"
                    aria-hidden="true"
                  >
                    <path d="M19 12H5" />
                    <path d="M12 19l-7-7 7-7" />
                  </svg>
                </button>
              </div>
            </Transition>
          </div>

          <Transition name="auth-step" mode="out-in">
            <!-- Token 登录与手动接入 -->
            <div v-if="step === 'token'" key="token" class="auth-step-panel">
              <div class="auth-subpanel-block">
                <div class="analyze-important-desc" v-html="t('login.protocol')"></div>
                <button
                  type="button"
                  class="ef-btn auth-btn-compact"
                  :disabled="officialBusy"
                  @click="handleOfficialLogin"
                >
                  {{ officialBusy ? t('login.status.waiting') : t('login.connectOfficial') }}
                </button>
              </div>

              <div class="analyze-divider"></div>

              <div class="auth-subpanel-block">
                <div class="analyze-important-desc">{{ t('login.manualOverride') }}</div>
                <form autocomplete="off" class="auth-token-form" @submit.prevent="handleManualConnect">
                  <input
                    ref="tokenInputRef"
                    v-model="tokenInput"
                    type="text"
                    name="ef_session_token_nopersist"
                    autocomplete="off"
                    autocorrect="off"
                    autocapitalize="off"
                    spellcheck="false"
                    class="ef-input"
                    :disabled="manualBusy"
                    :placeholder="t('login.tokenPlaceholder')"
                  />
                  <button
                    type="submit"
                    class="ef-btn ef-btn-outline auth-btn-compact"
                    :disabled="manualBusy"
                  >
                    {{ manualBusy ? t('login.status.connecting') : t('login.connect') }}
                  </button>
                </form>
              </div>
            </div>

            <!-- 多区服角色选择 -->
            <div v-else-if="step === 'players'" key="players" class="auth-step-panel">
              <div class="analyze-important-desc" v-html="t('login.multiAccount')"></div>
              <div class="auth-scroll-list">
                <div
                  v-for="p in players"
                  :key="`${p.uid}_${p.serverType}`"
                  class="player-card"
                  @click="doTokenSync(p)"
                >
                  <div class="player-info">
                    <span class="p-name">
                      {{ p.nickName }} <span class="p-level">Lv.{{ p.level }}</span>
                    </span>
                    <span class="p-uid">UID: {{ p.uid }}</span>
                  </div>
                  <div
                    class="p-tag"
                    :style="{
                      borderColor: p.isOfficial ? 'var(--ef-yellow)' : '#23ade5',
                      color: p.isOfficial ? 'var(--ef-yellow)' : '#23ade5',
                    }"
                  >
                    {{ p.isOfficial ? t('login.official') : t('login.bilibili') }}
                  </div>
                </div>
              </div>
            </div>

            <!-- 本地存档选择 -->
            <div v-else-if="step === 'archives'" key="archives" class="auth-step-panel">
              <div
                class="analyze-important-desc"
                v-html="`${t('login.localArchiveFound')}<br>${t('login.selectDataSource')}`"
              ></div>
              <div class="auth-scroll-list">
                <template v-for="arc in archives" :key="`${arc.uid}_${arc.timestamp}`">
                  <div
                    v-for="server in arc.servers"
                    :key="`${arc.uid}_${arc.timestamp}_${server}`"
                    class="player-card"
                    @click="handleSelectArchive(arc.uid, server)"
                  >
                    <div class="player-info">
                      <span class="p-name">UID: {{ arc.uid }}</span>
                      <span class="p-uid">DATE: {{ formatArchiveTime(arc.timestamp) }}</span>
                    </div>
                    <div class="auth-archive-actions">
                      <div
                        class="p-tag"
                        :style="{
                          borderColor: server === 'official' ? 'var(--ef-yellow)' : '#23ade5',
                          color: server === 'official' ? 'var(--ef-yellow)' : '#23ade5',
                        }"
                      >
                        {{ server.toUpperCase() }}
                      </div>
                      <div
                        class="del-archive-btn"
                        :title="t('archive.deleteTitle')"
                        @click="handleDeleteArchive($event, arc)"
                      >
                        ×
                      </div>
                    </div>
                  </div>
                </template>
              </div>
            </div>

            <!-- 默认入口：三种数据接入卡片 -->
            <div v-else key="default" class="auth-step-panel auth-mode-stack">
              <button
                type="button"
                class="auth-mode-card auth-mode-card--primary"
                @click="openTokenInput"
              >
                <span class="auth-mode-card__index">01</span>
                <span class="auth-mode-card__icon" aria-hidden="true">
                  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                    <path d="M21 12a9 9 0 0 0-9-9 9.75 9.75 0 0 0-6.74 2.74L3 8" stroke-linecap="round" stroke-linejoin="round" />
                    <path d="M3 3v5h5" stroke-linecap="round" stroke-linejoin="round" />
                    <path d="M3 12a9 9 0 0 0 9 9 9.75 9.75 0 0 0 6.74-2.74L21 16" stroke-linecap="round" stroke-linejoin="round" />
                    <path d="M16 16h5v5" stroke-linecap="round" stroke-linejoin="round" />
                  </svg>
                </span>
                <span class="auth-mode-card__text">
                  <span class="auth-mode-card__title">{{ t('login.webTokenSync') }}</span>
                  <span class="auth-mode-card__hint">{{ t('login.webTokenSyncHint') }}</span>
                </span>
                <span class="auth-mode-card__arrow" aria-hidden="true">→</span>
              </button>

              <!-- 多存档且有上次记录时启用弹性机械分舱，单存档或首次自动退化为整卡 -->
              <div v-if="showElasticResumeBay" class="auth-elastic-bay">
                <button
                  type="button"
                  class="auth-elastic-bay__main"
                  :disabled="localBusy"
                  @click="handleQuickResume"
                >
                  <span class="auth-mode-card__index">02</span>
                  <span class="auth-mode-card__icon" aria-hidden="true">
                    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                      <path d="M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V7Z" />
                      <path d="M8 13h8" />
                    </svg>
                  </span>
                  <span class="auth-mode-card__text">
                    <span class="auth-mode-card__title">{{ t('login.localResume') }}</span>
                    <span class="auth-resume-meta">
                      <span
                        class="auth-resume-dot"
                        :class="{ 'auth-resume-dot--bili': !isResumeOfficial }"
                        aria-hidden="true"
                      ></span>
                      <span>{{ maskedResumeUid }} · {{ resumeServerText }}</span>
                    </span>
                  </span>
                  <span class="auth-mode-card__arrow" aria-hidden="true">→</span>
                </button>

                <button
                  type="button"
                  class="auth-elastic-bay__wing"
                  :disabled="localBusy"
                  :title="t('login.allArchivesTip')"
                  :aria-label="t('login.allArchivesTip')"
                  @click="handleOpenArchiveList"
                >
                  <span class="auth-elastic-bay__wing-compact" aria-hidden="true">
                    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round">
                      <path d="M4 7h16M4 12h16M4 17h10" />
                    </svg>
                    <span class="auth-elastic-bay__wing-count">{{ formattedArchiveCount }}</span>
                  </span>
                  <span class="auth-elastic-bay__wing-reveal">
                    <span class="auth-elastic-bay__wing-title">{{ t('login.allArchivesTitle') }}</span>
                    <span class="auth-elastic-bay__wing-sub">
                      {{ t('login.allArchivesSub', { count: localArchiveCount }) }}
                    </span>
                  </span>
                </button>
              </div>

              <button
                v-else
                type="button"
                class="auth-mode-card auth-mode-card--secondary"
                :disabled="localBusy"
                @click="resumeArchive ? handleQuickResume() : handleLoadLocal()"
              >
                <span class="auth-mode-card__index">02</span>
                <span class="auth-mode-card__icon" aria-hidden="true">
                  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                    <path d="M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V7Z" />
                    <path d="M8 13h8" />
                  </svg>
                </span>
                <span class="auth-mode-card__text">
                  <span class="auth-mode-card__title">
                    {{
                      localBusy
                        ? t('login.status.scanning')
                        : resumeArchive
                          ? t('login.localResume')
                          : t('login.localInit')
                    }}
                  </span>
                  <span class="auth-mode-card__hint">
                    {{
                      resumeArchive
                        ? t('login.localResumeHint', {
                            uid: maskedResumeUid,
                            server: resumeServerText,
                          })
                        : t('login.localInitHint')
                    }}
                  </span>
                </span>
                <span class="auth-mode-card__arrow" aria-hidden="true">→</span>
              </button>

              <button
                type="button"
                class="auth-mode-card auth-mode-card--dashed"
                @click="handleImportTemp"
              >
                <span class="auth-mode-card__index">03</span>
                <span class="auth-mode-card__icon" aria-hidden="true">
                  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                    <path d="M14 3H7a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2V8l-5-5Z" />
                    <path d="M14 3v5h5M12 11v6m-3-3 3 3 3-3" />
                  </svg>
                </span>
                <span class="auth-mode-card__text">
                  <span class="auth-mode-card__title">{{ t('login.importJson') }}</span>
                  <span class="auth-mode-card__hint">{{ t('login.importJsonHint') }}</span>
                </span>
                <span class="auth-mode-card__arrow" aria-hidden="true">→</span>
              </button>
            </div>
          </Transition>

          <div id="analyzeError" :class="{ 'has-error': !!errorText }" :title="errorText">
            {{ errorText }}
          </div>
        </section>
      </div>
    </div>
  </div>
</template>
