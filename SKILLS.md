# CekAman Domain Rules

## Entity detection and normalization

- Inputs beginning with HTTP(S), or clearly containing a hostname, are treated as URL/domain candidates. Parse with URL rules, lowercase the hostname, remove a trailing dot, and omit scheme, credentials, port, path, query, and fragment. Reject malformed hostnames rather than silently guessing.
- Phone inputs beginning with `08`, `628`, or `+62` are classified as `PHONE_WA` when they contain a valid Indonesian phone length after formatting characters are removed. Canonical form uses `62` and digits only (`0812…` becomes `62812…`).
- Phone-shaped inputs are not automatically classified as e-wallets. E-wallets are `EWALLET` only when an explicit recognized provider is supplied: `DANA`, `OVO`, `GOPAY`, `SHOPEEPAY`, or `LINKAJA`.
- Other numeric inputs of 8–16 digits are `BANK_ACCOUNT`; canonical form is digits only. A recognized bank provider may be supplied (`BCA`, `BRI`, `MANDIRI`, `BNI`, `BSI`, `CIMB`, `PERMATA`, `DANAMON`, `BTN`, `BTPN`, or `OCBC`). Never infer a provider from the account number alone.
- Go and TypeScript implementations share `shared/normalizer/fixtures.json` and return the same type, provider, and canonical value for each input.

## Evidence privacy

The `/laporkan` canvas tool accepts PNG/JPG/WebP images up to 15 MB, draws a strong blur over user-marked areas, supports undo/clear, and exports a new PNG in the browser. The original stays local in this tool and is never uploaded. Canvas export re-encodes the image without carrying source EXIF data. Client masking is assistance, not a trust boundary: the report API must still validate uploads and strip metadata server-side. Evidence remains private by default; only a moderator-reviewed, redacted derivative may be exposed in a future public feature.

## Offline high-risk data

Future sync returns a bounded timestamped snapshot/delta with only the fields required for local matching. Cached results show their freshness time. No full reporter details or evidence are synchronized.
