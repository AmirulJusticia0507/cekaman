
---

### 5. `DESIGN.md`

```markdown
# Database Schema & UX Design — CekAman

## 1. Skema Tabel Utama (PostgreSQL 17)

### A. `entities` (Katalog Nomor Rekening, HP, E-Wallet, Domain)
- `id (UUID PRIMARY KEY)`
- `entity_type (VARCHAR)`: `BANK_ACCOUNT | EWALLET | PHONE_WA | URL_DOMAIN`
- `normalized_value (VARCHAR NOT NULL)`: Nilai kanonik terindeks unik bersama `entity_type` & `provider_code`
- `provider_code (VARCHAR NULLABLE)`: Kode bank (`BCA`, `BRI`, `MANDIRI`, `DANA`, `GOPAY`, `UNKNOWN`)
- `reported_account_name (VARCHAR)`: Nama pemilik rekening/akun yang muncul saat transfer
- `risk_level (VARCHAR)`: `GREEN | YELLOW | RED`
- `verified_report_count (INT DEFAULT 0)`
- `total_loss_reported (BIGINT DEFAULT 0)`
- `scam_categories (TEXT[])`: Array modus (`JASTIP`, `BARANG_SECOND`, `PHISHING_APK`, `INVESTASI_BODONG`, `LOWONGAN_PALSU`)
- `last_reported_at (TIMESTAMPTZ)`
- `created_at (TIMESTAMPTZ)`

### B. `scam_reports` (Laporan Warga)
- `id (UUID PRIMARY KEY)`
- `entity_id (UUID REFERENCES entities(id))`
- `reporter_user_id (UUID REFERENCES users(id))`
- `incident_date (DATE)`
- `loss_amount (BIGINT DEFAULT 0)`
- `scam_category (VARCHAR)`
- `chronology (TEXT)`
- `evidence_urls (JSONB)`: Daftar URL gambar bukti yang sudah di-blur PII-nya
- `moderation_status (VARCHAR)`: `PENDING | APPROVED | REJECTED | DISPUTED`
- `moderator_id (UUID NULLABLE)`
- `moderator_note (TEXT NULLABLE)`
- `created_at (TIMESTAMPTZ)`

### C. `users` & `dispute_tickets`
- `users`: `id`, `google_sub`, `email_hash`, `encrypted_phone`, `reputation_score (INT)`, `role (USER | MODERATOR | ADMIN)`, `is_banned (BOOLEAN)`.
- `dispute_tickets`: `id`, `entity_id`, `claimant_name`, `claimant_contact`, `rebuttal_chronology`, `rebuttal_proof_urls (JSONB)`, `status (OPEN | RESOLVED_CLEARED | RESOLVED_UPHELD)`.

## 2. Desain UX/UI (Zero-Distraction Search)
- **Layar Utama (Home)**:
  - Latar bersih dengan **1 Kotak Pencarian Besar** di tengah layar (*auto-focus*, tombol *"Tempel / Paste"* satu ketuk di dalam kotak input).
  - Tanpa artikel berita panjang atau banner yang memperlambat *First Contentful Paint*.
- **Layar Hasil (Result Card)**:
  - Banner warna penuh di bagian atas kartu:
    - **Merah Menyala**: *"WASPADA! Terindikasi Penipuan (14 Laporan Terverifikasi)"* + Total Kerugian Terlapor + Modus Utama.
    - **Kuning Amber**: *"BELUM ADA DATA — Tetap Waspada & Gunakan Rekening Bersama"*.
    - **Hijau Emerald**: *"TERVERIFIKASI AMAN — Akun Terdaftar Resmi"*.
  - Galeri bukti ter-blur (hanya menampilkan bagian nominal/chat modus tanpa membocorkan nama/nomor rekening pelapor).
  - Tombol aksi cepat: **"Bagikan Hasil ke WhatsApp"** dan **"Laporkan Nomor Ini"**.
6. AGENTS.md (Aturan Teknis untuk AI Coding Assistant)
Markdown


# AGENTS.md — Engineering Rules for CekAman

## Tech Stack & Performance Targets
- **Backend**: Go 1.23+, gunakan `pgx/v5` untuk koneksi PostgreSQL dan `go-redis/v9` untuk caching. Endpoint `/api/v1/lookup` wajib merespons di bawah **50ms** (P95).
- **Frontend**: Next.js App Router, gunakan **Serwist** untuk Service Worker PWA dan **Dexie.js** untuk sinkronisasi cache offline top scammers.
- **Database**: PostgreSQL 17. Wajib membuat composite index `UNIQUE (entity_type, provider_code, normalized_value)` pada tabel `entities`.

## Security & Domain Invariants
1. **No Raw PII Exposure**: API publik `GET /api/v1/lookup` tidak boleh pernah mengembalikan ID pelapor, nomor HP pelapor, atau gambar bukti mentah yang belum diproses oleh *redaction worker*.
2. **Idempotent Normalization**: Fungsi `NormalizeEntity(input string)` di Go dan TypeScript harus menghasilkan output yang 100% identik untuk nomor telepon (`08xx` $\rightarrow$ `628xx`), rekening bank (hanya angka), dan domain (lowercase tanpa protokol/path).
3. **Anti-Spam & Anti-Brigading**: Satu `reporter_user_id` hanya boleh mengirimkan maksimal **1 laporan** per `entity_id`. Laporan baru dari user dengan `reputation_score < 10` wajib berstatus `PENDING` sampai disetujui moderator.
4. **Atomic Risk Recalculation**: Setiap perubahan `moderation_status` pada `scam_reports` wajib menghitung ulang `verified_report_count`, `total_loss_reported`, dan `risk_level` pada tabel `entities` dalam satu transaksi SQL (`pgx.Tx`).
```
