# 04 — Roadmap

Setiap fase menghasilkan binary yang bisa dijalankan. Fase berikutnya baru dimulai setelah kriteria selesai fase sebelumnya terpenuhi. Checklist fitur per controller lama ada di [audit-legacy.md](audit-legacy.md#checklist-fitur-parity).

**Untuk:** pengembangan. Hanya tersedia dalam bahasa Indonesia.

## F0 — Fondasi

Isi:
- Repo baru, `go.mod`, struktur folder sesuai [arsitektur-awal.md](arsitektur-awal.md).
- Config dari env, `slog`, graceful shutdown.
- Migrator (`PRAGMA user_version`) dan migrasi `0001_init.sql` (admin, settings).
- Login/logout admin (bcrypt + scs), middleware role, CSRF.
- Halaman settings dasar dan i18n (JSON lama).
- CI: `go vet`, `go test ./...`, dan cross-build `linux/arm64`, `linux/arm` (GOARM=7), `linux/amd64`.

Selesai jika:
- Binary jalan di STB, bisa login admin, dan bisa mengubah satu setting.
- CI hijau untuk ketiga arsitektur.

## F1 — Billing inti

Isi:
- CRUD pelanggan, paket (Hotspot/PPPoE/Balance, prepaid/postpaid), bandwidth, IP pool, router.
- Aktivasi dan perpanjangan paket, transaksi, saldo, voucher (generate, cetak dengan QR, aktivasi).
- Log aktivitas dan pencarian pelanggan.
- Job `clockGuard` dan `expiry` (driver masih `Dummy`).

Selesai jika:
- Unit test kalkulasi masa aktif mencakup Mins, Hrs, Days, Months, dan Period. Perilakunya dibandingkan dengan `system/autoload/Package.php`, termasuk akhir bulan dan tanggal 29–31.
- Unit test `clockGuard`: job `expiry` tidak berjalan saat jam mundur.
- Job `expiry` idempoten (ada test-nya).
- Semua uang tersimpan sebagai integer.

## F2 — Driver device MikroTik

Isi:
- Implementasi `Device` untuk `MikrotikHotspot` dan `MikrotikPPPoE` memakai `go-routeros`.
- Tes koneksi router dan status online/disconnect.
- Sinkronisasi profil bandwidth ke MikroTik.

Selesai jika:
- Test driver memakai fake RouterOS (server TCP lokal atau interface klien yang di-fake).
- Uji manual di satu MikroTik nyata (CHR atau perangkat fisik): aktivasi, expiry, dan disconnect.

## F3 — RADIUS built-in

Isi:
- Server auth (PAP, CHAP, MS-CHAPv2) dan accounting dengan `layeh.com/radius`.
- Manajemen NAS beserta secret per NAS.
- Atribut reply: rate limit dari bandwidth, sisa waktu (`Session-Timeout`), dan `Mikrotik-Rate-Limit`.

Selesai jika:
- Test auth memakai paket RADIUS hasil rekaman atau buatan.
- Uji manual: hotspot dan PPPoE MikroTik login via RADIUS ke STB.
- `radtest`/`radclient` berhasil untuk PAP dan CHAP.

## F4 — Portal pelanggan & pembayaran

Isi:
- Login pelanggan, dashboard, riwayat, ganti password.
- Registrasi mandiri dengan OTP via WA/SMS.
- Order paket, interface `PaymentGateway`, dan **satu gateway pertama: Tripay** (lihat [README](README.md)).
- Notifikasi Telegram, WA/SMS via URL gateway, dan SMTP.
- Outgoing webhook per event.

Selesai jika:
- Alur order sampai pembayaran sampai aktivasi otomatis berhasil di sandbox gateway.
- Callback dengan signature salah ditolak (ada test-nya).

## F5 — Pelengkap

Isi:
- Laporan transaksi, export CSV, halaman print (invoice dan laporan).
- Dashboard dengan widget tetap: pendapatan bulanan, pelanggan aktif/expired, stok voucher.
- Peta pelanggan dan ODP, kupon, custom field, inbox dan pesan massal, halaman statis.
- Job `reminder` dan `backup`.

Selesai jika:
- Checklist parity di [audit-legacy.md](audit-legacy.md) terpenuhi untuk semua baris kecuali `Tunda` dan non-goal.

## F6 — Migrasi data & rilis

Isi:
- Perintah `nuxbill import --mysql-dsn=...` yang membaca DB PHPNuxBill lama dan menulis ke SQLite baru:
  - harga (`varchar`) dikonversi ke integer, dan baris yang gagal dikonversi dilaporkan
  - `expiration` + `time` digabung menjadi `expires_at` dengan timezone dari setting lama
  - secret pelanggan dienkripsi
  - password admin ditandai `legacy_sha1`
- Laporan hasil import: jumlah baris per tabel, baris yang dilewati, dan alasannya.
- Uji paralel: impor data nyata, lalu bandingkan daftar pelanggan aktif dan tanggal expiry dengan sistem lama.
- Paket rilis: binary per arsitektur, unit systemd, script install, dan panduan instalasi STB (termasuk NTP dan backup).

Selesai jika:
- Import data nyata tanpa selisih jumlah pelanggan aktif dan tanggal expiry.
- Instalasi bersih di STB mengikuti panduan berhasil dalam waktu kurang dari 15 menit.

## Tidak dikerjakan / ditunda

| Item | Status | Alasan |
|---|---|---|
| Plugin manager runtime | Tidak di-port | Diganti dengan interface yang dikompilasi dan webhook |
| Theme engine / `ui_custom` | Tidak di-port | Satu tema. Branding cukup lewat logo dan nama usaha |
| Online updater | Diubah: dikerjakan | `gobill update` mengunduh rilis, memeriksa tanda tangan ed25519 dan checksum, lalu mengganti binary. Ada `gobill rollback`. Tidak lewat UI web |
| Face detection | Tunda | Dipakai sedikit dan butuh library berat |
| Driver MikroTik VPN | Tunda | Menunggu permintaan pengguna |
| Endpoint `rlm_rest` kompatibel FreeRADIUS | Diubah: dikerjakan | `/radius.php` agar konfigurasi FreeRADIUS lama tetap jalan saat migrasi. Lihat `docs/id/freeradius-rest.md` |
| PostgreSQL | Tunda | SQLite cukup. Lihat ADR |
| Windows / shared hosting | Tidak didukung | Non-goal |

## Menuju v1.0.0

- **Tanggal:** 2026-11-14
- **Prinsip:** v1.0.0 adalah janji kompatibilitas. Sesudahnya, perubahan yang memutus skema, nama pengaturan, atau kontrak API hanya boleh di v2. Jadi semua perubahan seperti itu selesai sebelum v1.0.0.

Tiap versi minor punya satu tema. Perbaikan di antaranya keluar sebagai patch (`0.x.y`). Tiap minor dipakai di STB beberapa hari sebelum minor berikutnya dimulai. Perubahan uang dan tanggal butuh rencana dan test migrasi sendiri.

| Versi | Tema | Isi |
|---|---|---|
| v0.4.0 | WA stabil | Tampilan balasan WA (tebal, format Rupiah, baris kosong). Bot dipakai sehari-hari tanpa masalah. |
| v0.5.0 | Lepas struktur PHP | Pengaturan bertipe dan nama key baru, kunci terjemahan pendek, template notifikasi `text/template`, hapus `/radius.php`. Lihat [lepas-phpnuxbill.md](lepas-phpnuxbill.md) poin 1, 3, 4, 6. |
| v0.6.0 | Uang dan tanggal | Saldo sebagai ledger, model masa aktif baru, tabel invoice pascabayar, bukti bayar PDF. Backlog kuota: #45, #46, #47. |
| v0.7.0 | Operasional | Tiket gangguan, penagihan bertahap (pengingat, isolir, putus), laporan keuangan (#40), FUP (#27), retensi log (#48), admin di HP (#37). |
| v0.8.0 | API dan kanal | API v1 tulis, OpenAPI dibekukan. Telegram dua arah. WhatsApp Business API resmi sebagai opsi. |
| v0.9.0 | Kandidat rilis | MCP dan asisten admin (beta, mati bawaan). Lalu pembekuan fitur: hanya perbaikan. |
| v1.0.0 | Stabil | Semua kriteria di bawah terpenuhi. |

### Kanal pesan

| Kanal | Untuk | Catatan |
|---|---|---|
| GOWA | Pelanggan, biaya nol | Akun tidak resmi, ada risiko blokir. Prefix `#`, jeda, dan status mengetik menekan risiko itu. |
| Telegram | Admin dan teknisi | API resmi dan gratis, tanpa risiko blokir. Tombol inline untuk menu dan konfirmasi. Pengirim dikenali lewat "Bagikan kontak" atau kode dari portal, lalu `chat_id` disimpan. Kanal pertama untuk asisten LLM. |
| WhatsApp Business API | Operator dengan banyak pelanggan | Resmi dan berbayar lewat penyedia. Opsi, bukan bawaan. |

Ketiganya memakai layanan `chat` yang sama: tool, peran, dan konfirmasi tidak berubah per kanal.

### Asisten LLM

- LLM hanya memilih tool. Ia tidak menyentuh database langsung. Batas peran ditegakkan oleh tool.
- Perintah yang mengubah data tetap butuh konfirmasi, dan LLM tidak bisa melewatinya.
- Data pelanggan dikirim ke penyedia LLM. Fitur mati bawaan, dan hal ini disebut terang di pengaturan.
- Admin dulu, lewat MCP dan Telegram. Pelanggan menyusul setelah biaya dan batas per pelanggan jelas.
- Mode perintah `#` tetap ada sebagai jalur murah dan pasti.

### Keputusan UI

- **Tanggal:** 2026-12-05
- UI bawaan tetap memakai template Go, Tailwind, dan htmx. Tidak ada frontend terpisah.
- Aplikasi lain, misalnya aplikasi HP, dibuat di proyek lain di atas API v1.
- Ukuran UI bawaan: status langsung terlihat, tugas harian sedikit klik, nyaman di HP.
- Kartu memakai radius 8 px dan kontrol 6 px. Tinggi mengikuti variabel density.
- Grafik mengikuti bentuk datanya. Deret waktu panjang memakai line. Perbandingan dan titik sedikit memakai bar. Satu nilai terhadap batas memakai progress bar.
- Tidak ada strip "Perlu perhatian" di dashboard. Masalah ditandai di kartunya sendiri.
- Limit kecepatan hotspot berlaku per perangkat. Opsi bagi rata lewat CoA baru dibuat jika ada permintaan.

### Kriteria v1.0.0

- Semua isi v0.5.0 sampai v0.8.0 selesai.
- Impor data PHPNuxBill sungguhan tanpa selisih jumlah pelanggan aktif dan tanggal kedaluwarsa.
- Instalasi bersih di STB mengikuti panduan selesai dalam kurang dari 15 menit.
- Latihan restore dari backup harian dan dari salinan rclone berhasil.
- Update langsung dari v0.4 ke v1.0 berhasil, begitu juga rollback.
- Benchmark accounting di perangkat ARM tercatat (#12).
- Audit keamanan ulang setelah API tulis dan kanal pesan selesai.
- Private vulnerability reporting di GitHub aktif.

## Lihat juga

- [README](README.md)
- [audit-legacy](audit-legacy.md)
- [arsitektur-awal](arsitektur-awal.md)
- [lepas-phpnuxbill](lepas-phpnuxbill.md)
