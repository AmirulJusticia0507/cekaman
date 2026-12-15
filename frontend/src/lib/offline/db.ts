import Dexie, { type Table } from 'dexie';
import type { EntityType } from '../normalizer';

export interface HighRiskRecord {
  key: string;
  entityType: EntityType;
  normalizedValue: string;
  providerCode?: string;
  riskLevel: 'RED';
  verifiedReportCount: number;
  totalLossReported: number;
  scamCategories: string[];
  lastReportedAt: string | null;
  updatedAt: string;
}

export interface SyncMeta {
  id: string;
  lastSyncedAt: string;
  count: number;
}

export function buildEntityKey(
  entityType: EntityType,
  normalizedValue: string,
  providerCode?: string,
): string {
  return `${entityType}:${providerCode || ''}:${normalizedValue}`;
}

export class CekAmanOfflineDB extends Dexie {
  highRiskEntities!: Table<HighRiskRecord, string>;
  syncMeta!: Table<SyncMeta, string>;

  constructor() {
    super('cekaman-offline');
    this.version(1).stores({
      highRiskEntities: 'key, [entityType+normalizedValue], normalizedValue, updatedAt',
      syncMeta: 'id',
    });
  }
}

let dbInstance: CekAmanOfflineDB | null = null;

export function getOfflineDB(): CekAmanOfflineDB {
  if (!dbInstance) {
    dbInstance = new CekAmanOfflineDB();
  }
  return dbInstance;
}
