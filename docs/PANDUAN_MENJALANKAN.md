# Panduan Menjalankan (Windows + Git Bash)

## 1. Prasyarat

| Alat | Versi | Cek |
|---|---|---|
| Go | 1.24 atau lebih baru (https://go.dev/dl/) | `go version` |
| Node.js | 22 LTS atau lebih baru (https://nodejs.org) | `node -v` dan `npm -v` |
| Git | apa saja | `git --version` |

Setelah memasang, tutup lalu buka lagi Git Bash.

## 2. Ekstrak proyek

```bash
cd ~/Documents
unzip ~/Downloads/izin-kerja.zip
cd izin-kerja
```

## 3. Cara A: pengembangan (dua terminal)

Terminal 1, backend:

```bash
go test ./...
go run ./cmd/izin
```

Terminal 2, frontend:

```bash
cd frontend
npm install
npm test
npm run dev
```

Buka **http://localhost:5173**. Vite meneruskan `/api` ke backend di port 8080, jadi tidak perlu mengatur CORS. Perubahan kode React langsung terlihat tanpa muat ulang manual.

## 4. Cara B: satu proses (seperti produksi)

```bash
cd frontend && npm install && npm run build && cd ..
go run ./cmd/izin
```

Buka **http://localhost:8080**. Backend menyajikan isi `frontend/dist`.

## 5. Masuk

Pilih salah satu akun di halaman masuk. Sandi semua akun demo adalah `demo` (sudah otomatis di UI).

Saran urutan mencoba:

1. **Rina:** Izin baru → pilih PYL-06, gardu 06B, tanggal 6 hari lagi pukul 09.00–12.00. Lihat panel kanan menampilkan peringatan tumpang tindih. Simpan & ajukan.
2. **Dimas:** buka izin tadi → Setujui.
3. **Sari:** Setujui (jenjang K3).
4. **Agus:** buka izin `…-0003` (dijadwalkan sebentar lagi) → centang 2 butir PRA yang belum → Mulai.
5. **Kalender:** lihat minggu depan, izin di PYL-06 bertumpuk.
6. **Rina:** coba buat izin di PYL-01 pada jam yang sama dengan izin `…-0004`. Tombol ajukan nonaktif karena bentrok.

## 6. Environment variable

```bash
PORT=9000 go run ./cmd/izin
DATA_FILE=memori go run ./cmd/izin          # tidak menyimpan ke disk
TOKEN_SECRET=rahasia-panjang go run ./cmd/izin
DEMO_PASSWORD=sandi-lain go run ./cmd/izin
```

Daftar lengkap: [ARSITEKTUR.md bagian 8](ARSITEKTUR.md#8-konfigurasi).

Data tersimpan di `data/izin.json`. Hapus folder `data` atau klik **Muat ulang data demo** di dasbor untuk mulai dari awal.

## 7. Mencoba API dengan curl

```bash
bash scripts/demo.sh
```

Skrip ini masuk sebagai beberapa akun, membuat izin, mencoba ajukan yang bentrok, lalu menjalankan alur persetujuan.

## 8. Masalah umum

| Gejala | Solusi |
|---|---|
| `bind: Only one usage of each socket address` | port 8080 dipakai aplikasi lain (Posko Gangguan?). `PORT=8081 go run ./cmd/izin`, lalu ubah `proxy` di `frontend/vite.config.js` |
| Halaman masuk menampilkan "Server tidak terjangkau" | backend belum jalan |
| Setelah restart backend semua akun keluar | wajar bila `TOKEN_SECRET` kosong (rahasia acak baru). Masuk lagi |
| `go test -race` gagal soal cgo/gcc di Windows | jalankan `go test ./...` tanpa `-race`. CI di GitHub tetap memakai `-race` |
| `npm install` lambat | normal pertama kali. Berikutnya pakai `npm ci` |
