import { normalizeEntity, type EntityType } from '../normalizer';
import { buildEntityKey, getOfflineDB, type HighRiskRecord } from './db';

export interface SyncItem {
  entityType: EntityType;
  normalizedValue: string;
  providerCode?: string;
  riskLevel: 'GREEN' | 'YELLOW' | 'RED';
  verifiedReportCount: number;
  totalLossReported: number;
  scamCategories: string[];
  lastReportedAt: string | null;
  updatedAt: string;
}

export interface SyncResponse {
  syncedAt: string;
  fullSync: boolean;
  items: SyncItem[];
}

export interface OfflineLookupOutput {
  found: boolean;
  entityType: EntityType;
  normalizedValue: string;
  providerCode?: string;
  riskLevel: 'GREEN' | 'YELLOW' | 'RED';
  verifiedReportCount: number;
  totalLossReported: number;
  scamCategories: string[];
  lastReportedAt: string | null;
  offline: true;
  syncedAt: string | null;
}

const SYNC_META_ID = 'high-risk';

export async function getOfflineSyncStatus(): Promise<{ lastSyncedAt: string | null; count: number }> {
  const db = getOfflineDB();
  const meta = await db.syncMeta.get(SYNC_META_ID);
  if (!meta) {
    return { lastSyncedAt: null, count: 0 };
  }
  return { lastSyncedAt: meta.lastSyncedAt, count: meta.count };
}

export async function syncHighRiskEntities(): Promise<{ lastSyncedAt: string; count: number }> {
  const db = getOfflineDB();
  const existingMeta = await db.syncMeta.get(SYNC_META_ID);
  const url = existingMeta?.lastSyncedAt
    ? `/api/v1/sync/high-risk?since=${encodeURIComponent(existingMeta.lastSyncedAt)}`
    : '/api/v1/sync/high-risk';

  const response = await fetch(url, {
    headers: { Accept: 'application/json' },
    cache: 'no-store',
  });
  if (!response.ok) {
    throw new Error(`Sync failed with status ${response.status}`);
  }

  const payload = (await response.json()) as SyncResponse;
  const toPut: HighRiskRecord[] = [];
  const toDelete: string[] = [];

  for (const item of payload.items) {
    const key = buildEntityKey(item.entityType, item.normalizedValue, item.providerCode);
    if (item.riskLevel === 'RED') {
      toPut.push({
        key,
        entityType: item.entityType,
        normalizedValue: item.normalizedValue,
        providerCode: item.providerCode,
        riskLevel: 'RED',
        verifiedReportCount: item.verifiedReportCount,
        totalLossReported: item.totalLossReported,
        scamCategories: item.scamCategories ?? [],
        lastReportedAt: item.lastReportedAt ?? null,
        updatedAt: item.updatedAt,
      });
    } else if (!payload.fullSync) {
      toDelete.push(key);
    }
  }

  const count = await db.transaction('rw', db.highRiskEntities, db.syncMeta, async () => {
    if (payload.fullSync) {
      await db.highRiskEntities.clear();
    } else if (toDelete.length > 0) {
      await db.highRiskEntities.bulkDelete(toDelete);
    }
    if (toPut.length > 0) {
      await db.highRiskEntities.bulkPut(toPut);
    }
    const total = await db.highRiskEntities.count();
    await db.syncMeta.put({
      id: SYNC_META_ID,
      lastSyncedAt: payload.syncedAt,
      count: total,
    });
    return total;
  });

  return { lastSyncedAt: payload.syncedAt, count };
}

export async function cacheLookupResultIfRed(result: {
  found: boolean;
  entityType: EntityType;
  normalizedValue: string;
  providerCode?: string;
  riskLevel: 'GREEN' | 'YELLOW' | 'RED';
  verifiedReportCount: number;
  totalLossReported: number;
  scamCategories: string[];
  lastReportedAt: string | null;
}): Promise<void> {
  if (!result.found || result.riskLevel !== 'RED') {
    return;
  }
  const db = getOfflineDB();
  const key = buildEntityKey(result.entityType, result.normalizedValue, result.providerCode);
  await db.highRiskEntities.put({
    key,
    entityType: result.entityType,
    normalizedValue: result.normalizedValue,
    providerCode: result.providerCode,
    riskLevel: 'RED',
    verifiedReportCount: result.verifiedReportCount,
    totalLossReported: result.totalLossReported,
    scamCategories: result.scamCategories ?? [],
    lastReportedAt: result.lastReportedAt ?? null,
    updatedAt: new Date().toISOString(),
  });
}

export async function lookupOffline(
  query: string,
  provider?: string,
): Promise<OfflineLookupOutput | null> {
  const normalized = normalizeEntity(query, provider);
  if (!normalized) {
    return null;
  }

  const db = getOfflineDB();
  const key = buildEntityKey(
    normalized.entityType,
    normalized.normalizedValue,
    normalized.providerCode,
  );
  const [record, meta] = await Promise.all([
    db.highRiskEntities.get(key),
    db.syncMeta.get(SYNC_META_ID),
  ]);

  if (record) {
    return {
      found: true,
      entityType: record.entityType,
      normalizedValue: record.normalizedValue,
      providerCode: record.providerCode,
      riskLevel: record.riskLevel,
      verifiedReportCount: record.verifiedReportCount,
      totalLossReported: record.totalLossReported,
      scamCategories: record.scamCategories,
      lastReportedAt: record.lastReportedAt,
      offline: true,
      syncedAt: meta?.lastSyncedAt ?? record.updatedAt,
    };
  }

  return {
    found: false,
    entityType: normalized.entityType,
    normalizedValue: normalized.normalizedValue,
    providerCode: normalized.providerCode,
    riskLevel: 'YELLOW',
    verifiedReportCount: 0,
    totalLossReported: 0,
    scamCategories: [],
    lastReportedAt: null,
    offline: true,
    syncedAt: meta?.lastSyncedAt ?? null,
  };
}
