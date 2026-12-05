# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the project uses
[Semantic Versioning](https://semver.org/).

Versions 0.x mean pre-1.0: breaking changes may happen in minor versions.

## [Unreleased]

## [0.3.9] - 2026-12-05

### Changed

- **Dashboard.** Four large cards: income now against the same span of the last period, active customers, online with throughput, and routers. The server time shows under the title. The customer list has roomier rows. Sales show 6 months with the current month marked. The activity log starts collapsed.
- **Online sessions.** Each session is a two-line row with its speed against the plan limit. A badge marks logins with several sessions. Chips filter by NAS, Hotspot, PPPoE and stale. The list is sorted by speed. A button pauses the refresh.
- **Usage charts.** 7 days show bars split into download and upload. 30 days show a line chart of both. Daily averages are compared with the previous window.
- **System status.** Cards use the dashboard style. Cards with a problem come first. Every counter says its time window.
- Cards have 8 px corners and controls 6 px. Heights follow the density setting.

### Fixed

- The dashboard Active and Expired numbers count customers. Expired counted old subscription rows, so it could be higher than the number of customers.

## [0.3.8] - 2026-11-13

### Changed

- WhatsApp commands now work in the bot's own "message yourself" chat, so an admin who uses the bot number can check gobill from the same phone. Other own messages are still ignored.
- The "Answer WhatsApp commands" hint now tells about the `#` prefix.

## [0.3.7] - 2026-11-13

### Changed

- WhatsApp commands must start with `#`, `/` or `!`, for example `#cek`. Other messages are ordinary chat and get no reply, also from unknown numbers. A bare confirmation code still works. Replies wait 1-8 seconds and show "typing..." first, so the number looks less like a bot to WhatsApp.

## [0.3.6] - 2026-11-13

### Keamanan

- **Go 1.26.11**: memperbaiki GO-2026-6859 di `net/http` standard library.
- **Tebakan voucher tidak lagi mengunci NAS.** Kegagalan voucher per NAS kini hanya memberi peringatan di log. Sebelumnya semua login di NAS itu ditolak.
- **Kunci akun RADIUS tidak membuka siapa yang ada.** User yang terkunci karena password salah berkali-kali menerima pesan yang sama dengan password salah. Kejadiannya dicatat di log.
- **Batas percobaan dipesan sebelum menebak.** Request paralel tidak bisa lagi melewati batas.
- **Transfer saldo dan kirim ke teman di portal membatasi pencarian penerima.** Nama pelanggan tidak bisa ditebak beruntun.
- **Menyalakan, mematikan, atau mereset 2FA mengakhiri sesi admin lain.**
- **`radius_rest_secret` minimal 16 karakter.**
- **Header skema dari proxy hanya dipercaya dari proxy tepercaya.**
- **Impor memberi peringatan untuk voucher pendek yang belum terpakai.** Kode pendek mudah ditebak.

### Perbaikan

- **Isolasi yang lewat batas waktu tidak lagi menumpuk.** Jika job belum menutup isolasi lama, isolasi baru menutupnya (alasan `expired`) sehingga customer hanya punya satu isolasi terbuka.
- **Isolasi yang dilewati tidak lagi membuat plan Isolir.**
- **Rule RouterOS memakai nama address-list `isolir` saat isiannya kosong.** Sebelumnya rule berisi `src-address-list=` kosong, sementara RADIUS mengirim `isolir`.
- **Gerbang web isolir mengikuti definisi "terisolir" yang sama dengan RADIUS.** Isolasi harus berjalan dan Isolir harus aktif.
- **Hari isolir negatif kini dibaca 30 hari, bukan "sampai bayar".** Isi `0` untuk sampai bayar.
- **Allow-list menolak host berawalan atau berakhiran `-`.** Alamat IPv4 mentah tetap boleh, tetapi hanya masuk address-list, tanpa rule `tls-host`.

### Fitur

- **Perintah WhatsApp lewat GOWA.** Bawaannya mati. Nyalakan `wa_inbound` dan isi `alt_wga_webhook_secret` di Pengaturan > Integrasi. Endpoint `POST /wa/inbound` memeriksa tanda tangan `X-Hub-Signature-256`. Lihat `docs/id/integrations.md`.
  - Pelanggan: `cek`, `tagihan`, `kuota`, `paket`, `bayar` (link bayar gateway, sama dengan portal), `gangguan` (diagnosis akun, laporan ke admin bila tak ada penyebab), dan menu angka lewat `bantuan` atau `menu`. Perintah boleh diawali `/`.
  - Admin: `cari`, `isolir`, `ringkasan`, `info`, `jatuhtempo`, `router`. `perpanjang` dan `putus` butuh kode konfirmasi 6 digit yang berlaku 5 menit.
  - Admin yang nomornya juga dipakai satu pelanggan bisa memakai perintah pelanggan untuk akunnya sendiri.
  - Fitur ini belum diuji dengan GOWA sungguhan. Laporkan jika ada pesan yang tidak dibalas.
- **API v1 (baca saja).** `GET /api/v1/{me,customers,subscriptions,plans,routers,nas,radius/sessions}` dengan token bearer `gbt_…`. Bawaannya mati. SuperAdmin menyalakan API, mengatur peran per grup, dan membuat token di `/admin/api`. Batas 120 request per menit per token.

### Perubahan

- **Menyimpan setting Isolir memberi peringatan** jika plan Isolir dijual atau bukan plan RADIUS. Simpan tetap berhasil.
- **`gobill update` menolak file unduhan di atas 200 MiB.** Biner rilis hanya sekitar 20 MiB.
- **Variabel baru `GOBILL_JOBS`.** Isi `0` untuk mematikan job latar di satu proses.
- **Kode dipecah per modul.** Tidak ada perubahan perilaku. Aturan import antar paket dicek di CI dengan depguard.

## [0.3.5] - 2026-11-09

### Perbaikan

- **Panel Recharge tidak lagi menampilkan "0 B" untuk paket MikroTik.** Pemakaian hanya dicatat lewat accounting RADIUS. Untuk paket non-RADIUS, baris pemakaian kini disembunyikan.
- **Paket dengan batas waktu saja kini juga menampilkan data terpakai** di panel Recharge.

## [0.3.4] - 2026-11-09

### Perbaikan

- **Print dan Export CSV di laporan kini memakai periode yang dipilih.** Sebelumnya tanda `=` dan `&` di link ikut di-escape. Akibatnya filter hilang, dan Print selalu menampilkan laporan harian hari ini. Link Export usage CSV juga diperbaiki.
- **Laporan bisa difilter ke transaksi RADIUS dan Balance.** Transaksi RADIUS tidak punya router, jadi dulu tidak bisa dipilih. Filter router kini punya "RADIUS (tanpa router)" dan "Balance". Di tabel, router kosong tampil sebagai RADIUS.
- **Role Report tidak lagi melihat link invoice yang berujung 403.** Nomor invoice tampil sebagai teks biasa.
- **Rentang tanggal terbalik di Period Report ditukar otomatis.** Dulu hasilnya kosong.
- **Filter metode di laporan kini berupa pilihan.** Isinya metode yang pernah tercatat, ditambah Agent - Deposit. Link lama dengan `?method=` tetap jalan.

### Perubahan

- **Tampilan cetak laporan dirancang ulang untuk A4 hitam putih.** Ada nama dan alamat perusahaan, periode, filter yang aktif, waktu dan nama pencetak, ringkasan (total, jumlah, rata-rata), rekap per tipe dan metode, lalu rincian dengan baris total dan kolom tanda tangan. Kolom Expires On dihapus. Judul tabel diulang di tiap halaman.
- **Panel ringkasan di halaman Recharge menampilkan pemakaian paket aktif.** Isinya data atau waktu yang terpakai dari batas paket. Angkanya sama dengan yang dipakai RADIUS untuk memblokir. Paket tanpa batas menampilkan pemakaian sejak paket dimulai. Jika kuota habis, tertulis "Kuota habis".
- **Tombol Recharge di atas halaman customer kini hanya tampil di layar kecil.** Di desktop, kotak Recharge Account sudah terlihat di halaman yang sama.

## [0.3.3] - 2026-11-09

### Fitur

- **Period Report punya bagian Usage.** Total unduh dan unggah untuk rentang tanggal, grafik per hari, dan 20 pengguna teratas. Datanya hanya dari `radius_usage_daily`, jadi tidak terpengaruh filter tipe, metode, router, dan paket, dan tidak terpengaruh pembersihan log. Hanya SuperAdmin dan Admin yang melihatnya, sama seperti card Usage di dashboard.
- **Ekspor CSV usage** di `/admin/reports/usage.csv`: satu baris per pengguna per hari. Hanya untuk SuperAdmin dan Admin. Rentang dibatasi 366 hari terakhir.

### Perubahan

- **Period Report tanpa rentang kini mengikuti periode pendapatan dashboard.** Mulai dari tanggal 1 bulan ini atau `reset_day`, sampai hari ini. Dulu 30 hari terakhir.
- **Definisi pendapatan ada di satu tempat.** View `income_transactions` (migrasi `0042`) dipakai dashboard dan semua query laporan. Hasilnya tidak berubah.
- Query `DeleteRadiusUsageDailyBefore` dan `SumRadiusOctetsByUsers` yang tidak terpakai dihapus.

### Perbaikan

- **Membersihkan log RADIUS tidak lagi menghapus data usage.** Sebelumnya `radius_usage_daily` ikut terhapus dengan cutoff yang sama, jadi card Usage dan grafik usage berkurang. Kini pembersihan log hanya menghapus session yang sudah ditutup. Usage harian adalah data aplikasi dan disimpan terus. Data yang sudah terhapus tidak bisa dihitung ulang; pulihkan dari backup jika perlu.

### Keamanan

- **`/radius.php` menolak request lewat proxy di jalur allow-list.** Reverse proxy di host yang sama (Nginx, Caddy, cloudflared) membuat semua klien internet terlihat sebagai `127.0.0.1`. Dengan `radius_rest_allow = 127.0.0.1`, siapa pun bisa menebak password customer, me-redeem voucher, dan menulis accounting palsu. Request yang membawa `X-Forwarded-For`, `X-Real-IP`, `Forwarded` atau `CF-Connecting-IP` kini ditolak di jalur allow-list. Jika FreeRADIUS lewat proxy, pakai `radius_rest_secret`.
- **Gigaword dari `/radius.php` dibatasi** sebelum digeser 32 bit, jadi angka besar tidak wrap.
- **Batas percobaan login dan OTP tahan request paralel.** Percobaan dihitung sebelum bcrypt, bukan sesudahnya. Batas OTP lupa password dan verifikasi kontak kini disimpan di server per kode, bukan di session. Berlaku untuk login admin, 2FA admin, login portal, OTP lupa password, dan OTP kontak.

## [0.3.2] - 2026-11-06

Log hanya catatan: kuota dan pembayaran tidak lagi bergantung pada tabel yang dibersihkan retensi. Migrasi `0041`.

### Penting sebelum upgrade

- **Kuota disimpan di langganan.** Data dan waktu terpakai kini dihitung di `subscriptions`, bukan dijumlahkan dari log sesi RADIUS. Sebelumnya, membersihkan log (otomatis setelah `log_keep_days` atau manual) menurunkan kuota terpakai, sehingga sisa kuota membengkak. Paling terasa pada perpanjangan dini berulang yang jendelanya lebih panjang dari retensi.
- **Migrasi mengisi angka awal dari log yang masih ada.** Pemakaian yang lognya sudah terhapus tidak bisa dikembalikan, jadi sisa kuota yang sudah membengkak tetap. Mulai versi ini tidak membengkak lagi.
- **Kuota GB dan MB di mode API router kini biner**, sama dengan RADIUS: 1 GB = 1024³ byte (dulu 10⁹). Berlaku saat user hotspot disinkron ulang ke router.

### Fitur

- **Hitung ulang pemakaian** (menu Lainnya di halaman pelanggan): menaikkan data dan waktu terpakai ke angka di log sesi, misalnya setelah sempat rollback ke versi lama. Counter tidak pernah diturunkan.
- **Diagnosa pelanggan** memberi tanda "Log pemakaian: Tertinggal" jika log sesi mencatat lebih banyak dari hitungan paket.

### Perbaikan

- **Pembayaran pending dan expired disimpan minimal 7 hari**, berapa pun `log_keep_days`. Callback "Paid" untuk referensi yang sudah terhapus dulu hanya dicatat sebagai peringatan, dan uangnya tidak tercatat di mana pun.
- **Callback Paid untuk referensi tidak dikenal** kini dicatat sebagai error, dikirim sebagai alert ke operator, dan ditandai merah di Status Sistem.
- **Halaman penggunaan portal** menghitung kedua nama login (username dan PPPoE), sama dengan penegakan kuota.

### Performa

- Batch accounting memakai ulang prepared statement di dalam transaksi, sehingga query tidak di-parse ulang per paket. Ini menutup biaya update counter per interim.

## [0.3.1] - 2026-11-05

Dukungan NAS non-MikroTik, perbaikan laporan dan backup, serta RADIUS accounting yang lebih cepat. Migrasi `0040`.

### Penting sebelum upgrade

- **Pemasukan agen dihitung ulang.** Setoran agen masuk pemasukan, penukaran kode agen tidak. Total laporan, dashboard, ringkasan harian, dan CSV bisa berubah untuk periode yang sudah lewat.
- **Restore memeriksa kunci enkripsi.** Backup baru membawa sidik jari kunci. Restore ditolak jika kuncinya berbeda dan backup berisi nilai terenkripsi.

### Fitur

- **Tipe NAS**: `mikrotik` (bawaan), `wispr` (kecepatan WISPr, kuota CoovaChilli), dan `standard` (atribut RFC saja).
- **Panduan OpenWrt**: uspot sebagai NAS yang disarankan, CoovaChilli sebagai alternatif. Langkahnya diuji di lab.
- **Lab OpenWrt**: `lab/openwrt.sh up|test|down` menjalankan OpenWrt dan uspot di qemu. Lab ini menguji login, kecepatan WISPr, accounting, CoA, Disconnect, kuota, dan isolir.
- **Lonceng portal**: hasil pembayaran terakhir dan kuota habis. Item tidak ditandai dibaca saat admin masuk sebagai pelanggan.
- **Preview impor** menampilkan data PHPNuxBill yang tidak diimpor atau tidak dipakai gobill.

### Perbaikan

- **Disconnect dan CoA**: Message-Authenticator hanya dikirim ke NAS yang juga mengirimnya. NAS selain MikroTik tidak menerima `Framed-IP-Address` dan mendapat `NAS-Identifier`, bukan `NAS-IP-Address`.
- **Perpanjangan darurat** dihitung dari tanggal kedaluwarsa asli.
- **Tooltip "More actions"** di tabel tidak lagi terpotong di tepi card.

### Performa

- **RADIUS accounting**: counter terakhir setiap sesi disimpan di memori, jadi interim tidak lagi membaca `radius_sessions` sebelum upsert. Dengan 1 core dan 5.000 pelanggan, accounting naik dari 1.000/s ke 1.200/s, dan p99 di 1.000/s turun dari 535 ms ke 144 ms.
- Angka benchmark RADIUS di README diperbarui (2026-11-05).

## [0.3.0] - 2026-11-02

Hasil audit menyeluruh (uang, siklus langganan, router, keamanan, operasional) beserta perbaikannya, ditambah fitur RADIUS baru. Migrasi `0029` sampai `0039`.

### Penting sebelum upgrade

- **`/radius.php` tertutup secara bawaan.** Sebelumnya `radius_rest_allow` kosong berarti loopback saja; sekarang semua request ditolak (403) sampai `radius_rest_allow` (misalnya `127.0.0.1, ::1`) atau `radius_rest_secret` (header `X-Gobill-Secret`) diisi di **Pengaturan > System & Security > FreeRADIUS**. Pengguna FreeRADIUS lewat REST wajib mengisinya, atau login pelanggan berhenti.
- **Rilis bertanda tangan kini memuat versi.** `make sign` menulis baris `VERSION` ke `SHA256SUMS`; `gobill update` menolak rilis tanpa baris itu, berbeda dari tag, atau lebih lama dari versi berjalan (kecuali `--version` eksplisit untuk rollback).
- **Mode akses peran bawaan `strict`.** Deposit saldo, Recharge Zero, dan buat voucher hanya untuk SuperAdmin/Admin; peran Report hanya membaca laporan (tanpa ekspor pelanggan, pencarian, dan transaksi). Pilih `phpnuxbill` di Pengaturan > Akses untuk hak akses lama.
- **Password admin minimal 10 karakter** untuk password baru atau yang diganti. Admin hasil impor PHPNuxBill (hash sha1) wajib mengganti password saat login pertama.

### Fitur

- **RADIUS**: `Acct-Interim-Interval` di Access-Accept (pengaturan, bawaan 300 detik), `Idle-Timeout` per paket, alasan sesi berakhir (`Acct-Terminate-Cause`) di log sesi, log percobaan login (`/admin/logs/auth`, CSV), halaman Tes login, validasi `NAS-Port-Type` terhadap tipe paket, kunci akun ke MAC dan/atau `NAS-Port-Id`, pencarian "siapa memakai IP X pada jam T".
- **Jadwal paket**: jendela jam login (mis. `Mon-Fri 08:00-17:00`, Session-Timeout dipotong di akhir jendela) dan kecepatan boost terjadwal lewat CoA.
- `shared_users_pppoe`: batas perangkat bisa diterapkan ke PPPoE.
- **Antrian retry router**: pelepasan pelanggan yang gagal karena router mati dicatat dan diulang tiap 5 menit; jumlahnya tampil di Status Sistem.
- Mode koneksi API router (biasa/TLS) di form router; router port 8729 otomatis TLS.
- `gobill healthcheck` dan `HEALTHCHECK` di Dockerfile.
- Webhook membawa `id` (dan header `X-Event-Id`) dan tercatat di log pesan.

### Perubahan dari PHPNuxBill

PHPNuxBill kini sumber data, bukan sumber perilaku. Perilaku lama yang salah diperbaiki:

- **Masa aktif bulanan di akhir bulan di-clamp**: 31 Jan + 1 bulan = 28/29 Feb (dulu 3 Mar). Paket Period dengan tanggal tagihan 29-31 tidak lagi melompati satu bulan, baik aktivasi pertama maupun perpanjangan.
- **Faktur prorata pertama** dihitung dari jumlah hari sebenarnya, bukan 30 hari (15 hari dari Rp 300.000 di bulan 31 hari = Rp 145.161).
- **Perpanjangan otomatis dari saldo** dilakukan di tempat: pelanggan tidak lagi diputus dari router lalu ditambahkan ulang, dan tidak ada baris langganan baru.
- **Recharge pada langganan yang sudah lewat masa aktif** dihitung dari sekarang, bukan dari tanggal habis lama (dulu bisa langsung expired lagi).
- **Hotspot**: user di router diubah di tempat (`set`), tidak dihapus lalu dibuat ulang; counter pemakaian tidak lagi ter-reset saat sinkron.
- **Status Banned/Disabled/Suspended** memutus pelanggan dari router; kembali Aktif menyinkronkan ulang.
- **Harga transaksi selalu sama dengan uang yang diterima** (aktivasi Period pertama lewat gateway dulu tercatat Rp 0).
- **Kupon dengan batas pemakaian direservasi saat order dibuat**; order yang kedaluwarsa atau gagal mengembalikannya.
- **Laporan dan dashboard memakai satu definisi pemasukan**: pembelian dari saldo dan "Balance - Gift" tidak dihitung lagi di laporan, sehingga total laporan bisa turun.
- **Nomor invoice dari sequence**, tidak lagi `max(id)+1`.
- Kode voucher yang belum terpakai disamarkan untuk peran yang tidak bisa membuat voucher.

### Diperbaiki

- Peringatan operator lebih sedikit: NAS diam hanya diperingatkan bila masih punya sesi terbuka, router dinyatakan tidak terjangkau setelah 2 ping gagal berturut-turut, peringatan NAS/gangguan massal ditahan saat router NAS itu sudah tidak terjangkau, dan status peringatan aktif disimpan sehingga restart tidak mengirim ulang.
- Pengaturan Ya/Tidak yang belum pernah disimpan kini tampil sesuai perilaku sebenarnya. Sebelumnya tampil "Ya", sehingga sekali Simpan menyalakan isolir, trust proxy, nonaktif voucher, dan lainnya tanpa disadari. Periksa tab Pengaturan bila pernah menyimpannya di versi lama.
- Tombol "Impor dari PHPNuxBill" di wizard setup tidak lagi 404.
- Portal: halaman isolir punya tombol bayar/perpanjang; pembayaran yang menunggu tampil di dasbor dan riwayat; halaman pembayaran memberi langkah lanjut per status; pelanggan tanpa gateway diberi cara bayar; kode lupa password bisa diminta ulang setelah 60 detik.
- Admin: deposit punya langkah konfirmasi dan menolak paket + nominal sekaligus; "Hapus tetap" tampil di halaman pelanggan setelah router gagal; restore/impor tidak kehilangan pratinjau saat password/2FA salah.
- Form menampilkan ringkasan kolom yang salah; kolom tersembunyi tidak ikut dikirim; daftar membedakan "kosong" dan "tidak ada hasil filter"; halaman 403/404 bergaya aplikasi.
- Aksesibilitas: tab bisa dengan panah keyboard, skip link, menu atas dan drawer ramah keyboard, level status tampil sebagai teks, penghapusan router tertunda menaikkan level status.
- Portal: bantuan di lupa password, petunjuk registrasi, "Kurang Rp X" saat saldo kurang, kupon dilipat, kembali dari invoice dan QRIS, pesan jelas untuk akun nonaktif (hanya setelah password benar).
- Admin: tanda wajib bersyarat di form paket dan router, contoh jadwal yang bisa diketuk, TLS memindah port ke 8729, bulk bar menghitung pilihan, konfirmasi untuk token metrics, reset 2FA, reset peer WireGuard, mematikan isolir dan mode akses PHPNuxBill; kode pemulihan 2FA bisa disalin/diunduh; tes Duitku memakai kunci Duitku.
- Pemantauan: halaman status tidak memuat ulang saat dipakai dan bisa dijeda, IP lookup berupa tabel, log aktivitas berlabel dengan nama admin, grafik penjualan berformat uang, sesi online tidak hilang saat dipilih.
- Perbaikan kecil: dashboard tetap tampil bila satu kartu gagal; tile jaringan menyebut router offline; konfirmasi bersihkan log menyebut jumlah hari; peringatan Recharge Zero; badge fitur di daftar paket; angka desimal diberi pesan jelas; transfer saldo menampilkan nama penerima tersamar (mis. "Budi S."); tanggal grafik memakai format ISO; uang negatif tampil "-Rp 1.000"; judul halaman masuk admin dan pelanggan dibedakan; gaya cetak menyembunyikan menu.
- Istilah Indonesia diseragamkan (Berakhir/Kedaluwarsa, Tambah Saldo, Pelanggan, Ubah, Masuk/Keluar) dan puluhan pesan yang masih berbahasa Inggris diterjemahkan.
- Garis tepi kolom input lebih tegas (kontras minimal 3:1, WCAG 1.4.11), garis kartu sedikit lebih gelap.
- Panic di job latar belakang tidak lagi mematikan proses (RADIUS, UI, WireGuard).
- Rollback `gobill update` memulihkan database secara atomik dan tidak menjalankan service bila pemulihan gagal.
- Start ditolak bila file kunci baru dibuat padahal database berisi data terenkripsi (`GOBILL_ALLOW_NEW_KEY=1` untuk memaksa). Database yang lebih baru dari binary ditolak.
- Backup harian disusul bila jam 02:00 terlewat; alert backup dan job expiry tidak diam saat jam sistem mundur.
- Satu router mati tidak lagi menahan expiry untuk semua pelanggan: langganan tetap expired di database, pelepasan masuk antrian retry.
- Provisioning WireGuard baru mengganti kredensial router setelah router mengambil script; revoke memulihkan kredensial lama.
- Hapus pelanggan melepas dari router dulu; bila router gagal, penghapusan ditolak dengan tombol "Hapus tetap".
- Rollback migrasi RADIUS hanya mengaktifkan kembali akun yang dinonaktifkan oleh migrasi.
- Order yang sudah dibayar tetapi tidak bisa diproses (paket terhapus) dikreditkan ke saldo pelanggan dengan alert operator; refund gateway dicatat dan dikirimi alert.
- Edit/extend admin dan extend portal mengakhiri isolir yang berjalan; langganan yang dinonaktifkan admin tidak bisa dihidupkan lagi lewat extend portal.
- Deposit dan recharge admin memakai token sekali pakai (tidak tercatat dobel saat diklik dua kali).
- Ganti host/port router wajib memasukkan ulang password; `trust_proxy`/`trusted_proxies` hanya SuperAdmin dan menolak `0.0.0.0/0`; 2FA dibatasi 5 percobaan per login dan dikunci per akun; registrasi portal dibatasi per IP; restore dan import meminta password (dan kode 2FA).
- Pengingat H-7/3/1 diulang bila gateway gagal dan tidak dikirim dua kali; alert operator mengikuti `alert_channel`; invoice yang gagal terkirim diulang 3 kali.
- Import `--force` bisa menimpa database yang punya agent batch; import CLI membuat snapshot dulu. `install.sh` mem-backup database sebelum upgrade.
- Ekspor CSV log dibaca bertahap; index `customers.created_at`; snapshot lama dipangkas; isolir selesai dan inbox lama ikut retensi; header HSTS dan Permissions-Policy.

## [0.2.4] - 2026-10-31

### Diubah

- **Sesi Online**: tabel jadi fokus. Tinggal dua kartu (Online/Aktif, Throughput); kartu login/putus sejam terakhir, grafik 24 jam, dan Per NAS/Per paket dihapus. Tombol "Putus yang dipilih" pindah ke toolbar tabel dan hanya muncul bila ada baris dicentang. Kolom Mulai digabung ke Durasi (tanggal di tooltip), Upload dan Download jadi satu kolom Pemakaian.
- **Dashboard admin**: kartu Pelanggan (segera habis) di atas kolom lebar, Pemakaian pindah ke kanan. Kedua kolom berakhir sejajar tanpa hitungan tinggi JS. Kartu info pelanggan tidak lagi terpotong di baris bawah (terbuka ke atas bila perlu). Kartu Jaringan tenang saat semua NAS hidup, merah bila ada yang mati. Total pemakaian seukuran angka KPI, log aktivitas 5 baris dengan waktu relatif, grafik berwarna info, tombol WhatsApp netral dengan ikon hijau.
- **Warna aksen** hanya untuk aksi utama, status aktif, dan link: meter dan progress pakai warna info, satu tombol utama per halaman, menu Setup cepat jadi menu biasa dengan badge. Tombol ghost kini benar-benar tanpa garis.

## [0.2.3] - 2026-10-29

### Fitur

- **Lonceng notifikasi di portal pelanggan** (migrasi `0028_portal_seen.sql`): pengumuman, promo, paket habis dalam 3 hari, dan kuota hampir habis pindah ke lonceng di topbar. Badge menghitung yang belum dibaca; status dibaca disimpan per akun dan muncul lagi bila isinya berubah. Gangguan di area pelanggan tetap tampil sebagai strip tipis di atas dashboard.

### Diubah

- **Dashboard admin**: grid 60/40 (statistik kiri, status kanan); di layar ≥1280×800 panel memenuhi layar dengan tepi bawah sejajar. Baris pelanggan tinggal username, sisa waktu, dan tombol (WhatsApp hijau); hover atau tap username menampilkan nama, paket, telepon, saldo, dan terakhir online.
- **Detail pelanggan**: satu baris status (Online/Offline, tipe layanan, router) menggantikan badge dan empat chip; status akun hanya tampil bila bukan Aktif. Kartu Pelanggan tanpa field ganda. Kolom kiri dan kanan sama tinggi.
- **Dashboard portal**: kolom kiri dan kanan sama tinggi.
- **Status Sistem**: kartu sejajar per baris. **Daftar paket portal**: tombol beli sejajar di bawah kartu.

## [0.2.2] - 2026-10-29

### Diubah

- **Dashboard portal**: gauge kecepatan (download dibanding kecepatan paket, hijau/kuning/merah) menggantikan indikator 5 kotak. Kiri: paket dan transaksi; kanan: pemakaian dan koneksi. Jam pembaruan 24 jam, data sesi pindah ke "Lainnya", hari tanpa pemakaian punya garis dasar di grafik.
- **Dashboard admin, kartu Pelanggan**: kolom Habis menampilkan sisa waktu ("3 jam lagi") atau lama sejak expired ("2 hari yang lalu"); tanggal lengkap di tooltip. Baris yang habis hari ini berwarna kuning. Nomor HP hanya di layar sangat lebar.

### CI

- Test `internal/web` dibagi ke 4 job paralel, cek dan build berjalan bersamaan; CI di `main` sekitar 2,5 menit. Push tag tidak mengulang test: job `release` menunggu CI `main` lulus untuk commit yang sama.

## [0.2.1] - 2026-10-29

### Diubah

- **Lonceng notifikasi admin**: strip **Perlu dicek** diganti lonceng di topbar semua halaman admin, dengan jumlah per jenis (router/NAS offline, job expiry macet, habis hari ini, expired 3 hari terakhir, stok voucher menipis). Badge merah untuk masalah, kuning untuk lainnya; hitungan di-cache 30 detik.
- **Dashboard admin muat satu layar**: tile Jaringan, Penjualan dan Pelanggan baru dalam satu kartu bertab, pengguna teratas 3 baris, log aktivitas 6 baris.
- **Detail pelanggan admin lebih padat**: 3 tombol utama plus menu Lainnya, field kosong disembunyikan, grafik pemakaian harian.
- **Status Sistem muat satu layar**: ringkasan berwarna, sparkline, dua kolom. Batas backup basi disamakan 36 jam.
- **Portal**: angka pemakaian lebih besar, bantuan cukup lewat WhatsApp.

### Perbaikan

- `tools/reproduce.sh` memakai toolchain Go resmi bila Go lokal adalah build distro.

## [0.2.0] - 2026-10-28

### Perubahan perilaku

- **Rollback ke v0.1.19 butuh backup pra-update**: versi ini menambah migrasi `0021` sampai `0027`, dan isolir dipindah dari paket ke tabel `isolations`. Buat backup sebelum naik ke 0.2.0; untuk kembali ke 0.1.19, pulihkan backup itu. Lihat [upgrade](docs/id/upgrade.md#catatan-versi).

### Fitur

- **Cetak voucher untuk struk thermal**: halaman cetak voucher kini punya tata letak 58 mm dan 80 mm (`?layout=58` atau `?layout=80`), selain A4 (bawaan). Satu voucher per blok dengan QR kecil.

### Lisensi

- Teks lisensi ikut di dalam binary: `LICENSE`, `NOTICE`, dan `THIRD_PARTY_LICENSES.txt` (lisensi semua modul Go yang ter-link dan aset web), bisa dibaca di `/licenses` tanpa login. `tools/third-party.sh` menulis ulang berkas ketiga, dan CI memeriksa berkas itu tetap sesuai `go.mod`.
- `NOTICE` mencantumkan semua dependensi yang ter-link, termasuk gozxing (Apache-2.0 dari ZXing), goldmark, dan modernc, serta kewajiban MPL-2.0 untuk radius dan go-sql-driver.
- Banner MIT ditambahkan ke Alpine.js. Komentar lisensi Lucide tidak lagi dibuang saat ikon dirender.

### Diubah

- **Isolir bukan lagi paket** (migrasi `0023_isolations.sql`): isolasi disimpan di tabel `isolations`, tidak lagi sebagai langganan pada paket Isolir, sehingga tidak tampil di daftar paket maupun langganan. RADIUS, halaman isolir, dan job expiry membaca tabel itu. Isolasi yang sedang berjalan dipindahkan saat migrasi, dan langganan lamanya ditutup.
- Isolir hanya untuk paket perangkat Radius dengan pelanggan berstatus Aktif. Mematikan Isolir mengakhiri semua isolasi yang berjalan.
- **Dashboard portal pelanggan ditata ulang**: banner gangguan dan pengumuman kini paling atas, status Online/Offline ada di kartu paket, dan pemakaian periode ini menjadi angka utama (paket berkuota menampilkan sisa kuota). Batang grafik harian menampilkan angkanya saat disentuh atau di-hover. Tombol Beli/Perpanjang hanya muncul jika pelanggan bisa membayar di portal (payment gateway aktif atau ada saldo). Kirim Saldo, login terakhir, serta nama ISP dan versi pindah ke halaman Profil.
- **Dashboard admin ditata ulang**: strip **Perlu dicek** di atas hanya muncul jika ada masalah (router/NAS offline, langganan habis hari ini, expired belum diperpanjang, stok voucher di bawah 5, job expiry tidak jalan lebih dari 15 menit). Kartu **Pelanggan** menggabungkan grafik pelanggan baru dengan daftar Segera berakhir dan Expired, dengan filter Hari ini, 3 hari, dan 7 hari. Pie insight, tabel stok voucher, dan kartu job monitor dihapus.
- **Istilah bahasa Indonesia**: istilah yang lazim dipakai operator kini memakai bahasa Inggris secara konsisten (Unlimited, Login, Username, Password, Invoice, Expired, Payment Gateway, Backup/Restore, Inbox). Isi Ulang, Paket, dan Saldo tetap.

### Ditambahkan

- **Migrasi router ke RADIUS bertahap** (#23, tanpa migrasi): halaman **Migrasi ke RADIUS** di form router (khusus SuperAdmin) dengan tiga langkah: tes login RADIUS satu akun (router hanya dibaca), nyalakan `use-radius` (PPP AAA dan profil hotspot, perubahan RouterOS ditampilkan dulu), lalu nonaktifkan secret dan user lokal (dengan jumlah di halaman konfirmasi). Rollback mematikan `use-radius` dan mengaktifkan lagi akun lokal. Tidak ada yang dihapus dan sesi yang berjalan tidak diputus. Blok walled garden hotspot ditampilkan untuk disalin. Posisi tiap router disimpan di pengaturan `radius_migration_<id>`.
- **Rekonsiliasi dan impor isi router** (#22, mode API, tanpa migrasi): halaman **Rekonsiliasi dengan router** di form ubah router membaca `/ppp/secret` dan `/ip/hotspot/user` (hanya baca), mencocokkan menurut username, lalu menampilkan ringkasan jumlah sebelum apa pun diterapkan. Sama: tidak ada tindakan. Beda profil atau sandi: ikut gobill (dorong) secara bawaan, bisa diubah per baris menjadi ikut router (hanya sandi) atau lewati. Hanya di gobill: dorong ke router. Hanya di router: dibiarkan, atau diimpor sebagai pelanggan tanpa langganan. Tidak ada yang dihapus. Router RADIUS ditolak, router mati menghentikan proses tanpa perubahan, sandi dari router disegel sebelum disimpan dan tidak pernah dicatat.
- **FUP: turunkan kecepatan setelah kuota, jangan putus** (#27, migrasi `0024_plan_fup.sql`, mode RADIUS): paket Radius dengan kuota data bisa memilih bandwidth FUP. Setelah kuota habis, login tidak ditolak tetapi dikirimi `Mikrotik-Rate-Limit` dari bandwidth FUP (tanpa `Mikrotik-Total-Limit`). Pelanggan yang sedang online diperlambat oleh job `fup` lewat CoA-Request, dengan Disconnect jika NAS menolak. Tanpa bandwidth FUP, login tetap ditolak seperti sebelumnya.
- **Dorong semua ke router** (#21): tombol di daftar router mengirim semua paket aktif lalu semua langganan aktif milik router itu, untuk router baru, hasil reset, atau pengganti. Prosesnya berjalan di latar belakang dan halaman status (menyegarkan diri) menampilkan progres, jumlah berhasil dan gagal beserta alasan tiap kegagalan; satu proses per router, dan status hilang saat aplikasi dimulai ulang. Aman dijalankan ulang. Router yang tidak menjawab menghentikan proses di awal, dan router mode RADIUS ditolak. Tanpa migrasi.
- **WireGuard bawaan untuk menyambungkan router** (#19, migrasi `0025_wireguard.sql`): server WireGuard userspace di dalam binary (wireguard-go di netstack, tanpa root dan tanpa `/dev/net/tun`). Mati secara default; `GOBILL_WG=off` adalah kill-switch yang mengalahkan UI, dan build tag `nowg` membuang fitur dari binary. Tab **Pengaturan → WireGuard** mengatur aktif, port, endpoint publik, dan subnet tunnel, beserta pemeriksaan alamat publik dan UDP; mengubah port, endpoint, atau subnet menampilkan jumlah router terdampak, meminta konfirmasi, lalu menandai router itu "perlu provision ulang". Halaman router punya **Provision**, **Provision ulang** (kunci baru), **Reset sesi peer**, **Cabut**, dan **Cek tunnel** (handshake, paket RADIUS, login API, CoA) serta skrip RouterOS dengan `src-address` pada `/radius`. Kunci privat router disimpan terenkripsi, endpoint terakhir disimpan sehingga restart tidak memutus tunnel, dan Quick setup memperingatkan jika endpoint tidak punya alamat publik.
- **Provisioning router dengan satu baris** (#20, migrasi `0026_wg_tokens.sql`): **Provision** kini menampilkan satu baris `/tool fetch url=".../provision/<token>" dst-path=gobill.rsc; /import gobill.rsc`; kunci privat, secret RADIUS, dan password user API tidak lewat clipboard. Token acak, hanya hash-nya yang disimpan, berlaku 15 menit, sekali pakai; pemakaian kedua, token kedaluwarsa, atau token salah ditolak (410), dan halaman router menampilkan "skrip diambil dari IP X pada jam Y" serta peringatan jika tidak ada handshake sesudahnya. Skrip aman dijalankan ulang, berhenti dengan pesan jelas di RouterOS 6, menghapus `wg-gobill`, user `gobill`, dan `/radius` lama sebelum membuatnya lagi, memasang rule firewall dengan `place-before=0`, membuat user API di grup terbatas `gobill-api`, dan membatasi service `api` ke alamat tunnel. **Cek tunnel** menampilkan empat tahap (handshake, login API, RADIUS, CoA) dengan pesan masing-masing. Provision ulang membuat kunci, password API, dan token baru; **Cabut** mengganti password API yang disimpan. Alternatif untuk RouterOS 6 (L2TP/IPsec atau SSTP) didokumentasikan, tidak diotomatiskan.
- **Pemakaian harian yang akurat** (migrasi `0027_radius_usage_daily.sql`, mode RADIUS): setiap paket accounting menambahkan selisih byte ke tabel `radius_usage_daily` pada hari paket itu diterima (00:00 di zona waktu aplikasi), sehingga sesi yang hidup beberapa hari tidak lagi menumpuk di hari pertama. Data lama diisi sekali saat start: sesi lintas hari dibagi menurut durasinya per hari. Grafik harian portal memakai tabel ini; kuota dan FUP tidak berubah. Data harian ikut dibersihkan oleh retensi log RADIUS.
- **Kartu Pemakaian di dashboard admin** (Admin dan SuperAdmin): total trafik, grafik harian 7 atau 30 hari dengan angka saat di-hover, dan 5 pemakai terbesar. Hanya sesi RADIUS.
- **Daftar isolasi** di `/admin/isolations`: satu baris per isolasi (pelanggan, mulai, berakhir, selesai, alasan, status), dengan filter status dan ekspor CSV. Menu Isolasi ada di bawah Langganan.
- Pelanggan yang sedang diisolir menampilkan baris "Isolir berjalan sampai" di kartu Paket Layanan, dengan tautan ke daftar isolasi.
- **Pengingat menyimpan kunci enkripsi** (#39): mirror backup tidak menyalin `gobill.db.key`, dan sebelumnya aplikasi tidak mengingatkan. Pengaturan > Sistem dan Status Sistem kini menampilkan peringatan untuk SuperAdmin sampai kunci ditandai sudah disimpan (muncul lagi bila kunci berganti), lengkap dengan sidik jari kunci. Halaman baru **Kunci enkripsi** mengunduh kunci setelah konfirmasi password (dan 2FA), tercatat di log aktivitas. Penolakan restore karena kunci berbeda menyebut sidik jari kunci aplikasi.

- **Alert gangguan massal per NAS** (#30, mode RADIUS): jika `alert_mass_drop_min` (bawaan 5, `0` = mati) pelanggan atau lebih di satu NAS kehilangan sesi dalam `alert_mass_drop_window` menit (bawaan 30) dan belum kembali, operator menerima satu alert berisi daftar username. NAS yang diam total tetap ditangani alert NAS diam. Tanpa migrasi.
- **Banner gangguan di portal** (#38): pelanggan yang termasuk gangguan massal melihat "Ada gangguan di area Anda, sedang ditangani" di dashboard portal selama masih offline. Dihitung dari aturan alert yang sama, tanpa tabel baru. Belum tampil di halaman login hotspot, karena di sana pelanggan belum dikenali.

- **Kuota data untuk paket PPPoE** (#26): paket PPPoE dengan device RADIUS (gobill) bisa diberi `Data_Limit`; RADIUS sudah menghitung pemakaian per paket. Paket PPPoE di MikroTik API menolak kuota dengan pesan di form, karena PPPoE secret tidak punya padanan `limit-bytes-total`. Perpanjangan dini paket berkuota (paket sama, masih aktif) tidak mengatur ulang jendela pemakaian, jadi sesi yang masih online tetap terhitung. Kuota data di-rollover: sisa kuota lama (minimal 0, kelebihan pemakaian dihapus) ditambah satu batas penuh paket; rollover menumpuk di setiap perpanjangan dini. Batas waktu tidak di-rollover: setelah perpanjangan dini waktu kembali penuh dan sisa lama hilang. Perpanjangan setelah paket habis, ganti paket, dan nonaktifkan memulai dari kuota penuh dan jendela baru. Pemakaian dihitung dari username dan pppoe_username sekaligus, di RADIUS, perpanjangan, dan tampilan kuota. Migrasi `0021_quota_carry.sql` menambah `subscriptions.quota_carry_bytes` dan `quota_carry_seconds`.
### Keamanan

- **Agen dan Sales hanya melihat voucher miliknya**: sebelumnya peran Agent dan Sales bisa melihat dan menukarkan voucher belum dipakai milik semua orang lewat daftar voucher, pencarian, cetak, tampilan kode, dan tukar voucher. Kini Agent hanya melihat voucher yang ia buat, yang dibuat Sales miliknya, dan kode batch titip jualnya. Sales hanya melihat voucher yang ia buat. Kode di luar itu dijawab seperti kode yang tidak ada. SuperAdmin, Admin, dan Report tidak berubah.

- **Voucher titip jual agen** (#36): menu **Batch agen**. SuperAdmin dan Admin membuat batch untuk satu agen (paket, voucher berbayar, voucher bonus, harga per voucher berbayar). Semua kode dibuat sekaligus dan utang (berbayar x harga) tercatat dalam satu transaksi. Setoran dicatat dengan nominal dan catatan, dan tidak boleh melebihi utang. Kode yang belum terpakai bisa diretur: kode itu dibatalkan (tidak bisa dipakai lewat portal, halaman admin, atau login RADIUS) dan mengurangi utang sebesar harga per voucher, maksimal sebanyak voucher berbayar. Utang dihitung dari buku besar yang hanya bertambah (`agent_ledger`), bukan saldo. Agen hanya bisa melihat batch, pemakaian, dan utangnya sendiri. Migration `0022_agent_batches.sql`. Lihat [voucher titip jual agen](docs/id/agent-batches.md).

## [0.1.19] - 2026-10-23

### Perubahan perilaku

- **Rollback ke v0.1.18 butuh backup pra-update**: secret di pengaturan dienkripsi saat start pertama. v0.1.18 tidak bisa membacanya, jadi pulihkan backup yang ditawarkan `gobill rollback`. Lihat [upgrade](docs/id/upgrade.md#catatan-versi).

### Keamanan

- **Go 1.26.10**: memperbaiki GO-2026-6809 (`crypto/x509` kini menolak intermediate certificate yang bocor), yang terjangkau lewat `gobill update` saat mengunduh rilis.
- **Pengaturan rahasia dienkripsi**: token Telegram, password SMTP, secret webhook, password GOWA, kunci Tripay dan Duitku, dan token metrics kini disimpan terenkripsi (AES-GCM, kunci yang sama dengan secret NAS, awalan `enc1:`) dan didekripsi saat dibaca. Nilai lama yang masih teks biasa tetap terbaca dan dienkripsi saat start. Impor PHPNuxBill menyimpannya terenkripsi. Restore dari backup dengan kunci lain ditolak.

- **Sertifikat router API-SSL di-pin**: sebelumnya koneksi TLS ke router (port 8729) tidak memverifikasi sertifikat sama sekali, sehingga penyerang di jalur jaringan bisa mencuri sandi API. Kini koneksi TLS pertama menyimpan sidik jari SHA-256 sertifikat router (trust on first use, kolom baru `routers.cert_pin`), dan koneksi berikutnya ditolak sebelum sandi dikirim jika sidik jarinya berbeda. Jika sertifikat diganti sengaja, centang **Reset pin sertifikat** di halaman ubah router.
- **Callback pembayaran memeriksa jumlah**: Tripay (`total_amount` dikurangi `fee_customer`) dan Duitku harus sama dengan jumlah pesanan. Callback PAID tanpa jumlah juga ditolak. Jika tidak cocok, callback ditolak (400), dicatat, dan dihitung di `payment_callbacks_total{result="amount_mismatch"}`.
- **`make sign` memeriksa hasil CI**: sebelum menandatangani, `tools/reproduce.sh` membangun ulang biner rilis secara lokal (versi Go dan flag sama dengan CI, dua kali untuk memastikan hasilnya reproduksibel) dan hanya lanjut jika semua hash sama dengan `SHA256SUMS` dari CI. Versi Go lokal harus sama dengan `go.mod`.
- **`install.sh` memverifikasi unduhan**: untuk URL rilis GitHub, `install.sh` memeriksa tanda tangan ed25519 `SHA256SUMS.sig` dengan `openssl` (kunci publik tertanam di skrip), lalu SHA-256 binary terhadap `SHA256SUMS`, sebelum memasang sebagai root. Binary tidak pernah dijalankan sebelum lolos. Tanpa `openssl` atau tanda tangan valid, pemasangan dibatalkan; `GOBILL_INSECURE=1` melewati pemeriksaan tanda tangan (checksum tetap diperiksa).
- **Login tidak bisa dikunci orang lain, aman untuk CGNAT**: kunci setelah 10 kegagalan kini per pasangan IP dan username, ditambah batas longgar 100 kegagalan per IP per 15 menit. Pelanggan di balik satu IP CGNAT tidak saling mengunci. Satu username hanya diperlambat (0,25 detik per kegagalan, maksimal 3 detik). Berlaku untuk login admin, langkah 2FA, dan login portal.

### Ditambahkan

- **Gateway pembayaran Duitku** (#15): pilih Duitku di **Pengaturan > Pembayaran** (merchant code, API key, mode sandbox/production, metode bawaan). Mendukung pembuatan transaksi, cek status, daftar metode pembayaran, dan callback `POST /callback/duitku` yang diverifikasi dengan tanda tangan HMAC-SHA256. `callbackUrl` dibangun dari `app_url`. Belum diuji terhadap sandbox Duitku sungguhan.
- **CoA saat paket Radius berubah**: isi ulang, ganti paket, atau edit paket/bandwidth oleh admin mengirim CoA-Request (RFC 5176) dengan `Mikrotik-Rate-Limit` dan `Session-Timeout` baru ke sesi online, di background. Diuji di RouterOS 7.24.5: kecepatan berubah tanpa memutus sesi. Jika NAS menolak atau tidak menjawab, sesi diputus dengan Disconnect-Request.
- **Peringatan `trust_proxy`**: jika permintaan dari loopback membawa `CF-Connecting-IP`, `X-Forwarded-For`, `X-Real-IP` atau `Forwarded` saat `trust_proxy` = `no`, Status Sistem dan Setup cepat menampilkan peringatan, dan satu baris dicatat di log.
- **Lab uji CHR** (`lab/`): RouterOS CHR di podman untuk menguji sinkronisasi, PPPoE lewat RADIUS, Disconnect, CoA, dan gobill sebagai service.
- **Fuzz test** (`make fuzz`) untuk paket RADIUS, Message-Authenticator, dan endpoint REST.

### Diperbaiki

- **Sesi pertama setelah router menyala tidak lagi tertutup sendiri**: Accounting-On kini hanya menutup sesi yang tidak diperbarui dalam 5 detik terakhir, sehingga Start yang datang bersamaan tidak ikut tertutup.
- **Pelanggan auto-renew tidak lagi menerima pesan "paket habis"** (dan webhook `recharge.expired`) saat perpanjangan berhasil, juga tidak menerima pemberitahuan sebelum habis bila saldonya cukup.
- **Pengiriman pesan**: panggilan ke gateway WhatsApp/SMS punya timeout 20 detik; satu pelanggan yang error tidak lagi menghentikan pengingat hari itu; pengingat dikirim berurutan dengan jeda `message_delay`; pemberitahuan habis yang gagal dicoba ulang; channel kosong dicatat sebagai peringatan.
- **Log pesan lengkap**: pesan admin, pesan massal, OTP, dan pesan selamat datang kini tercatat di halaman Logs.
- **Isi pesan**: saldo pada pesan transfer memakai format `Rp`; nomor WhatsApp dibersihkan dari karakter non-angka; pesan admin mengisi `[[username]]`, `[[company]]`, `[[url]]`, `[[payment_link]]` (placeholder tak dikenal dikosongkan); OTP mode "both" mencoba SMS bila WhatsApp gagal; subjek email admin memakai prefix `[company]`.
- **Email ganda di portal**: pemeriksaan "email sudah dipakai pelanggan lain" saat verifikasi kontak tidak pernah cocok. Kini memakai query khusus yang tidak peka huruf besar/kecil.
- **Cek status pembayaran di portal** dibatasi sekali per 30 detik per transaksi, agar merchant tidak diblokir gateway.
- **Edit paket Radius tanpa router** kini tetap mengirim CoA ke sesi online.

### Diubah

- **Batas sesi basi per NAS**: dihitung dari jarak Interim-Update yang teramati (sekitar 2x interval + 1 menit); `GOBILL_STALE_AFTER` menjadi batas bawah.

### Dokumentasi

- Panduan MikroTik menjelaskan bahwa router di belakang NAT atau CGNAT tidak bisa menerima CoA, sehingga Disconnect dan isolir paksa gagal, beserta solusinya lewat tunnel.

## [0.1.18] - 2026-10-17

### Keamanan

- **Pengaturan rahasia dienkripsi**: token Telegram, password SMTP, secret webhook, password GOWA, kunci Tripay dan Duitku, dan token metrics kini disimpan terenkripsi (AES-GCM, kunci yang sama dengan secret NAS, awalan `enc1:`) dan didekripsi saat dibaca. Nilai lama yang masih teks biasa tetap terbaca dan dienkripsi saat start. Impor PHPNuxBill menyimpannya terenkripsi. Restore dari backup dengan kunci lain ditolak.

- **Rilis ditandatangani**: `gobill update` kini memeriksa tanda tangan ed25519 `SHA256SUMS.sig` dengan kunci publik yang tertanam di binary, sebelum memeriksa checksum. Rilis tanpa tanda tangan yang valid ditolak. Token GitHub yang bocor tidak lagi cukup untuk memasang binary palsu.
- **`SECURITY.md`**: jalur privat untuk melaporkan celah keamanan.

### Ditambahkan

- **`gobill config-example`**: menampilkan template `config.env` dengan penjelasan lengkap (bahasa Inggris) untuk setiap variabel. `install.sh` memakainya pada instalasi baru.
- **`GOBILL_STALE_AFTER`** dan **`GOBILL_NAS_ONLINE_WINDOW`** (lanjutan): mengganti batas sesi basi (default `10m`) dan jendela online NAS (default `15m`). Nilai yang salah menghentikan start.

### Diubah

- **Alur rilis**: CI membuat rilis sebagai draft dengan catatan dari CHANGELOG. Rilis baru terlihat oleh `gobill update` setelah ditandatangani dan dipublikasikan dengan `make sign`.
- Halaman Status dan metrik `/metrics` memakai batas sesi basi yang sama dengan RADIUS, bukan angka 600 detik yang ditulis ulang.

### Perubahan perilaku

- Setelah update ke v0.1.18, `gobill update` hanya memasang rilis yang ditandatangani.

## [0.1.17] - 2026-10-16

### Diperbaiki

- **Enter di form registrasi kini mendaftar**: sebelumnya Enter mengirim ulang OTP saat verifikasi OTP aktif.
- **Halaman pembayaran hanya reload saat tab terlihat**: pelanggan tidak lagi kehilangan posisi scroll dan kuota saat tab di latar belakang.
- **Satu input kupon per paket**: kartu paket tidak lagi menampilkan dua input kupon saat saldo dan payment gateway sama-sama aktif.

### Diubah

- **Portal lebih nyaman di HP**: kolom tabel sekunder disembunyikan di layar kecil, label bottom nav diperpendek, dan badge pesan baru tidak lagi berwarna merah.
- **Form password**: tombol Show, `minlength`, dan hint panjang minimum dari setting `customer_password_min`.
- **Lupa password**: tombol kirim ulang kode di langkah verifikasi.
- **Lainnya**: hint pada field kontak yang terkunci, saldo tampil di halaman beli untuk teman, tab antara Riwayat Order dan Riwayat Aktivasi, serta link login admin dihapus dari halaman login pelanggan.

## [0.1.16] - 2026-10-15

### Keamanan

- **Pengaturan rahasia dienkripsi**: token Telegram, password SMTP, secret webhook, password GOWA, kunci Tripay dan Duitku, dan token metrics kini disimpan terenkripsi (AES-GCM, kunci yang sama dengan secret NAS, awalan `enc1:`) dan didekripsi saat dibaca. Nilai lama yang masih teks biasa tetap terbaca dan dienkripsi saat start. Impor PHPNuxBill menyimpannya terenkripsi. Restore dari backup dengan kunci lain ditolak.

- **Batas `shared_users` tidak lagi terlewati saat query gagal**: jika daftar sesi aktif tidak bisa dibaca, login ditolak, sama seperti batas waktu dan kuota. Sebelumnya error diabaikan dan login dianggap tanpa sesi lain.

### Diperbaiki

- **Harga tidak lagi dihitung tanpa pajak atau tagihan saat database gagal dibaca**: recharge, preview, order gateway, dan auto-renew kini gagal dengan error. Sebelumnya setting pajak atau atribut tagihan pelanggan yang gagal dibaca dianggap kosong, sehingga pelanggan bisa ditagih kurang.

## [0.1.15] - 2026-10-14

### Keamanan

- **Pengaturan rahasia dienkripsi**: token Telegram, password SMTP, secret webhook, password GOWA, kunci Tripay dan Duitku, dan token metrics kini disimpan terenkripsi (AES-GCM, kunci yang sama dengan secret NAS, awalan `enc1:`) dan didekripsi saat dibaca. Nilai lama yang masih teks biasa tetap terbaca dan dienkripsi saat start. Impor PHPNuxBill menyimpannya terenkripsi. Restore dari backup dengan kunci lain ditolak.

- **`/radius.php` tidak lagi terbuka lewat reverse proxy di host yang sama**: dengan `radius_rest_allow` kosong, request yang membawa header proxy (`X-Forwarded-For`, `X-Real-IP`, `Forwarded`, `CF-Connecting-IP`) ditolak. Sebelumnya, di belakang Nginx atau cloudflared lokal, semua klien internet terlihat datang dari loopback.
- **Header keamanan di semua respons**: `X-Frame-Options: DENY`, `X-Content-Type-Options: nosniff`, dan `Referrer-Policy: same-origin`.

### Performa

- **RADIUS UDP 8x lebih kuat**: batas login per detik dengan 2 CPU dan 50.000 pelanggan naik dari sekitar 250/s menjadi 2000/s. Diukur dengan `bench/radius`.
  - `sqlite_stat4` dihapus setelah `PRAGMA optimize`. Sampel STAT4 membuat SQLite meng-compile ulang query login di setiap eksekusi.
  - Daftar NAS di-cache selama 2 detik. Sebelumnya tabel NAS dibaca tiga kali per paket.
  - Cache retransmit tidak lagi memindai semua entri per paket.
  - Penghitung login gagal tidak lagi memindai semua entri per kegagalan. Serangan spray username memakan sebagian besar CPU.
  - Paket di atas kapasitas langsung di-drop (`radius_packets_shed_total`), sehingga memori tetap terbatas dan sisa paket tetap dijawab sebelum NAS menyerah.

- **Accounting RADIUS 10x lebih cepat di disk sungguhan**: paket accounting yang datang bersamaan kini ditulis dalam satu transaksi (group commit), dengan satu `fsync` untuk semuanya. Balasan ke NAS tetap dikirim setelah data tersimpan. Diukur di 1 core dengan DB di ext4 NVMe dan 5000 pelanggan: 150/s menjadi 1500/s. Di SD card atau eMMC, yang `fsync`-nya lebih lambat, selisihnya lebih besar.
- **Login RADIUS lebih ringan**: data pelanggan dan paket aktif diambil dengan satu query, bukan dua. Secret NAS dan setting yang dipakai RADIUS di-cache 2 detik. Login di 1 core naik dari 200/s (v0.1.14) menjadi 1100/s.
- **Tidak macet saat menunggu disk di perangkat 1 core**: gobill memakai minimal 2 thread Go (`GOMAXPROCS`). Dengan satu thread, setiap `fsync` SQLite menghentikan seluruh aplikasi, termasuk pembacaan paket RADIUS.
- **Buffer socket RADIUS 4 MB**: lonjakan paket tidak lagi dibuang kernel (`RcvbufErrors`). Linux membatasinya dengan `net.core.rmem_max`.
- **Dashboard admin 3x lebih cepat dengan banyak transaksi**: index baru `transactions_income_idx` (migrasi 0019) membuat total pendapatan (hari ini, bulan ini, dan 12 grafik bulanan) dihitung dari index saja. Dengan 60.000 transaksi, dashboard naik dari 3,4 menjadi 11,3 halaman/s.
- **Daftar pelanggan admin 2,8x lebih cepat**: tampilan default (tanpa pencarian, filter, atau urutan) membaca satu halaman langsung dari urutan id, tanpa mengurutkan semua pelanggan. Totalnya memakai hitungan biasa. Pencarian kosong tidak lagi menjalankan `LIKE` di setiap baris. Dengan 5000 pelanggan, halaman naik dari 28 menjadi 78/s.
- **Memori menyesuaikan perangkat**: `GOMEMLIMIT` otomatis diisi dari batas cgroup atau RAM sistem, dan cache SQLite dikecilkan pada budget 256 MB atau kurang. Dengan batas 64 MB dan 5000 pelanggan di satu core, gobill sebelumnya mati kena OOM saat beban tinggi. Sekarang gobill tetap berjalan.

### Perbaikan

- **Retransmit tetap dikenali saat trafik tinggi**: cache retransmit penuh mulai sekitar 333 paket/s, lalu berhenti mendeteksi duplikat. Accounting dan voucher bisa terproses dua kali saat banyak router reconnect bersamaan.
- **Memori penghitung login gagal kini terbatas**: spray username tidak lagi membuat map tumbuh tanpa batas.

### Lainnya

- `GOBILL_PPROF` menyalakan profiler Go di alamat lokal untuk benchmark.
- `bench/radius`: load generator RADIUS (ramp, spike, mixed dengan serangan).
- CI menjalankan test dengan `-race`.

## [0.1.14] - 2026-10-13

### Perbaikan

- **SMS kini memakai kode negara**: nomor `08...` diubah dengan `country_code_phone`, sama seperti WhatsApp. Gateway SMS yang butuh `62...` tidak lagi gagal.
- **Hapus pelanggan mengeluarkannya dari router**: pelanggan yang dihapus kini dihapus dari router, walaupun paketnya punya profil expired. Sebelumnya pelanggan itu dipindah ke profil expired dan tertinggal di router.
- **Recharge admin tidak menawarkan Balance saat saldo dimatikan**: metode Balance hanya muncul bila `enable_balance` bukan `no`. Request yang tetap memakai Balance ditolak tanpa memotong saldo.

## [0.1.13] - 2026-10-13

### Dokumentasi

- README dibuat netral: bagian tentang kekurangan PHPNuxBill diganti dengan tujuan gobill, dan bagian baru **Untuk pengguna PHPNuxBill** berisi cara impor, tautan ke advisory keamanan resmi PHPNuxBill, serta langkah mengurangi risiko.
- Audit kode lama tidak lagi merinci dua temuan keamanan PHPNuxBill yang belum diumumkan. Temuan itu dilaporkan secara privat ke pengelola PHPNuxBill.

## [0.1.12] - 2026-10-13

### Perbaikan

- **Admin tidak lagi ter-logout saat request dibatalkan**: jika browser membatalkan request, misalnya karena pindah halaman sebelum halaman selesai dimuat, error database dianggap sesi rusak dan sesi admin dihapus. Kini error selain "akun tidak ada" menampilkan halaman error tanpa menghapus sesi. Hal yang sama berlaku untuk portal pelanggan.
- **RADIUS REST sekitar 2,5 kali lebih cepat di bawah beban**: query yang sering dipakai kini disiapkan sekali sebagai prepared statement, bukan di-parse ulang setiap kali. Pool koneksi SQLite juga tetap terbuka, sehingga koneksi tidak dibuka ulang di tengah beban.
- **Login RADIUS lambat setelah instalasi atau impor**: database baru belum punya statistik query planner, sehingga setiap login RADIUS memindai semua langganan aktif. Dengan 5.000 pelanggan, throughput hanya sekitar 3% dari normal sampai pembersihan harian pertama berjalan. Statistik kini diperbarui saat start dan setelah impor.
- **Impor dari PHPNuxBill jauh lebih cepat**: password pelanggan kini di-hash dengan bcrypt di semua core CPU, tidak lagi satu per satu. Sebelumnya impor 5.000 pelanggan butuh sekitar 25 menit di laptop.
- **Daftar pelanggan lebih cepat**: query daftar pelanggan kini mengurutkan id saja, lalu menghitung paket dan masa aktif hanya untuk baris di halaman itu. Dengan 5.000 pelanggan, waktu muat halaman turun dari sekitar 170 ms menjadi sekitar 70 ms.

### Dokumentasi

- README ditulis ulang: ucapan terima kasih untuk PHPNuxBill, alasan penulisan ulang, hasil benchmark, dan tech stack.
- Skrip benchmark `bench/run.sh` membandingkan PHPNuxBill dan gobill dengan data dan host yang sama.

## [0.1.11] - 2026-10-12

### Fitur

- **Isolir: isolasi penuh dengan daftar izin**: pelanggan yang diisolir kini tidak bisa memakai aplikasi atau situs apa pun, kecuali host di pengaturan baru **Diizinkan saat diisolir** (bawaan WhatsApp, supaya pelanggan bisa menghubungi admin). Tambahkan host aplikasi bank di sana. Perintah RouterOS kini satu blok yang ditempel sekaligus dan berurutan, di atas aturan accept umum. Aturan drop opsional dihapus karena sudah termasuk di blok.
- Batasan RouterOS 6: host wildcard dipelajari dari koneksi TLS saat aplikasi terhubung, dan media WhatsApp dari host CDN yang berubah kadang gagal. Lihat [Setup MikroTik](docs/id/mikrotik.md#isolir).

### Perbaikan

- Profil bandwidth isolir bernama netral **Isolir** (sebelumnya "Isolir 64k"), karena kecepatannya bisa diubah di tab Isolir. Nama lama diganti saat kecepatan isolir disimpan.
- Pesan isolir bawaan tidak lagi menjanjikan internet pelan untuk WhatsApp dan aplikasi bank. Berlaku untuk instalasi yang belum pernah menyimpan pesan.

## [0.1.10] - 2026-10-12

### Perbaikan

- **Pelanggan isolir bisa logout dari hotspot**: aturan NAT isolir kini memakai `dst-address-type=!local`, sehingga halaman login dan logout hotspot di router tetap bisa dibuka. Sebelumnya semua port 80 dialihkan ke halaman isolir, termasuk `http://192.168.20.1/logout`. Pengaturan baru **Alamat hotspot** menambah tombol **Keluar / pakai akun lain** di halaman isolir, dan variabel `[[logout_url]]` untuk HTML sendiri.
- **Halaman isolir tidak lagi menawarkan pembayaran**: QRIS, pengaturan "Tampilkan QRIS", dan variabel `[[qris_image]]` dihapus dari halaman isolir dan pratinjaunya. Tombol **Hubungi admin** kini menjadi aksi utama di atas form voucher. Data merchant asli dihapus dari semua tes.
- **Kartu QRIS** di halaman pembayaran `/qris`: menampilkan nama perusahaan, nama merchant, NMID, penyedia, nominal yang terkunci, dan pengecekan penerima sebelum membayar. Bisa dicetak tanpa elemen lain.

## [0.1.9] - 2026-10-12

### Fitur

- **Portal pelanggan ditata ulang (HP lebih dulu)**: kartu paket dengan sisa waktu, bar masa aktif, saldo, dan satu tombol Beli/Perpanjang; kartu koneksi live (online/offline, perangkat, kecepatan sekarang dengan meter 5 segmen dibanding kecepatan paket, data sesi ini) yang diperbarui tiap 15 detik; kartu pemakaian (kuota terpakai, hari ini, grafik 7 hari); riwayat koneksi pindah ke halaman sendiri, dikelompokkan per hari; tab navigasi di bawah layar HP.

### Perbaikan

- Sesi online: angka ringkasan, meter, dan pembaruan tiap 10 detik kini tampil. Script halaman dimuat sebelum Alpine, sehingga komponen live tidak lagi kosong.

## [0.1.8] - 2026-10-12

### Perbaikan

- File CSS/JS kini memakai URL berversi dan gobill mengirim header cache sendiri, sehingga setelah upgrade browser atau Cloudflare tidak lagi menyajikan tampilan lama.

## [0.1.7] - 2026-10-12

### Fitur

- **Setup cepat**: wizard langkah demi langkah untuk SuperAdmin (usaha, router/NAS dengan perintah MikroTik siap salin dan indikator paket RADIUS live, kecepatan, paket, WhatsApp, QRIS, Tripay, Isolir, voucher uji). Menggantikan checklist di dashboard. Setelah impor PHPNuxBill, langkah yang sudah berisi data menjadi verifikasi.
- **Sesi online live**: meter kecepatan 5 segmen per sesi (hijau/kuning/merah dibanding kecepatan paket), ringkasan per NAS dan paket, throughput total, sparkline 24 jam, diperbarui tiap 10 detik tanpa reload.
- **Semua tabel**: "Menampilkan X–Y dari N" dan pilihan 20/50/100 baris; filter tetap saat pindah halaman.
- **Message-Authenticator per NAS**: Otomatis (bawaan; wajib setelah NAS pernah mengirimnya), Selalu wajib, atau Tidak wajib (NAS lama). Atribut ganda atau rusak selalu ditolak.
- **Diagnosa secret RADIUS salah**: log dengan IP dan nama NAS (dibatasi sekali per menit), metric `radius_bad_secret_total`, lencana di Status Sistem, dan alert operator setelah 10 paket berturut-turut.
- **Update satu perintah**: `sudo gobill update` mengambil rilis terbaru dari GitHub, memeriksa checksum `SHA256SUMS`, membuat backup database, memasang binary, lalu memeriksa `/health`. Jika pemeriksaan gagal, binary dan database dipulihkan otomatis. `--version vX.Y.Z` memasang rilis tertentu.
- **Rollback**: `sudo gobill rollback` kembali ke binary sebelumnya, dan menawarkan pemulihan backup pra-update jika update sempat menjalankan migrasi.
- **Pemeriksaan versi baru**: sekali sehari gobill memeriksa rilis terbaru di GitHub. SuperAdmin melihat lencana di header jika ada versi baru. Matikan dengan pengaturan `update_check`.
- Rilis menyertakan file `SHA256SUMS`. Salinan `sha256sums.txt` tetap ada.
- **Paket Isolir milik sistem**: disembunyikan dari daftar paket, bandwidth, pencarian, dan semua pilihan paket, serta ditolak di server. Kecepatannya diatur di tab Isolir.
- **Template pesan**: daftar variabel per template yang bisa diketuk untuk disisipkan, tombol kembali ke bawaan, dan template kosong otomatis memakai teks bawaan.
- **Nomor WhatsApp bersama**: pengaturan "Satu nomor WhatsApp per akun" (bawaan: tidak). Lupa username mengirim semua akun pada nomor itu.
- Pesan `invoice_balance` dikirim saat isi saldo, seperti PHPNuxBill.
- Pengaturan baru di Sistem & keamanan: `radius_rest_allow` (khusus SuperAdmin), `log_keep_days`, `backup_keep`.
- Form paket ditata ulang: Layanan dan Cara bayar, masa aktif satu baris, bagian "Saat paket habis", perangkat dipilih lebih dulu, ringkasan live, tombol simpan menempel.
- Navigasi lebih halus: prefetch saat kursor atau jari menyentuh tautan, transisi antar halaman, tab Pengaturan berganti di tempat, sidebar mengingat grup yang terbuka dan posisi scroll, ikon sidebar berwarna per grup.
- Dashboard: Aktif/Kedaluwarsa dan total pelanggan dalam satu kartu.
- `govulncheck` berjalan di CI.

### Perubahan perilaku

- **Alamat login berubah**: login pelanggan sekarang di `/login`, dan login admin di `/admin/login`. Login 2FA admin pindah ke `/admin/login/2fa`. `/portal/login` dihapus. `GET /` membuka `/admin` untuk admin yang sudah login, `/portal` untuk pelanggan yang sudah login, dan `/login` untuk yang lain. Tautan login di pesan WhatsApp memakai `app_url` + `/login`.
- **Tab Pengaturan ditata ulang**: Umum, Lokalisasi, Pelanggan & tagihan, Pembayaran, Integrasi, Notifikasi, Isolir, Promosi, Tampilan, Sistem & keamanan. Tab Lain-lain dihapus. Backup, impor, dan restore pindah ke `/admin/settings/system/...`. Menu Payment Gateway di sidebar menjadi "Pembayaran online" di grup Laporan.
- **Nomor telepon dinormalkan** ke format `62…` saat disimpan, dan data lama dinormalkan sekali saat start.
- **Perintah MikroTik di tab Isolir** memakai alamat LAN dan port dari `GOBILL_HTTP`, bukan `app_url`. Isi `GOBILL_HTTP` dengan IP LAN, misalnya `192.168.99.2:8090`. Aturan drop untuk isolasi penuh kini opsional.
- Migrasi 0018 (kolom `nas.ma_seen`) berjalan otomatis. Rollback dari versi ini butuh restore backup database.
- Go 1.26.9.

### Perbaikan

- Klien terisolir kini melihat halaman isolir walau membuka situs atau path apa pun, bukan redirect ke `/admin` (#1).
- Potong saldo dalam satu query atomik, sehingga dua pembayaran bersamaan tidak bisa membuat saldo minus (#3).
- Counter accounting RADIUS tidak bisa turun oleh Interim/Stop yang datang terlambat; counter negatif dianggap 0 (#3).
- Gagal menghitung pemakaian kuota data atau waktu kini menolak login, bukan dianggap 0 (#5).
- Cache peringatan NAS tak dikenal dibatasi; body `/radius.php` dibatasi 64 KiB dan form rusak ditolak (#4).
- Prefetch tidak mengubah sesi, sehingga pesan sekali tampil tidak hilang.
- Footer portal menampilkan `v0.1.x`, bukan `vv0.1.x`.
- `filippo.io/edwards25519` v1.1.1.

## [0.1.6] - 2026-10-11

### Fitur

- **Isolir**: tab pengaturan sendiri (khusus SuperAdmin). Pelanggan yang paketnya habis dipindah ke paket isolir (bawaan 64 kbps, 30 hari) dengan address-list MikroTik `isolir`. Halaman `/isolir` menampilkan nama, paket terakhir, QRIS bernominal, tombol chat admin, form voucher, dan promosi. Mode HTML kustom dengan variabel `[[...]]` berjalan dalam sandbox browser. Perintah MikroTik siap salin.
- **Promosi**: tab sendiri (khusus SuperAdmin), blok gambar + teks + link, tampil di halaman isolir dan opsional di dashboard portal sebagai kartu kecil yang bisa ditutup. Migrasi 0016.
- **Akses paket**: setiap paket **Publik** (dijual di portal) atau **Khusus admin** (hanya admin yang memberikan). Paket khusus admin diperpanjang otomatis bila auto-renew pelanggan aktif; paket Rp 0 gratis. Migrasi 0017.
- **Daftar pelanggan 3 kolom**: username, password, nomor WhatsApp. Akun langsung aktif. Panjang minimal password diatur `customer_password_min` (bawaan 4); password sama dengan username dan password umum selalu ditolak.
- **Batas perangkat penuh**: pilihan *Keluarkan perangkat terlama* (bawaan) atau *Tolak login baru*, untuk ponsel dengan MAC acak.
- **Tambah pelanggan + langsung aktifkan paket** (Cash) dalam satu form, dan opsi kirim username + password lewat WA saat admin membuat akun.
- **Isi ulang massal** paket yang sama dari daftar pelanggan, dengan halaman konfirmasi dan token sekali pakai.
- **Reset password admin**: `gobill reset-admin-password <username> [--disable-2fa]` dan tombol khusus SuperAdmin.
- Diagnosa pelanggan lebih lengkap, kolom **Tanggal habis** di daftar pelanggan, badge **Hari ini**, link 2FA di menu profil, checklist setup awal mencakup WhatsApp, QRIS, Tripay, dan Isolir.

### Perubahan perilaku

- Pesan expired dikirim **10 menit** sebelum paket habis secara bawaan (`expired_notify_minutes_before`; `0` = saat habis).
- Portal tidak pernah menjual paket Rp 0. Paket publik Rp 0 tidak diperpanjang otomatis.
- Aturan password pelanggan juga berlaku saat admin mengisi password.
- Istilah: "Tanggal habis" dan "Tambah Saldo".

### Upgrade dari 0.1.5

1. Backup dulu. Migrasi 0016 dan 0017 berjalan otomatis saat start.
2. Ubah paket internal (staf, teknisi) menjadi **Khusus admin**.
3. Untuk *Keluarkan perangkat terlama* agar benar-benar memutus perangkat lama, daftarkan router sebagai NAS dengan secret-nya.

## [0.1.5] - 2026-10-11

### Perubahan nama

- Aplikasi sekarang bernama **gobill** di semua tempat: binary `gobill`, variabel lingkungan `GOBILL_*`, `/etc/gobill`, `/var/lib/gobill`, layanan `gobill.service`, user sistem `gobill`, database bawaan `gobill.db`, cookie `gobill_session`, dan nama file backup `gobill-*`.

### Fitur

- Pencarian global di navbar (`/` atau `Ctrl+K`): pelanggan, paket, router, NAS, voucher, invoice, langganan, halaman menu, setiap kolom pengaturan, dan aksi cepat. Hasil mengikuti role.
- Pesan expired bisa dikirim lebih awal: `expired_notify_minutes_before`. Satu pesan per periode, tidak ada pesan tambahan (migrasi 0015).
- Tombol uji untuk setiap integrasi: Telegram, gateway pesan, email, webhook, GOWA, dan cek koneksi Tripay.
- Satu URL gateway pesan untuk WhatsApp dan SMS (`wa_url`). Bagian GOWA diberi nama jelas dengan tautan ke proyeknya.
- Pengaturan `admin_extend`: siapa yang boleh memakai tombol Perpanjang di daftar langganan, atau matikan.
- Gambar QRIS aktif ditampilkan di pengaturan Payment Gateway.
- Halaman detail pelanggan lebih padat: strip status, data dua kolom, kartu Recharge di samping.
- Panduan dalam aplikasi dua bahasa (ID dan EN) dengan pemilih dokumen. Dokumentasi ditata ulang ke `docs/id`, `docs/en`, dan `docs/internal`.
- `tools/dev.sh` untuk menjalankan instance pengembangan lokal.

### Perbaikan

- Simpan pengaturan General dengan beberapa gambar sekaligus tidak lagi ditolak.
- Cek router yang berhasil langsung mencatat router online.
- Kartu Voucher Stock hanya menampilkan paket yang punya voucher.
- Kotak hari di tombol Perpanjang diberi label.

### Upgrade dari 0.1.4

1. Ganti variabel lingkungan `NUXBILL_*` menjadi `GOBILL_*` di file konfigurasi.
2. Pindahkan `/etc/nuxbill` ke `/etc/gobill` dan `/var/lib/nuxbill` ke `/var/lib/gobill`, lalu pasang `gobill.service` menggantikan `nuxbill.service`.
3. Pelanggan dan admin perlu login ulang karena nama cookie berubah.
4. Migrasi 0015 berjalan otomatis saat start. Backup dulu.

## [0.1.4] - 2026-10-10

### Keamanan

- **Pengaturan rahasia dienkripsi**: token Telegram, password SMTP, secret webhook, password GOWA, kunci Tripay dan Duitku, dan token metrics kini disimpan terenkripsi (AES-GCM, kunci yang sama dengan secret NAS, awalan `enc1:`) dan didekripsi saat dibaca. Nilai lama yang masih teks biasa tetap terbaca dan dienkripsi saat start. Impor PHPNuxBill menyimpannya terenkripsi. Restore dari backup dengan kunci lain ditolak.

- `/radius.php`: `radius_rest_allow` kosong sekarang berarti hanya loopback (sebelumnya semua IP boleh).
- `GOBILL_HTTPS` aktif secara default: cookie sesi selalu diberi flag `Secure`. `GOBILL_HTTPS=0` untuk opt-out.
- Pembatas login per username (10 kegagalan dalam 15 menit) selain per IP. Tabel kegagalan dibatasi ukurannya.
- `trust_proxy=yes` hanya membaca `X-Forwarded-For` dari loopback atau dari `trusted_proxies`. Allow-list `/radius.php` tidak pernah memakai `X-Forwarded-For`.
- Pembatas tebak voucher per NAS (100 kegagalan dalam 15 menit), selain per NAS dan MAC.
- Pembatas kirim OTP kontak: per IP 5 kali dalam 15 menit; per nomor jeda 60 detik dan maksimal 5 kali per jam.
- Verifikasi dua langkah (TOTP) opsional untuk akun admin, dengan 8 kode pemulihan sekali pakai. SuperAdmin bisa mereset 2FA admin lain.
- Kata sandi pelanggan minimal 8 karakter (registrasi, ganti, reset, dan edit oleh admin).
- Kata sandi admin pertama tidak lagi dicetak ke log, tetapi ditulis ke `initial-admin-password.txt` (mode 0600) di folder database.
- Cetak voucher hanya untuk peran staf (SuperAdmin, Admin, Agent, Sales).
- Lupa kata sandi memberi balasan yang sama untuk akun yang ada maupun tidak.
- `/health` hanya memuat `status` dan `db`. Versi dan sisa disk pindah ke `/metrics` dan `/admin/status`.

### Fitur

- `start_on_first_login`: masa aktif paket RADIUS mulai saat login RADIUS pertama, bukan saat recharge.
- QRIS statis: unggah foto QRIS merchant di Settings > Payment Gateway. Sistem menyimpan teks QRIS, membuat QR terkunci nominal untuk setiap recharge (halaman `/qris`), dan mengirim tautannya lewat WhatsApp. Pembayaran QRIS tetap dikonfirmasi manual.
- `app_url` terisi otomatis dari alamat yang dipakai admin pertama kali login. Field "App URL" ada di Settings.
- Sakelar global `notify_customers` (semua pesan ke pelanggan) dan `notify_otp` (kode OTP).
- Impor PHPNuxBill dari file backup JSON: `gobill import --json=...`, dan halaman admin (Settings > Miscellaneous) dengan pratinjau, konfirmasi, serta backup otomatis sebelum impor.
- Restore database dari UI (SuperAdmin) dengan restart otomatis. Data saat ini dibackup dulu.
- Salinan mirror backup harian di luar perangkat (`GOBILL_BACKUP_MIRROR`), dengan percobaan ulang tiap jam.

### Database & performa

- Migrasi 0011: kolom `subscriptions.pending_start` untuk `start_on_first_login`.
- Migrasi 0012: indeks untuk pencarian login RADIUS, sesi, langganan, voucher, dan transaksi.
- Migrasi 0013: `payment_requests` menyimpan snapshot pelanggan. Relasi ke pelanggan memakai `ON DELETE SET NULL`, sehingga pembayaran tetap tercatat setelah pelanggan dihapus.
- Migrasi 0014: kolom dan tabel 2FA admin (`admin_recovery_codes`).
- Pragma SQLite: WAL, `synchronous=FULL`, `busy_timeout`, dan foreign key aktif.
- Retensi: `log_keep_days` bawaan 90 hari bila belum diisi (sebelumnya disimpan selamanya). Log, sesi RADIUS tertutup, pesan inbox terbaca, dan pembayaran belum lunas yang lama dihapus per batch 5000 baris.
- Sesi RADIUS terbuka yang tidak diperbarui selama 1 jam ditutup otomatis pada waktu pembaruan terakhirnya.

### Operasional & monitoring

- Halaman Status Sistem (`/admin/status`, JSON di `/admin/status.json`): aplikasi, penyimpanan, RADIUS, job, notifikasi, pembayaran, keamanan, dan backup.
- Endpoint `/metrics` format Prometheus, dilindungi bearer token yang dibuat di Settings > Integrations. Tanpa token, endpoint ini 404.
- Alert operator otomatis (Telegram, WhatsApp, atau keduanya lewat `alert_channel`): disk hampir penuh, NAS diam (`alert_nas_silent_minutes`), job atau kanal notifikasi gagal berulang, brute force, backup lokal terlambat atau mirror gagal, restart setelah berhenti tidak normal, dan callback pembayaran lunas untuk pelanggan yang sudah dihapus.
- Endpoint `/health` untuk uptime monitor.
- `deploy/install.sh` menunjuk ke `initial-admin-password.txt`, bukan ke log.

### Perubahan perilaku dan konfigurasi (perlu diperhatikan saat upgrade dari 0.1.3)

1. Backup database dan file `gobill.db.key` dulu. Migrasi 0011 sampai 0014 berjalan otomatis saat start.
2. `radius_rest_allow` kosong sekarang hanya loopback. Jika FreeRADIUS berjalan di host lain, isi dengan IP-nya. Jika tidak, `/radius.php` menolak permintaan.
3. `GOBILL_HTTPS` aktif secara default. Jika UI diakses lewat HTTP polos ke IP LAN, set `GOBILL_HTTPS=0`, karena browser tidak mengirim cookie `Secure` di sana.
4. Di belakang reverse proxy: set `trust_proxy=yes`. Jika proxy tidak di host yang sama, isi juga `trusted_proxies`. Tanpa ini, IP klien yang tercatat dan pembatas login adalah IP proxy.
5. Kata sandi pelanggan baru dan yang diganti harus minimal 8 karakter. Kata sandi lama tidak diubah.
6. Kata sandi admin pertama ada di `initial-admin-password.txt` di folder database, bukan di log. Hapus file itu setelah login dan ganti kata sandi.
7. `/health` hanya mengembalikan `status` dan `db`. Monitor yang membaca versi atau sisa disk dari `/health` perlu pindah ke `/metrics` atau `/admin/status.json`.
8. `log_keep_days` bawaan 90 hari. Jika ingin menyimpan selamanya, set `0`.
9. Pembatas login juga berlaku per username. Sepuluh kegagalan dalam 15 menit memblokir username itu sementara.
10. Alert operator baru aktif setelah `telegram_bot` atau kanal WhatsApp diatur di Integrations. Pastikan nomor dan ID tujuan sudah benar agar tidak ada alert yang hilang.
11. Peran Report tidak bisa lagi mencetak voucher.

## [0.1.3] - 2026-10-10

### Added

- Redesigned login pages: admin "control room" split layout and a phone-first customer login with WhatsApp help.
- Customer portal dashboard: active plan countdown, data/time usage bars, connection status with masked MAC, paginated connection history, last login, recent transactions.
- Recharge confirmation as a modal on the recharge page and customer page.
- Reports compute totals in SQL and paginate rows; portal order and activation history paginated; "view all transactions" per customer.

### Changed

- Invoice numbers are now `INV-YYMM-NNNNNN` (global sequence; imported invoices keep their numbers).
- Light mode uses softer off-white surfaces; custom accent colours are toned down in dark mode (contrast still WCAG AA).
- Settings > General simplified: grouped sections, login-page overrides under "advanced", unused legacy fields hidden (values kept).

## [0.1.2] - 2026-10-10

Still pre-1.0: behaviour parity with PHPNuxBill, UI and operator workflow. Not yet field-tested against the WhatsApp server or in a parallel run.

### Added

- WhatsApp sent straight to the "Alternative WhatsApp Gateway" server (`alt_wga_*` settings), with a test button; a `wa_url` pointing at the old PHP plugin is ignored.
- Daily summary for the operator via Telegram and/or WhatsApp.
- `gobill import --notifications` imports the PHP notification templates; customer attributes (`Bill`, `Invoice`, `Expired Date`) are imported and honoured.
- Recharge page with a customer picker and a customer summary panel that warns about an active package (double charge guard); the same picker on Add balance and Redeem voucher.
- Bulk delete for vouchers and coupons, prune of used vouchers older than 3 months, message to selected customers, bulk disconnect of online sessions.
- Live search, filters, sorting and reset on lists; global customer search in the header.
- Customer "Diagnosa" card, dashboard "Network" card with router/NAS health and a live router check, collapsible dashboard cards, rolling 12-month charts.
- In-app guide (Panduan) rendered from the operator docs.
- Theme control in the header: light/dark/system, accent colour, density, text size; dark logo variants; PWA manifests.
- Short explanation on every page, toast notifications, footer with version.

### Changed

- Business behaviour aligned with PHPNuxBill after an audit (docs/internal/paritas-bisnis.md): extend restarts expired subscriptions, recharge refused for non-Active customers, one price formula (plan or Invoice, coupon, tax, bills), payment methods from `payment_usings` plus Recharge Zero, dashboard income excludes balance-paid rows and uses `reset_day`, data usage resets on reactivation, cumulative time limit in the built-in RADIUS.
- Deleting a customer keeps the transactions and removes active plans from the router.
- Username can be edited and is synced to the router.
- New design system (tokens, typography, spacing), light sidebar, phone layout without horizontal overflow.
- `internal/web` and `internal/billing` files grouped by feature (move only).

### Fixed

- Router failure during recharge is now shown to the operator instead of "Recharge Successful".
- Notification placeholders like `[[price]]` are filled; unknown ones are removed.
- Settings show the stored value of every field, including image previews.

## [0.1.1] - 2026-10-09

### Added

- License GPL-3.0-or-later, NOTICE, CONTRIBUTING, issue/PR templates.

### Changed

- Go module path is now `github.com/frand-kod/gobill` (was `github.com/frand-kod/nuxbill-go`).

### Fixed

- CI: committed `web/static/app.css` was stale, so the CSS freshness check failed.

## [0.1.0] - 2026-10-09

First release: a single-binary rewrite of PHPNuxBill (MikroTik hotspot and PPPoE billing).

### Added

- Billing core: plans, customers, recharge, deposit and subscriptions, with balances stored as integer rupiah and atomic balance changes.
- MikroTik driver with RouterOS API mode. *Field-tested* (RouterOS 6.49.22): connection, profile sync, recharge, queues, expiry, and plan changes.
- Built-in RADIUS server (auth and accounting), plus FreeRADIUS-compatible REST endpoint `/radius.php`, hotspot voucher login, and CoA Disconnect. *Field-tested:* built-in RADIUS auth and accounting. *Untested:* CoA re-test after the NAS-IP fix, and FreeRADIUS REST.
- Customer portal: balance orders, voucher activation, extend, balance transfer, OTP, and inbox.
- Tripay payment gateway flow. *Untested:* Tripay sandbox.
- Admin UI: dashboard widgets, reports and invoices, coupons, maps and ODP, custom fields, static pages, admin users, router monitor, and admin logs.
- Notifications and a reminder job, with webhook in place of the old plugin system.
- Import from a PHPNuxBill MySQL database, run in a single transaction with a dry-run report.
- Daily database backup, maintenance mode, and clock guard for hardware without an RTC. *Untested:* STB hardware.
- Release CI for linux amd64, arm64, and armv7, with `sha256sums.txt`.

### Security

- bcrypt for admin and customer passwords. Legacy SHA-1 hashes are rehashed on first login.
- AES-GCM encryption for router, customer, and NAS secrets.
- CSRF protection, brute-force throttles for login, voucher, and OTP, and RADIUS per-user auth throttles.
- Sessions are revoked when a password, role, or status changes.
- RADIUS hardening: strong NAS secrets, duplicate request detection, and Message-Authenticator on responses (BlastRADIUS).
- Notification errors are redacted before logging, so tokens and API keys do not leak.

### Fixed

- Hotspot and PPPoE users created with an empty password.
- Empty timezone setting fell back to UTC.
- The REST path reset brute-force throttles; now one shared RADIUS server holds them.
- `GOBILL_RADIUS=` (empty) did not disable the UDP listener.
- CoA sent the wrong NAS-IP-Address. Also decodes Error-Cause and logs unknown NAS.
- Requests from unregistered NAS were dropped without a log entry.
