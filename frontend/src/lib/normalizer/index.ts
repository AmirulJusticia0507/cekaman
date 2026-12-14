export type EntityType = 'BANK_ACCOUNT' | 'EWALLET' | 'PHONE_WA' | 'URL_DOMAIN';

export interface NormalizedEntity {
  entityType: EntityType;
  normalizedValue: string;
  providerCode?: string;
}

const walletProviders = new Set(['DANA', 'OVO', 'GOPAY', 'SHOPEEPAY', 'LINKAJA']);
const bankProviders = new Set(['BCA', 'BRI', 'MANDIRI', 'BNI', 'BSI', 'CIMB', 'PERMATA', 'DANAMON', 'BTN', 'BTPN', 'OCBC']);
const domainLabelPattern = /^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$/;
const tldPattern = /^[a-z]{2,63}$/;

function normalizeDomain(input: string): string | null {
  let host = input;
  if (/^https?:\/\//i.test(input)) {
    try {
      const parsed = new URL(input);
      if (!parsed.hostname || parsed.username || parsed.password) return null;
      host = parsed.hostname;
    } catch {
      return null;
    }
  } else if (/[/?#@\\:]/.test(input)) {
    return null;
  }

  host = host.toLowerCase().replace(/\.$/, '');
  if (host.length === 0 || host.length > 253 || !host.includes('.') || /[^\x00-\x7F]/.test(host)) return null;
  const labels = host.split('.');
  if (labels.some((label) => label.length === 0 || label.length > 63 || !domainLabelPattern.test(label))) return null;
  const tld = labels[labels.length - 1];
  if (!tldPattern.test(tld) && !tld.startsWith('xn--')) return null;
  return host;
}

/** Mirrors backend/internal/normalizer. Phone values are e-wallets only when a provider is explicit. */
export function normalizeEntity(input: string, provider = ''): NormalizedEntity | null {
  const value = input.trim();
  if (!value) return null;

  const domain = normalizeDomain(value);
  if (domain) return { entityType: 'URL_DOMAIN', normalizedValue: domain };

  const providerCode = provider.trim().toUpperCase();
  if (providerCode && !walletProviders.has(providerCode) && !bankProviders.has(providerCode)) return null;

  let compact = value.replace(/[\s()-]/g, '');
  if (compact.startsWith('+')) {
    if (!compact.startsWith('+62')) return null;
    compact = compact.slice(1);
  }
  if (!/^\d+$/.test(compact)) return null;

  if (compact.startsWith('08') || compact.startsWith('628')) {
    const canonical = compact.startsWith('08') ? `62${compact.slice(1)}` : compact;
    if (canonical.length < 10 || canonical.length > 14) return null;
    return walletProviders.has(providerCode)
      ? { entityType: 'EWALLET', normalizedValue: canonical, providerCode }
      : { entityType: 'PHONE_WA', normalizedValue: canonical };
  }

  if (compact.length >= 8 && compact.length <= 16) {
    return walletProviders.has(providerCode)
      ? { entityType: 'EWALLET', normalizedValue: compact, providerCode }
      : { entityType: 'BANK_ACCOUNT', normalizedValue: compact, ...(providerCode ? { providerCode } : {}) };
  }
  return null;
}
