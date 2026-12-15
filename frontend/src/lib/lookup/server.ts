import { normalizeEntity, type EntityType } from '../normalizer';

export type RiskLevel = 'GREEN' | 'YELLOW' | 'RED';

export interface PublicLookupSummary {
  found: boolean;
  entityType: EntityType;
  normalizedValue: string;
  providerCode?: string;
  riskLevel: RiskLevel;
  verifiedReportCount: number;
  totalLossReported: number;
  scamCategories: string[];
  lastReportedAt: string | null;
}

export async function fetchPublicLookup(
  rawQuery: string,
  rawProvider?: string,
): Promise<PublicLookupSummary | null> {
  const normalized = normalizeEntity(rawQuery, rawProvider);
  if (!normalized) {
    return null;
  }

  const fallback: PublicLookupSummary = {
    found: false,
    entityType: normalized.entityType,
    normalizedValue: normalized.normalizedValue,
    providerCode: normalized.providerCode,
    riskLevel: 'YELLOW',
    verifiedReportCount: 0,
    totalLossReported: 0,
    scamCategories: [],
    lastReportedAt: null,
  };

  const apiOrigin = process.env.API_URL || 'http://localhost:8080';
  const params = new URLSearchParams({ q: rawQuery });
  if (rawProvider) {
    params.set('provider', rawProvider);
  }

  try {
    const controller = new AbortController();
    const timer = setTimeout(() => controller.abort(), 3000);
    try {
      const response = await fetch(`${apiOrigin}/api/v1/lookup?${params.toString()}`, {
        headers: { Accept: 'application/json' },
        cache: 'no-store',
        signal: controller.signal,
      });
      if (!response.ok) {
        return fallback;
      }
      return (await response.json()) as PublicLookupSummary;
    } finally {
      clearTimeout(timer);
    }
  } catch {
    return fallback;
  }
}
