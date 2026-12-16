import {
  WindowClose,
  WindowMinSize,
  WindowToggleMaxSize,
  OpenDataFolder,
  ReloadFrontend,
  ExportArchivesZip,
  ExportData,
  ExportDataDirect,
  SavePngImage,
  CancelCurrentOperation,
  CheckUpdate,
  CheckLocalFiles,
  LoadLocalGachaHistory,
  DeleteLocalGachaHistory,
  ImportTemporaryJson,
  InspectArchivesZip,
  RestoreArchivesZip,
  OpenOfficialLoginWindow,
  LoginAndFetchPlayers,
  SyncDataByChoice,
  GetPoolConfig,
  UpdatePoolConfig,
  GetMetadataStatus,
  GetEndFieldMetadataIndex,
  SyncMetadata,
  SyncMetadataAuto,
} from '@wails/go/main/App';
import { BrowserOpenURL, EventsOn, EventsOff } from '@wails/runtime/runtime';
import type {
  LocalArchive,
  PlayerBindingInfo,
  PoolConfigList,
  PoolDataMap,
  UpdateInfo,
  EndFieldDataType,
} from '@/types/endfield';
import type {
  EndFieldMetadataIndex,
  MetadataStatus,
  MetadataSyncResult,
} from '@/types/metadata';

/** 登录鉴权返回结果（含会话级 `hgToken` 与绑定角色列表） */
export interface LoginResult {
  hgToken: string;
  players: PlayerBindingInfo[];
}

/** 本地存档读取结果（按卡池分组的角色与武器记录） */
export interface LocalDataResult {
  char: PoolDataMap;
  weapon: PoolDataMap;
}

/** 临时 JSON 导入返回结果 */
export interface ImportTempResult {
  type: EndFieldDataType;
  jsonData: string;
}

/** 本地存档 ZIP 打包备份返回结果 */
export interface ArchiveBackupResult {
  status: string;
  archiveCount: number;
  fileCount: number;
}

/** 备份 ZIP 导入前预检与已有存档检查结果 */
export interface ArchiveZipInspectResult {
  status: string;
  zipPath: string;
  archiveCount: number;
  newArchiveCount: number;
  existingUids: string[];
  poolConfigCount: number;
}

/** 备份 ZIP 恢复执行结果 */
export interface ArchiveRestoreResult {
  status: string;
  restoredCount: number;
  skippedCount: number;
  poolConfigUpdated: number;
}

/**
 * Wails 后端 IPC 桥接与运行时事件封装。
 * 统一将 Go 绑定返回值收窄为前端强类型，并对非 Wails WebView 环境的事件订阅提供安全兜底。
 */
export const wailsApi = {
  // 窗口与系统控制
  windowClose: (): Promise<void> => WindowClose(),
  windowMin: (): Promise<void> => WindowMinSize(),
  windowToggleMax: (): Promise<boolean> => WindowToggleMaxSize(),
  reloadFrontend: (): Promise<void> => ReloadFrontend(),
  openDataFolder: (): Promise<void> => OpenDataFolder(),
  openExternalUrl: (url: string): void => BrowserOpenURL(url),

  // 应用更新
  checkUpdate: (): Promise<UpdateInfo> => CheckUpdate() as unknown as Promise<UpdateInfo>,

  // 认证与数据同步
  openOfficialLoginWindow: (): Promise<LoginResult> =>
    OpenOfficialLoginWindow() as unknown as Promise<LoginResult>,
  loginAndFetchPlayers: (token: string): Promise<LoginResult> =>
    LoginAndFetchPlayers(token) as unknown as Promise<LoginResult>,
  syncDataByChoice: (
    hgToken: string,
    uid: string,
    serverType: string,
    forceFull: boolean,
  ): Promise<string> => SyncDataByChoice(hgToken, uid, serverType, forceFull),
  cancelCurrentOperation: (): Promise<void> => CancelCurrentOperation(),

  // 本地存档与导入导出
  checkLocalFiles: (): Promise<LocalArchive[]> =>
    CheckLocalFiles() as unknown as Promise<LocalArchive[]>,
  loadLocalGachaHistory: (uid: string, serverType: string): Promise<LocalDataResult> =>
    LoadLocalGachaHistory(uid, serverType) as unknown as Promise<LocalDataResult>,
  deleteLocalGachaHistory: (folderName: string): Promise<void> =>
    DeleteLocalGachaHistory(folderName),
  importTemporaryJson: (): Promise<ImportTempResult> =>
    ImportTemporaryJson() as unknown as Promise<ImportTempResult>,
  exportData: (uid: string, serverType: string): Promise<string> => ExportData(uid, serverType),
  exportDataDirect: (jsonData: string, dataType: string): Promise<string> =>
    ExportDataDirect(jsonData, dataType),
  savePngImage: (defaultName: string, base64Data: string): Promise<string> =>
    SavePngImage(defaultName, base64Data),
  exportArchivesZip: (activeUid = ''): Promise<ArchiveBackupResult> =>
    ExportArchivesZip(activeUid) as unknown as Promise<ArchiveBackupResult>,
  inspectArchivesZip: (): Promise<ArchiveZipInspectResult> =>
    InspectArchivesZip() as unknown as Promise<ArchiveZipInspectResult>,
  restoreArchivesZip: (zipPath: string, overwrite: boolean): Promise<ArchiveRestoreResult> =>
    RestoreArchivesZip(zipPath, overwrite) as unknown as Promise<ArchiveRestoreResult>,

  // 卡池配置
  getPoolConfig: (): Promise<PoolConfigList> =>
    GetPoolConfig() as unknown as Promise<PoolConfigList>,
  updatePoolConfig: (): Promise<string> => UpdatePoolConfig(),

  // 元数据资产
  getMetadataStatus: (): Promise<MetadataStatus> =>
    GetMetadataStatus() as unknown as Promise<MetadataStatus>,
  getEndFieldMetadataIndex: (): Promise<EndFieldMetadataIndex> =>
    GetEndFieldMetadataIndex() as unknown as Promise<EndFieldMetadataIndex>,
  syncMetadata: (customBaseURL = ''): Promise<MetadataSyncResult> =>
    SyncMetadata(customBaseURL) as unknown as Promise<MetadataSyncResult>,
  syncMetadataAuto: (): Promise<MetadataSyncResult> =>
    SyncMetadataAuto() as unknown as Promise<MetadataSyncResult>,

  // Wails 运行时事件（在非 WebView 环境下静默降级）
  onEvent: (eventName: string, cb: (...args: unknown[]) => void): (() => void) => {
    try {
      return EventsOn(eventName, cb);
    } catch {
      return () => {};
    }
  },
  offEvent: (eventName: string): void => {
    try {
      EventsOff(eventName);
    } catch {
      // 非 Wails WebView 环境下忽略
    }
  },
};
