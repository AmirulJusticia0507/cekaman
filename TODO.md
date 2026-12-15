# CekAman Implementation Roadmap

Items are executed in order. Each checkbox represents a separately reviewable task.

## Phase 1: Core Search Engine and PWA Shell

- [x] Set up the monorepo (`backend` Go, `frontend` Next.js PWA with Serwist, PostgreSQL 17, and Redis).
- [x] Implement identical Go and TypeScript normalizers, with unit tests for bank accounts, phone/WhatsApp, e-wallet provider input, and domains/URLs.
- [x] Add PostgreSQL migrations for `entities`, `users`, `scam_reports`, and `dispute_tickets`.
- [x] Build the Next.js home page with a single search box, one-tap paste, and a traffic-light result card.
- [x] Implement `GET /api/v1/lookup` with Redis caching and rate limiting.

## Phase 2: Crowdsourced Reporting and Privacy Pipeline

- [x] Integrate Google OAuth2 for reporters and moderators.
- [x] Build a client-side canvas blur tool so reporters can mask personal names/account numbers in evidence before upload.
- [x] Implement `POST /api/v1/reports` and server-side EXIF metadata stripping in Go.
- [x] Build a moderator dashboard for approving/rejecting reports and atomically recalculating entity risk.

## Phase 3: Offline Sync, Right of Reply, and Sharing

- [x] Implement offline high-risk sync to IndexedDB (Dexie.js) for searches without connectivity or with weak signal.
- [x] Build dynamic Open Graph images in Next.js so shared result links show the current risk status.
- [x] Add a right-of-reply/dispute form (`dispute_tickets`) and direct references to `iasc.ojk.go.id` and `cekrekening.id`.

## Phase 4: Online Threat Checks

- [x] Add optional Google Web Risk lookups for domains, clearly separate threat intelligence from community report risk, and document safe email assessment limitations.

## Phase 5: Dispute Evidence Upload

- [x] Allow optional JPG/PNG proof uploads in right-of-reply submissions, sanitize metadata server-side, and keep uploaded files private.

## Phase 6: CAPTCHA Protection

- [x] Integrate Google reCAPTCHA v2 into dispute submissions, render the public site key in the frontend, and verify tokens server-side before accepting submissions.

## Phase 7: Vercel Frontend Deployment

- [x] Add a Google-branded sign-in control and document Vercel frontend environment, backend rewrite, and OAuth callback settings.
