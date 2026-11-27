# Catatan Wawancara dan Demo

## 1. Cerita 30 detik

"Ini aplikasi izin kerja dan pemadaman terencana. Backend Go hanya pustaka standar, frontend React. Fokusnya tiga hal: jadwal pemadaman di penyulang yang sama tidak boleh bentrok, persetujuan harus berurutan sesuai peran, dan pekerjaan tidak bisa dimulai sebelum checklist K3 lengkap. Semua aturan ada di backend dan diuji, termasuk kasus dua penyetuju menekan tombol bersamaan. Saya memakai AI untuk mempercepat, tetapi setiap aturan saya kunci dengan test."

## 2. Alur demo 5 menit

1. Masuk sebagai **Rina**. Dasbor: rencana pemadaman 7 hari, pelanggan × jam.
2. **Izin baru** di PYL-01, satu gardu, pada jam yang sama dengan izin `…-0004`. Panel kanan langsung merah: bentrok. Tombol ajukan mati.
3. Ganti jam agar tidak bentrok. Tambah 4 gardu: jenjang otomatis bertambah **Manajer** karena pelanggan > 1000. Ajukan.
4. Ganti ke **Sari (K3)**, buka izin tadi: tidak ada tombol, karena belum giliran K3. Jelaskan bahwa tombol berasal dari field `tindakan` yang dihitung backend.
5. Ganti ke **Dimas**, setujui. Stepper berpindah ke K3.
6. Buka **Kalender** minggu depan: izin PYL-06 bertumpuk di jalur terpisah dengan garis putus-putus.
7. Ganti ke **Agus**, buka izin `…-0003`. Coba Mulai: ditolak karena checklist PRA belum lengkap. Centang 2 butir, Mulai berhasil.
8. Tunjukkan `TestPersetujuanBersamaanTidakMeloloskanDuaIzinBentrok`.

## 3. Pertanyaan yang mungkin muncul

**Bagaimana mendeteksi bentrok jadwal?**
Dua rentang [mulai, selesai) bertumpang bila A.mulai < B.selesai dan B.mulai < A.selesai. Rentang setengah terbuka membuat pekerjaan 08–10 dan 10–12 tidak dianggap bentrok. Bentrok dengan izin yang sudah disetujui menolak pengajuan. Bentrok dengan izin yang baru diajukan hanya memberi peringatan, karena salah satunya mungkin ditolak nanti.

**Kalau dua izin bentrok sama-sama diajukan, lalu disetujui bersamaan?**
Ada dua pengaman. Pertama, bentrok diperiksa ulang di jenjang persetujuan terakhir. Kedua, semua operasi tulis di service memakai mutex, sehingga pemeriksaan dan penyimpanan tidak bisa disela. Test-nya menjalankan dua goroutine 20 kali, dan saya sudah membuktikan test itu gagal bila mutex dihapus.

**Di produksi dengan banyak server?**
Mutex hanya berlaku di satu proses. Di PostgreSQL saya akan memakai transaksi, ditambah constraint eksklusi `EXCLUDE USING gist (penyulang_id WITH =, tstzrange(mulai, selesai) WITH &&)` untuk izin berstatus terkunci, sehingga database sendiri menolak bentrok.

**Kenapa token dibuat manual?**
Untuk memahami cara kerjanya: isi token bisa dibaca, tetapi tanda tangan HMAC dengan rahasia server membuatnya tidak bisa diubah. Di produksi saya akan memakai pustaka JWT yang sudah teruji, menambah pencabutan token, dan menyimpan sandi dengan bcrypt atau argon2.

**Kenapa aturan peran tidak di React saja?**
Klien tidak bisa dipercaya. Siapa pun bisa memanggil API dengan curl. Backend menghitung `tindakan` untuk UI dan tetap memeriksa ulang setiap aksi. Dengan begitu aturan hanya ditulis sekali.

**Bagaimana menghitung dampak?**
Jumlah pelanggan dan beban gardu yang dipadamkan dijumlahkan. Energi tak tersalur diestimasi beban × durasi, dan pelanggan × jam dipakai sebagai ukuran dampak. Ini estimasi perencanaan, bukan angka resmi, dan sengaja saya sebut demikian di dokumen.

**Kaitannya dengan UP2D?**
Proyek ini melengkapi Pantau Distribusi (pemantauan penyulang), Gerbang Telemetri (baca perangkat Modbus), dan Posko Gangguan (gangguan tak terencana). Izin Kerja menangani sisi pemadaman yang terencana. Integrasi berikutnya yang masuk akal adalah menandai penyulang di Pantau sebagai padam terencana saat izin berlangsung, agar tidak dianggap gangguan.

## 4. Sikap jujur

- Data dan nama fiktif. Tidak berafiliasi dengan PLN.
- Angka aturan (72 jam, 8 jam, 1000 pelanggan) dan butir checklist adalah asumsi demo, bukan SOP resmi.
- Belum ada manajemen pengguna sungguhan.
- Go dan React saya pelajari secara mendalam lewat proyek-proyek ini.
