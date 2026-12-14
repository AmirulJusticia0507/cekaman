
# TODO.md — Roadmap Implementasi CekAman

## Phase 1: Core Search Engine & PWA Shell (Minggu 1–2)

- [ ] Setup monorepo (`backend` Go + `frontend` Next.js PWA dengan Serwist + PostgreSQL 17 + Redis).
- [ ] Implementasi library `normalizer` identik di Go dan TypeScript beserta unit test (rekening, HP/WA, e-wallet, domain/APK).
- [ ] Migrasi database `entities`, `scam_reports`, `users`, `dispute_tickets`.
- [ ] Bangun halaman utama Next.js: kotak pencarian tunggal dengan tombol *One-Tap Paste* dan kartu hasil *Traffic Light* (Merah/Kuning/Hijau).
- [ ] Implementasi endpoint `GET /api/v1/lookup` dengan Redis caching dan rate limiting.

## Phase 2: Crowdsourced Reporting & Privacy Pipeline (Minggu 3–4)

- [ ] Integrasi Google OAuth2 untuk pelapor dan moderasi.
- [ ] Bangun fitur *Client-Side Canvas Blur Tool* di Next.js agar pelapor bisa menyensor nama/rekening pribadinya pada bukti transfer/chat sebelum upload.
- [ ] Implementasi endpoint `POST /api/v1/reports` + EXIF metadata stripper di Golang.
- [ ] Bangun dashboard Moderator untuk verifikasi laporan (`APPROVED` / `REJECTED`) dan pembaruan otomatis `risk_level` entitas.

## Phase 3: Offline Sync, Anti-Fitnah & Viral Loop (Minggu 5–6)

- [ ] Implementasi *Offline High-Risk Sync* ke IndexedDB (Dexie.js) agar pencarian tetap berjalan saat offline/sinyal lemah.
- [ ] Bangun fitur *Dynamic OpenGraph Image Generator* di Next.js agar saat tautan hasil cek dibagikan ke WhatsApp, muncul preview status aman/bahaya secara otomatis.
- [ ] Tambahkan formulir *Hak Jawab / Sanggahan* (`dispute_tickets`) dan tautan rujukan langsung ke `iasc.ojk.go.id` serta `cekrekening.id`.
