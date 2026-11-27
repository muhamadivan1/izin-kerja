# Izin Kerja & Pemadaman Terencana

Aplikasi **Go + React** untuk mengelola izin kerja pada jaringan distribusi 20 kV: menyusun rencana pemadaman, menghitung dampak ke pelanggan, mencegah jadwal bentrok di penyulang yang sama, persetujuan berjenjang sesuai peran, checklist K3 sebelum dan sesudah pekerjaan, sampai teks pemberitahuan pelanggan.

> **Disclaimer.** Proyek portofolio pribadi. Semua data (gardu induk, penyulang, gardu, pelanggan, nama orang) **fiktif**. Aturan durasi, jeda pemberitahuan, ambang persetujuan, dan butir checklist adalah **asumsi demo**, bukan ketentuan resmi. Proyek ini **tidak berafiliasi** dengan PT PLN (Persero) maupun anak perusahaannya.

![Proses bisnis](docs/bpmn/izin-kerja.png)

## Masalah yang dijawab

Pemadaman terencana melibatkan banyak pihak: perencana, supervisor, petugas K3, manajer, dan pengawas lapangan. Tanpa sistem, ada beberapa risiko:

1. Dua pekerjaan dijadwalkan di penyulang yang sama pada jam yang bertumpuk.
2. Izin disetujui tanpa urutan yang jelas, atau oleh orang yang tidak berwenang.
3. Dampak ke pelanggan baru diketahui setelah pemadaman berjalan.
4. Pekerjaan dimulai sebelum pengamanan K3 benar-benar lengkap.

## Fitur

| Area | Fitur |
|---|---|
| Perencanaan | pilih penyulang dan gardu, jadwal WIB, hitung otomatis pelanggan padam, beban, pelanggan × jam, estimasi kWh tak tersalur |
| Jadwal | deteksi tumpang tindih per penyulang. Bentrok dengan izin yang sudah disetujui **ditolak** (409 + daftar izin bentrok), dengan izin yang baru diajukan hanya **peringatan** |
| Persetujuan | berjenjang **SPV → K3 → Manajer**. Manajer hanya bila pelanggan > 1000 atau durasi > 4 jam. Penolakan wajib beralasan dan mengembalikan izin ke REVISI. Pengajuan ulang menaikkan putaran |
| Keamanan alur | peran diperiksa di backend, pemohon tidak bisa menyetujui izinnya sendiri, cek bentrok diulang di jenjang terakhir, mutex mencegah dua izin bentrok lolos bersamaan |
| K3 | 6 butir checklist PRA wajib sebelum mulai, 4 butir PASCA wajib sebelum penormalan, tercatat siapa dan kapan |
| Pelaksanaan | mulai paling cepat 60 menit sebelum jadwal, deteksi "melewati jadwal", catatan keterlambatan |
| Komunikasi | teks pemberitahuan pelanggan otomatis (tanggal bahasa Indonesia, WIB) |
| Pemantauan | dasbor: menunggu tindakan saya, berlangsung, rencana 7 hari, rata-rata lama persetujuan, persen selesai tepat waktu |
| Kalender | tampilan mingguan per penyulang, izin tumpang tindih dipisah ke jalur berbeda |
| Akun | login dengan token HMAC-SHA256 (ditulis manual untuk belajar), 6 akun demo |

## Teknologi

| Bagian | Pilihan |
|---|---|
| Backend | Go 1.24, **hanya pustaka standar**: `net/http` (ServeMux Go 1.22+), `log/slog`, `crypto/hmac`, `slices` |
| Frontend | React 19, React Router 7 (HashRouter), Vite 8, tanpa pustaka UI |
| Penyimpanan | memori + berkas JSON atomik di balik interface `store.Penyimpanan` |
| Uji | Go `testing` + `httptest` + race detector, Vitest |
| CI/CD | GitHub Actions (backend dan frontend), GitHub Pages (frontend), Render (backend), Dockerfile |

## Menjalankan cepat

```bash
# terminal 1: backend
go run ./cmd/izin

# terminal 2: frontend
cd frontend
npm install
npm run dev
# buka http://localhost:5173, pilih akun demo (sandi: demo)
```

Atau satu proses saja: `cd frontend && npm run build`, lalu `go run ./cmd/izin` dan buka `http://localhost:8080`.

Test:

```bash
go test -race ./...
cd frontend && npm test
```

Panduan lengkap untuk Windows ada di [docs/PANDUAN_MENJALANKAN.md](docs/PANDUAN_MENJALANKAN.md).

## Akun demo

| Akun | Peran | Coba |
|---|---|---|
| Rina, Bayu | Pemohon | buat izin, lihat cek bentrok langsung, ajukan. Bayu punya izin REVISI |
| Dimas | Supervisor Teknik | 2 izin menunggu, salah satunya tumpang tindih |
| Sari | Petugas K3 | 1 izin menunggu, checklist izin yang disetujui |
| Hendra | Manajer | batalkan izin. Ikut menyetujui izin berdampak besar (coba buat izin dengan 4 gardu PYL-01) |
| Agus | Pengawas Lapangan | lengkapi 2 butir checklist izin 0003 lalu mulai, selesaikan izin 0002 |

## Struktur

```
cmd/izin/            titik masuk backend
internal/domain/     aturan bisnis murni: izin, status, jenjang, checklist, jadwal, dampak
internal/auth/       token HMAC-SHA256
internal/store/      interface penyimpanan + berkas JSON atomik
internal/service/    use case: bentrok jadwal, ID, ringkasan, kalender, pemberitahuan
internal/httpapi/    REST API, middleware (auth, CORS, log, recover)
internal/seed/       data master dan 10 izin demo fiktif
frontend/            React + Vite (halaman masuk, dasbor, daftar, form, detail, kalender)
docs/                PRD, arsitektur, UML, BPMN, API, model data, rencana uji, panduan
scripts/             pembuat BPMN dan skrip demo curl
```

## Dokumentasi

| Dokumen | Isi |
|---|---|
| [PRD](docs/PRD.md) | masalah, pengguna, kebutuhan, aturan bisnis |
| [Arsitektur](docs/ARSITEKTUR.md) | lapisan, alur request, keamanan, konkurensi, keputusan desain |
| [UML](docs/UML.md) | use case, kelas, state, sequence, activity (+ PNG di `docs/uml/`) |
| [BPMN](docs/bpmn/) | `.bpmn` dan `.png` |
| [API](docs/API.md) | semua endpoint dan kode galat |
| [Model data](docs/MODEL_DATA.md) | ERD, field, enum, rumus |
| [Rencana uji](docs/RENCANA_UJI.md) | uji otomatis dan manual beserta hasilnya |
| [Belajar Go & React](docs/BELAJAR.md) | urutan membaca kode, konsep baru, latihan |
| [Panduan menjalankan](docs/PANDUAN_MENJALANKAN.md) | instalasi dan perintah |
| [Panduan GitHub](docs/PANDUAN_GITHUB.md) | urutan commit sampai push |
| [Panduan hosting](docs/PANDUAN_HOSTING.md) | Render + GitHub Pages |
| [Catatan wawancara](docs/CATATAN_WAWANCARA.md) | alur demo dan pertanyaan yang mungkin muncul |
| [CHANGELOG](CHANGELOG.md) | riwayat versi |

## Batasan

- Login demo memakai satu sandi bersama. Belum ada manajemen pengguna, pencabutan token, atau audit login.
- Penyimpanan berkas JSON untuk satu instance. Untuk produksi perlu PostgreSQL dan transaksi.
- Dampak dihitung per gardu utuh. Belum memodelkan topologi jaringan atau manuver beban ke penyulang lain.
- Belum ada notifikasi otomatis (email/WhatsApp) ke penyetuju atau pelanggan.

## Lisensi

MIT
