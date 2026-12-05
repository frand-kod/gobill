# Catatan: lepas dari struktur PHPNuxBill

- **Status:** Catatan, belum dijadwalkan
- **Tanggal:** 2026-11-14

Bug PHPNuxBill sudah diperbaiki. Lihat `docs/draf/phpnuxbill-decisions.md`. Skema inti juga sudah bersih. Yang tersisa adalah bentuk dan konvensi PHP di sekitar inti. Catatan ini mendaftar bagian itu.

Di luar catatan ini: M10 (API tulis, OpenAPI, MCP), tabel invoice pascabayar, dan v0.4.0.

## 1. Pengaturan bertipe

**Sekarang:** sekitar 85 key dibaca langsung lewat `st["..."]`. Sebanyak 28 key memakai nama PHP, misalnya `alt_wga_*`, `wa_url`, `notif_*`, `user_notification_*` dan `enable_balance`. Boolean disimpan sebagai `"yes"`/`"no"`.

**Arah:**
- Satu struct `Config` yang dibaca sekali dari tabel `settings`.
- Nama key baru yang jelas, misalnya `wa.gowa.url`.
- Boolean disimpan sebagai bool.
- Nama lama diterjemahkan sekali di importer dan di satu migrasi.

**Untung:** salah ketik key ketahuan saat compile. Form Pengaturan bisa dibuat dari struct.

## 2. Saldo sebagai ledger

**Sekarang:** top-up saldo adalah paket dengan tipe `Balance`, dan transaksinya juga bertipe `Balance`. Laporan, paket dan subscription harus selalu mengecualikan tipe ini.

**Arah:**
- Tabel `wallet_ledger` dengan debit, kredit dan referensi.
- Saldo adalah hasil hitung dari ledger.
- Tipe `Balance` dihapus dari `plans` dan `transactions`.
- Pola sama dengan `agent_ledger`.

**Hati-hati:** ini menyentuh uang. Butuh rencana dan test migrasi sendiri. Kerjakan setelah v0.4.0.

## 3. Kunci terjemahan pendek

**Sekarang:** kunci i18n adalah kalimat Inggris utuh, gaya `Lang::T`. Teks Inggris yang berubah memutus terjemahannya. Contohnya keterangan "Answer WhatsApp commands" di v0.3.8.

**Arah:**
- Kunci berupa ID pendek, misalnya `wa.inbound.hint`.
- Cek di CI: tidak ada kunci yang hilang atau yatim.

## 4. Template notifikasi

**Sekarang:** placeholder gaya PHP, misalnya `[[name]]` dan `[[bills]]`, diganti dengan string replace.

**Arah:**
- `text/template` dengan data bertipe.
- Template dicek saat disimpan, jadi placeholder yang salah ketahuan.
- Template bisa memakai kondisi, misalnya "tampilkan tagihan kalau ada".
- Template lama dikonversi sekali saat migrasi dan saat impor.

## 5. Model masa aktif

**Sekarang:** validity unit `Period`, mulai pukul 23:59:00, dan tanggal tagih bawaan 20. Bug-nya sudah diperbaiki, tapi modelnya masih model PHP.

**Arah:**
- Dua jenis saja: durasi (menit, jam, hari, bulan) dan siklus tagih (tanggal tetap tiap bulan).
- Jam berakhir bisa diatur.

**Hati-hati:** ini menyentuh tanggal dan uang. Butuh rencana dan test migrasi sendiri. Kerjakan setelah v0.4.0.

## 6. Jembatan lama

**Hapus `POST /radius.php`.** Rute ini hanya alias PHPNuxBill untuk `POST /radius/rest`, dengan handler yang sama. Pengguna FreeRADIUS cukup mengganti `connect_uri` ke `/radius/rest`.

Yang ikut berubah:
- `internal/web/public/routes.go`: rute, `OriginBypass`, dan teks peringatan di log.
- `internal/web/public/radius_rest.go`: `IsRadiusRest`.
- `internal/metrics/metrics.go`: keterangan `radius_rest_forbidden_total`.
- Komentar di `internal/web/server.go`, `internal/app/app.go` dan `internal/web/public/handlers.go`.
- Test yang memanggil `/radius.php`.
- Docs id/en: freeradius-rest, configuration, installation, migration-phpnuxbill, monitoring dan security, plus README.
- CHANGELOG: catat sebagai perubahan yang memutus kompatibilitas, dengan cara pindah.

**Tetap dipertahankan:**
- **Login sha1.** Ini bagian dari impor data. Admin hasil impor login sekali, langsung dipaksa ganti password, lalu pindah ke bcrypt. Tanpa ini semua admin hasil impor harus di-reset manual.
- **`wa_url` GET.** Dipakai untuk gateway lain seperti Fonnte dan Wablas, bukan hanya warisan PHP.

## Urutan yang disarankan

1. Nomor 6, karena kecil.
2. Nomor 1, karena paling berdampak dan memudahkan nomor 4.
3. Nomor 3, karena murah dan mencegah terjemahan putus.
4. Nomor 4.
5. Nomor 2 dan 5, setelah v0.4.0, masing-masing dengan rencana sendiri.
