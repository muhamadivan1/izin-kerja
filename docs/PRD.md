# PRD: Izin Kerja & Pemadaman Terencana

| | |
|---|---|
| Versi dokumen | 1.0 |
| Versi aplikasi | 1.0.0 |
| Tanggal | 26 November 2026 |
| Penyusun | Muhamad Ivan Fadilah |

> Semua data fiktif. Aturan dan ambang di dokumen ini adalah asumsi demo, bukan ketentuan resmi PLN.

## 1. Latar belakang

Pekerjaan pada jaringan distribusi seperti penggantian trafo, penggantian tiang, perbaikan sambungan, atau perabasan pohon sering membutuhkan pemadaman. Sebelum pekerjaan dimulai, rencananya perlu disusun, diperiksa dampaknya, disetujui pihak berwenang, dan dipastikan aman secara K3.

Masalah yang sering muncul bila prosesnya masih memakai formulir kertas atau pesan berantai:

1. **Jadwal bentrok.** Dua tim merencanakan pekerjaan di penyulang yang sama pada jam yang bertumpuk.
2. **Persetujuan tidak tertib.** Urutan penyetuju tidak jelas, atau persetujuan diberikan orang yang tidak berwenang.
3. **Dampak tidak terukur.** Jumlah pelanggan padam baru dihitung belakangan.
4. **K3 terlewat.** Pekerjaan dimulai sebelum semua pengamanan diperiksa.
5. **Jejak tidak lengkap.** Sulit menelusuri siapa menyetujui apa dan kapan.

## 2. Tujuan

| Kode | Tujuan | Ukuran (demo) |
|---|---|---|
| T1 | Tidak ada dua izin terkunci yang bentrok di penyulang yang sama | 0 izin bentrok DISETUJUI, termasuk pada uji persetujuan bersamaan |
| T2 | Persetujuan selalu mengikuti urutan dan peran | semua langkah di luar giliran ditolak 403 |
| T3 | Dampak terlihat sebelum diajukan | pemeriksaan langsung di form ≤ 1 detik setelah input berhenti |
| T4 | Pekerjaan tidak bisa dimulai tanpa checklist PRA lengkap | 409 CHECKLIST_BELUM_LENGKAP |
| T5 | Setiap perubahan tercatat | riwayat berisi waktu, pelaku, status asal dan tujuan |

## 3. Di luar cakupan v1

- Integrasi dengan sistem aset, SCADA, atau sistem pelanggan resmi.
- Analisis topologi dan manuver beban.
- Notifikasi email/WhatsApp/SMS.
- Tanda tangan elektronik tersertifikasi.
- Manajemen pengguna (tambah/hapus akun, ganti sandi).

## 4. Pengguna dan peran

| Peran | Tanggung jawab di aplikasi |
|---|---|
| PEMOHON (perencana) | membuat, mengubah, mengajukan, membatalkan izin miliknya |
| SPV (supervisor teknik) | persetujuan jenjang 1: kelayakan teknis dan jadwal |
| K3 (petugas K3) | persetujuan jenjang 2, mengisi checklist |
| MANAJER | persetujuan jenjang 3 untuk dampak besar, boleh membatalkan izin siapa pun |
| PENGAWAS (lapangan) | mengisi checklist, memulai dan menyelesaikan pekerjaan |

## 5. Kebutuhan fungsional

| Kode | Kebutuhan |
|---|---|
| F1 | Masuk dengan akun dan menerima token yang berlaku 12 jam |
| F2 | Membuat izin DRAF: judul, jenis, uraian, pelaksana, penyulang, gardu, jadwal |
| F3 | Validasi: gardu milik penyulang terpilih, tidak dobel, durasi 30 menit sampai 8 jam |
| F4 | Hitung dampak: pelanggan, beban kW, pelanggan × jam, estimasi kWh tak tersalur |
| F5 | Tentukan jenjang persetujuan otomatis dari dampak dan durasi |
| F6 | Pemeriksaan jadwal langsung di form (tanpa menyimpan): bentrok, peringatan, dampak, jenjang, kecukupan jeda pemberitahuan |
| F7 | Mengajukan izin: minimal 72 jam sebelum mulai, ditolak bila bentrok dengan izin DISETUJUI/BERLANGSUNG |
| F8 | Persetujuan berurutan. Hanya peran yang sedang mendapat giliran yang bisa memutuskan |
| F9 | Penolakan wajib beralasan, status menjadi REVISI. Pengajuan ulang memulai putaran baru |
| F10 | Cek bentrok ulang saat jenjang terakhir menyetujui |
| F11 | Checklist K3 PRA (6 butir) dan PASCA (4 butir), diisi K3 atau pengawas pada status yang tepat |
| F12 | Mulai pekerjaan: oleh pengawas, PRA lengkap, paling cepat 60 menit sebelum jadwal |
| F13 | Selesaikan pekerjaan: oleh pengawas, PASCA lengkap, keterlambatan dicatat |
| F14 | Batalkan: oleh pemohon pemilik atau manajer, dengan alasan |
| F15 | Daftar izin dengan saringan status, penyulang, dan "menunggu tindakan saya" |
| F16 | Kalender mingguan per penyulang |
| F17 | Dasbor ringkasan |
| F18 | Teks pemberitahuan pelanggan untuk izin DISETUJUI/BERLANGSUNG |
| F19 | API mengembalikan daftar tindakan yang boleh dilakukan pengguna, UI hanya menampilkan tombol itu |

## 6. Aturan bisnis (asumsi demo)

| Aturan | Nilai |
|---|---|
| Durasi pemadaman | 30 menit sampai 8 jam |
| Jeda pengajuan ke mulai | minimal 72 jam |
| Mulai lebih awal | maksimal 60 menit sebelum jadwal |
| Jenjang | SPV → K3, ditambah MANAJER bila pelanggan > 1000 atau durasi > 4 jam |
| Bentrok | penyulang sama dan rentang waktu bertumpang (rentang setengah terbuka) |
| Bentrok keras | dengan izin DISETUJUI atau BERLANGSUNG |
| Peringatan | dengan izin DIAJUKAN |

## 7. Kebutuhan non-fungsional

| Kode | Kebutuhan |
|---|---|
| NF1 | Backend hanya pustaka standar Go, frontend tanpa pustaka UI |
| NF2 | Lolos `go test -race` |
| NF3 | Penulisan data atomik dengan rollback |
| NF4 | Token tidak bisa dipalsukan (HMAC-SHA256, perbandingan waktu konstan) |
| NF5 | Otorisasi selalu di backend, UI hanya menyembunyikan tombol |
| NF6 | Galat API seragam, bentrok menyertakan daftar izin terkait |
| NF7 | Semua waktu disimpan UTC, ditampilkan WIB |
| NF8 | Kode berkomentar bahasa Indonesia untuk belajar |

## 8. Pengembangan berikutnya

1. PostgreSQL dengan constraint eksklusi rentang waktu (`EXCLUDE USING gist`) sebagai lapis pengaman bentrok di database.
2. Integrasi Pantau Distribusi: status penyulang otomatis padam saat izin BERLANGSUNG.
3. Notifikasi ke penyetuju berikutnya.
4. Unggah lampiran (JSA, foto lapangan).
5. Analisis manuver beban agar jumlah pelanggan padam bisa ditekan.
