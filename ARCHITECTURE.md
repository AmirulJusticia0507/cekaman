
# System Architecture — CekAman

## 1. Arsitektur Tingkat Tinggi

Sistem dirancang dengan pola **Read-Heavy Optimized Modular Monolith** di Golang. Rasio pembacaan (pencarian sebelum transfer) dibanding penulisan (laporan masuk) diperkirakan 500:1, sehingga jalur pencarian diisolasi dari beban pemrosesan gambar bukti.

```text
[Next.js PWA Client]
  ├── Local IndexedDB Cache (Top 10k Active Scammers - Delta Sync)
  └── HTTPS REST API
       │
       ▼
[Golang API Edge]
  ├── Rate Limiter & Anti-Scraping Shield (Redis Token Bucket)
  ├── Query Normalizer (Strip spasi/tanda hubung, normalisasi +62/08, ekstrak root domain)
  │
  ├──► [Fast Search Engine] ──► Redis Cache ──► PostgreSQL (Hash + Trigram Index)
  ├──► [Crowdsourced Report Pipeline] ──► Object Storage (S3/MinIO) + Async Image Redactor
  └──► [Community & Moderator Verification Engine] ──► Risk Score Recalculator
```



2. Alur Normalisasi & Pencarian 3 Detik
   Input Normalization (Client & Server):

Input "0812-3456-7890" atau "+62 812 3456 7890" dinormalisasi ke format kanonik 6281234567890.

Input rekening "123 456 7890" dibersihkan menjadi digit murni "1234567890".

Input URL "https://undangan-nikah-apk.xyz/download?id=1" diekstrak host-nya menjadi "undangan-nikah-apk.xyz".

Lookup Priority:

Cek IndexedDB lokal (0–15ms)
→
→ jika tidak ada atau butuh data terbaru, tembak GET /api/v1/lookup?q=... ke Golang (Redis hit < 5ms, PostgreSQL index hit < 20ms).

Kalkulasi Skor Risiko (Deterministic Rule):

RED (High Risk): Minimal 2 laporan terverifikasi dari akun pelapor berbeda (dengan bukti mutasi/chat valid), ATAU 1 laporan terverifikasi dengan bukti mutasi bank sah + kecocokan nama penerima.

YELLOW (Caution / Unverified Report): Baru ada 1 laporan dalam antrean moderasi, atau entitas belum memiliki riwayat transaksi sama sekali di database.

GREEN (Safe / Whitelisted): Entitas bisnis/merchant terverifikasi atau memiliki histori transaksi bersih terkonfirmasi tanpa laporan sengketa.

3. Arsitektur Anti-Fitnah & Keamanan Hukum (UU ITE Compliance)
   Agar platform tidak disalahgunakan untuk menjatuhkan kompetitor bisnis (review bombing / pencemaran nama baik):

Identity Accountability: Pelapor wajib login (Google OAuth + verifikasi OTP WhatsApp) dan identitas pelapor dienkripsi di database (hanya dibuka untuk aparat penegak hukum jika ada permintaan resmi).

Mandatory Proof: Laporan tanpa tangkapan layar bukti transfer/percakapan otomatis ditolak.

Dispute / Hak Jawab Mechanism: Pemilik rekening/nomor yang merasa difitnah dapat mengajukan banding/sanggahan dengan melampirkan bukti penyelesaian transaksi atau kronologi resmi.
