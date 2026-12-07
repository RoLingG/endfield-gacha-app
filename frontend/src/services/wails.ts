import {
  WindowClose,
  WindowMinSize,
  WindowToggleMaxSize,
  OpenDataFolder,
  ReloadFrontend,
  ExportData,
  ExportDataDirect,
  CancelCurrentOperation,
  CheckUpdate,
  CheckLocalFiles,
  LoadLocalGachaHistory,
  DeleteLocalGachaHistory,
  ImportTemporaryJson,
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

export interface LoginResult {
  hgToken: string;
  players: PlayerBindingInfo[];
}

export interface LocalDataResult {
  char: PoolDataMap;
  weapon: PoolDataMap;
}

export interface ImportTempResult {
  type: EndFieldDataType;
  jsonData: string;
}

export const wailsApi = {
  // Window controls
  windowClose: (): Promise<void> => WindowClose(),
  windowMin: (): Promise<void> => WindowMinSize(),
  windowToggleMax: (): Promise<boolean> => WindowToggleMaxSize(),
  reloadFrontend: (): Promise<void> => ReloadFrontend(),
  openDataFolder: (): Promise<void> => OpenDataFolder(),
  openExternalUrl: (url: string): void => BrowserOpenURL(url),

  // App update
  checkUpdate: (): Promise<UpdateInfo> => CheckUpdate() as unknown as Promise<UpdateInfo>,

  // Auth & Sync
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

  // Local data & import/export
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

  // Pool config
  getPoolConfig: (): Promise<PoolConfigList> =>
    GetPoolConfig() as unknown as Promise<PoolConfigList>,
  updatePoolConfig: (): Promise<string> => UpdatePoolConfig(),

  // Metadata
  getMetadataStatus: (): Promise<MetadataStatus> =>
    GetMetadataStatus() as unknown as Promise<MetadataStatus>,
  getEndFieldMetadataIndex: (): Promise<EndFieldMetadataIndex> =>
    GetEndFieldMetadataIndex() as unknown as Promise<EndFieldMetadataIndex>,
  syncMetadata: (customBaseURL = ''): Promise<MetadataSyncResult> =>
    SyncMetadata(customBaseURL) as unknown as Promise<MetadataSyncResult>,
  syncMetadataAuto: (): Promise<MetadataSyncResult> =>
    SyncMetadataAuto() as unknown as Promise<MetadataSyncResult>,

  // Runtime events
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
      // ignore outside Wails webview
    }
  },
};
