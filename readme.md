
# CekAman — Crowdsourced Pre-Transfer Scammer & Phishing Radar (PWA)

Mesin pencari instan berbasis Progressive Web App (PWA) untuk memverifikasi reputasi nomor rekening bank, e-wallet, nomor WhatsApp, dan tautan APK/situs web dalam waktu < 3 detik sebelum melakukan transfer dana.

## Fitur Utama

1. **Universal Single-Box Search (< 100ms Response)**
   - Otomatis mendeteksi tipe kueri (*auto-classifier*): Nomor Rekening Bank, Nomor HP/WhatsApp (`+62`/`08`), E-Wallet, atau URL/Domain Phishing.
   - Menampilkan **Traffic Light Risk Score**:
     - **HIJAU (Terverifikasi / Belum Pernah Dilaporkan & Whitelisted)**
     - **KUNING (Belum Ada Data / Waspada Akun Baru)**
     - **MERAH (Terindikasi Penipuan — disertai jumlah laporan, modus, & cuplikan bukti tersensor)**
2. **Offline-First High-Risk Cache (PWA)**
   - Menyimpan daftar *top 10.000* entitas penipu paling aktif di **IndexedDB** perangkat agar pencarian darurat tetap berjalan meski sinyal seluler di lokasi transaksi lemah.
3. **Mekanisme Anti-Fitnah & Bukti Terverifikasi**
   - Setiap laporan wajib melampirkan bukti mutasi transfer atau tangkapan layar percakapan yang otomatis melewati pipeline **Auto-Blur PII** (menyamarkan data sensitif pelapor) dan moderasi berjenjang sebelum mengubah status entitas menjadi Merah.
4. **Rujukan Resmi Terintegrasi**
   - Satu ketuk untuk meneruskan laporan ke kanal resmi pemblokiran **IASC OJK (`iasc.ojk.go.id`)** dan **CekRekening Komdigi (`cekrekening.id`)**.

## Tech Stack

- **Backend**: Go (Golang 1.23+), Clean Architecture, Redis (Caching & Rate Limiter)
- **Frontend**: Next.js (App Router), TypeScript, Tailwind CSS, Serwist (Service Worker), Dexie.js (IndexedDB)
- **Database**: PostgreSQL 17 (`pg_trgm` untuk fuzzy search & `JSONB` untuk metadata bukti)
