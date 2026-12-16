export namespace main {
	
	export class ImportResponse {
	    type: string;
	    jsonData: string;
	
	    static createFrom(source: any = {}) {
	        return new ImportResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.type = source["type"];
	        this.jsonData = source["jsonData"];
	    }
	}
	export class LocalDataResponse {
	    char: Record<string, Array<model.EndFieldCharInfo>>;
	    weapon: Record<string, Array<model.EndFieldWeaponInfo>>;
	
	    static createFrom(source: any = {}) {
	        return new LocalDataResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.char = this.convertValues(source["char"], Array<model.EndFieldCharInfo>, true);
	        this.weapon = this.convertValues(source["weapon"], Array<model.EndFieldWeaponInfo>, true);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class LoginResponse {
	    hgToken: string;
	    players: model.PlayerBindingInfo[];
	
	    static createFrom(source: any = {}) {
	        return new LoginResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.hgToken = source["hgToken"];
	        this.players = this.convertValues(source["players"], model.PlayerBindingInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace metadata {
	
	export class AssetMeta {
	    id: string;
	    name: string;
	    rarity: number;
	    iconPath?: string;
	    iconHash?: string;
	    profession?: string;
	    property?: string;
	
	    static createFrom(source: any = {}) {
	        return new AssetMeta(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.rarity = source["rarity"];
	        this.iconPath = source["iconPath"];
	        this.iconHash = source["iconHash"];
	        this.profession = source["profession"];
	        this.property = source["property"];
	    }
	}
	export class GiftIndex {
	    schemaVersion: number;
	    intelBookIcon?: string;
	    operatorTokenIcon?: string;
	    weaponBoxIcon?: string;
	    iconHashes?: Record<string, string>;
	
	    static createFrom(source: any = {}) {
	        return new GiftIndex(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.schemaVersion = source["schemaVersion"];
	        this.intelBookIcon = source["intelBookIcon"];
	        this.operatorTokenIcon = source["operatorTokenIcon"];
	        this.weaponBoxIcon = source["weaponBoxIcon"];
	        this.iconHashes = source["iconHashes"];
	    }
	}
	export class PoolAssetMeta {
	    poolId: string;
	    poolName: string;
	    poolType: string;
	    gachaType: string;
	    up6Id?: string;
	    up6Name?: string;
	    iconPath?: string;
	    iconHash?: string;
	    bannerPath?: string;
	    bannerHash?: string;
	    fallbackImageUrl?: string;
	
	    static createFrom(source: any = {}) {
	        return new PoolAssetMeta(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.poolId = source["poolId"];
	        this.poolName = source["poolName"];
	        this.poolType = source["poolType"];
	        this.gachaType = source["gachaType"];
	        this.up6Id = source["up6Id"];
	        this.up6Name = source["up6Name"];
	        this.iconPath = source["iconPath"];
	        this.iconHash = source["iconHash"];
	        this.bannerPath = source["bannerPath"];
	        this.bannerHash = source["bannerHash"];
	        this.fallbackImageUrl = source["fallbackImageUrl"];
	    }
	}
	export class EndFieldMetadataIndex {
	    packageVersion: string;
	    source: string;
	    characters: Record<string, AssetMeta>;
	    weapons: Record<string, AssetMeta>;
	    charPools: Record<string, PoolAssetMeta>;
	    weaponPools: Record<string, PoolAssetMeta>;
	    charNameToId: Record<string, string>;
	    weaponNameToId: Record<string, string>;
	    poolNameToId: Record<string, string>;
	    gifts?: GiftIndex;
	
	    static createFrom(source: any = {}) {
	        return new EndFieldMetadataIndex(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.packageVersion = source["packageVersion"];
	        this.source = source["source"];
	        this.characters = this.convertValues(source["characters"], AssetMeta, true);
	        this.weapons = this.convertValues(source["weapons"], AssetMeta, true);
	        this.charPools = this.convertValues(source["charPools"], PoolAssetMeta, true);
	        this.weaponPools = this.convertValues(source["weaponPools"], PoolAssetMeta, true);
	        this.charNameToId = source["charNameToId"];
	        this.weaponNameToId = source["weaponNameToId"];
	        this.poolNameToId = source["poolNameToId"];
	        this.gifts = this.convertValues(source["gifts"], GiftIndex);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class SourceDef {
	    id: string;
	    name: string;
	    baseUrl: string;
	
	    static createFrom(source: any = {}) {
	        return new SourceDef(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.baseUrl = source["baseUrl"];
	    }
	}
	export class MetadataStatus {
	    packageVersion: string;
	    generatedAt: string;
	    source: string;
	    localDir: string;
	    fileCount: number;
	    hasLocalCache: boolean;
	    sources: SourceDef[];
	
	    static createFrom(source: any = {}) {
	        return new MetadataStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.packageVersion = source["packageVersion"];
	        this.generatedAt = source["generatedAt"];
	        this.source = source["source"];
	        this.localDir = source["localDir"];
	        this.fileCount = source["fileCount"];
	        this.hasLocalCache = source["hasLocalCache"];
	        this.sources = this.convertValues(source["sources"], SourceDef);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	export class SyncResult {
	    sourceName: string;
	    sourceBaseUrl: string;
	    packageVersion: string;
	    totalFiles: number;
	    downloaded: number;
	    skipped: number;
	    removed: number;
	    updated: boolean;
	    dryRun: boolean;
	
	    static createFrom(source: any = {}) {
	        return new SyncResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.sourceName = source["sourceName"];
	        this.sourceBaseUrl = source["sourceBaseUrl"];
	        this.packageVersion = source["packageVersion"];
	        this.totalFiles = source["totalFiles"];
	        this.downloaded = source["downloaded"];
	        this.skipped = source["skipped"];
	        this.removed = source["removed"];
	        this.updated = source["updated"];
	        this.dryRun = source["dryRun"];
	    }
	}

}

export namespace model {
	
	export class EndFieldCharInfo {
	    kind: string;
	    nameText: string;
	    charId: string;
	    charName: string;
	    gachaTs: string;
	    isFree: boolean;
	    isNew: boolean;
	    poolId: string;
	    poolName: string;
	    poolVersion?: number;
	    rarity: number;
	    seqId: string;
	
	    static createFrom(source: any = {}) {
	        return new EndFieldCharInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.nameText = source["nameText"];
	        this.charId = source["charId"];
	        this.charName = source["charName"];
	        this.gachaTs = source["gachaTs"];
	        this.isFree = source["isFree"];
	        this.isNew = source["isNew"];
	        this.poolId = source["poolId"];
	        this.poolName = source["poolName"];
	        this.poolVersion = source["poolVersion"];
	        this.rarity = source["rarity"];
	        this.seqId = source["seqId"];
	    }
	}
	export class EndFieldWeaponInfo {
	    kind?: string;
	    nameText?: string;
	    poolId: string;
	    poolName: string;
	    poolVersion?: number;
	    weaponId: string;
	    weaponName: string;
	    weaponType: string;
	    rarity: number;
	    isNew: boolean;
	    gachaTs: string;
	    seqId: string;
	
	    static createFrom(source: any = {}) {
	        return new EndFieldWeaponInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.nameText = source["nameText"];
	        this.poolId = source["poolId"];
	        this.poolName = source["poolName"];
	        this.poolVersion = source["poolVersion"];
	        this.weaponId = source["weaponId"];
	        this.weaponName = source["weaponName"];
	        this.weaponType = source["weaponType"];
	        this.rarity = source["rarity"];
	        this.isNew = source["isNew"];
	        this.gachaTs = source["gachaTs"];
	        this.seqId = source["seqId"];
	    }
	}
	export class LocalArchive {
	    uid: string;
	    timestamp: string;
	    path: string;
	    servers: string[];
	
	    static createFrom(source: any = {}) {
	        return new LocalArchive(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.uid = source["uid"];
	        this.timestamp = source["timestamp"];
	        this.path = source["path"];
	        this.servers = source["servers"];
	    }
	}
	export class PlayerBindingInfo {
	    uid: string;
	    nickName: string;
	    level: number;
	    channelName: string;
	    isOfficial: boolean;
	    serverType: string;
	
	    static createFrom(source: any = {}) {
	        return new PlayerBindingInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.uid = source["uid"];
	        this.nickName = source["nickName"];
	        this.level = source["level"];
	        this.channelName = source["channelName"];
	        this.isOfficial = source["isOfficial"];
	        this.serverType = source["serverType"];
	    }
	}
	export class PoolConfig {
	    poolId: string;
	    poolName: string;
	    poolType: string;
	    up6Name: string;
	    up6CharId?: string;
	    up6WeaponId?: string;
	    up6Image?: string;
	    up6Banner?: string;
	    gachaType: string;
	    lastUpdate: string;
	
	    static createFrom(source: any = {}) {
	        return new PoolConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.poolId = source["poolId"];
	        this.poolName = source["poolName"];
	        this.poolType = source["poolType"];
	        this.up6Name = source["up6Name"];
	        this.up6CharId = source["up6CharId"];
	        this.up6WeaponId = source["up6WeaponId"];
	        this.up6Image = source["up6Image"];
	        this.up6Banner = source["up6Banner"];
	        this.gachaType = source["gachaType"];
	        this.lastUpdate = source["lastUpdate"];
	    }
	}
	export class PoolConfigList {
	    charPools: PoolConfig[];
	    weaponPools: PoolConfig[];
	    lastUpdate: string;
	
	    static createFrom(source: any = {}) {
	        return new PoolConfigList(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.charPools = this.convertValues(source["charPools"], PoolConfig);
	        this.weaponPools = this.convertValues(source["weaponPools"], PoolConfig);
	        this.lastUpdate = source["lastUpdate"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class UpdateInfo {
	    currentVersion: string;
	    latestVersion: string;
	    releaseUrl: string;
	    hasUpdate: boolean;
	
	    static createFrom(source: any = {}) {
	        return new UpdateInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.currentVersion = source["currentVersion"];
	        this.latestVersion = source["latestVersion"];
	        this.releaseUrl = source["releaseUrl"];
	        this.hasUpdate = source["hasUpdate"];
	    }
	}

}

export namespace storage {
	
	export class ArchiveBackupResult {
	    status: string;
	    archiveCount: number;
	    fileCount: number;
	
	    static createFrom(source: any = {}) {
	        return new ArchiveBackupResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.status = source["status"];
	        this.archiveCount = source["archiveCount"];
	        this.fileCount = source["fileCount"];
	    }
	}
	export class ArchiveRestoreResult {
	    status: string;
	    restoredCount: number;
	    skippedCount: number;
	    poolConfigUpdated: number;
	
	    static createFrom(source: any = {}) {
	        return new ArchiveRestoreResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.status = source["status"];
	        this.restoredCount = source["restoredCount"];
	        this.skippedCount = source["skippedCount"];
	        this.poolConfigUpdated = source["poolConfigUpdated"];
	    }
	}
	export class ArchiveZipInspectResult {
	    status: string;
	    zipPath: string;
	    archiveCount: number;
	    newArchiveCount: number;
	    existingUids: string[];
	    poolConfigCount: number;
	
	    static createFrom(source: any = {}) {
	        return new ArchiveZipInspectResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.status = source["status"];
	        this.zipPath = source["zipPath"];
	        this.archiveCount = source["archiveCount"];
	        this.newArchiveCount = source["newArchiveCount"];
	        this.existingUids = source["existingUids"];
	        this.poolConfigCount = source["poolConfigCount"];
	    }
	}

}

