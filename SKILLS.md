
# SKILLS.md — Domain & Technical Capabilities

## 1. Entity Auto-Detection & Normalization Skill

- Mendeteksi otomatis jenis input pengguna tanpa memaksa pengguna memilih dropdown lebih dulu:
  - diawali `http://`, `https://`, atau mengandung TLD (`.com`, `.xyz`, `.apk`, `.id`, `.vip`) $\rightarrow$ `URL_DOMAIN`.
  - diawali `08`, `628`, `+62` dengan panjang 10–14 digit $\rightarrow$ `PHONE_WA` sekaligus kandidat `EWALLET` (DANA/OVO/GoPay/ShopeePay).
  - deretan angka 8–16 digit lainnya $\rightarrow$ `BANK_ACCOUNT`.

## 2. Evidence Privacy Redaction Pipeline Skill

- Sebelum gambar bukti disimpan ke storage publik, worker Golang (`image` / `disintegration` atau integrasi OCR) memproses metadata EXIF (menghapus GPS & info perangkat) serta menerapkan masker blur pada area sensitif yang ditandai pengguna di canvas Next.js sebelum unggah (*client-side blur brush* + *server-side EXIF strip*).

## 3. Offline Delta-Sync PWA Skill

- Endpoint `GET /api/v1/sync/high-risk?since=<timestamp>` mengirimkan daftar ringkas hash/nilai kanonik entitas berstatus `RED` terbaru dalam format kompak agar Service Worker Next.js dapat memperbarui IndexedDB di latar belakang tanpa menguras kuota pengguna.
