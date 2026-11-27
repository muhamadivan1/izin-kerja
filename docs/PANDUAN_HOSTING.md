# Panduan Hosting: Render (backend) + GitHub Pages (frontend)

Sama seperti Pantau Distribusi: backend di Render, frontend di GitHub Pages.

## 1. Backend di Render

1. Pastikan repository `izin-kerja` sudah di-push (lihat [PANDUAN_GITHUB.md](PANDUAN_GITHUB.md)).
2. Render → **New +** → **Blueprint** → pilih `muhamadivan1/izin-kerja`.
3. Render membaca `render.yaml`: layanan `izin-kerja-api`, runtime Go, paket Free. `TOKEN_SECRET` dibuat acak otomatis, `CORS_ORIGIN` sudah `https://muhamadivan1.github.io`.
4. **Apply**. Setelah selesai, catat alamatnya, misalnya `https://izin-kerja-api-xxxx.onrender.com`.
5. Cek:

```bash
curl https://izin-kerja-api-xxxx.onrender.com/healthz
```

Bila memakai cara manual (bukan Blueprint): Language Go, Build `go build -o izin ./cmd/izin`, Start `./izin`, Health Check `/healthz`, lalu isi environment variable yang sama dengan `render.yaml`.

## 2. Frontend di GitHub Pages

1. Di GitHub, buka repository → **Settings** → **Pages** → Source: **GitHub Actions**.
2. **Settings** → **Secrets and variables** → **Actions** → tab **Variables** → **New repository variable**:
   - Name: `VITE_API_URL`
   - Value: alamat Render dari langkah 1 (tanpa `/` di akhir)
3. **Actions** → workflow **Deploy frontend ke GitHub Pages** → **Run workflow** (atau push perubahan di folder `frontend`).
4. Setelah hijau, buka `https://muhamadivan1.github.io/izin-kerja/`.

## 3. Hal yang perlu diketahui

- Layanan Render gratis tidur setelah sekitar 15 menit tanpa kunjungan. Kunjungan pertama bisa butuh waktu hingga sekitar satu menit. Halaman masuk akan menampilkan pesan "Server tidak terjangkau" bila server belum bangun. Klik **Coba lagi**.
- Disk Render gratis tidak permanen. Setelah tidur atau deploy ulang, data kembali ke data demo.
- Bila ganti domain frontend, perbarui `CORS_ORIGIN` di Render (boleh beberapa, pisahkan dengan koma).

**Sebelum wawancara:** buka `https://izin-kerja-api-xxxx.onrender.com/healthz` 2 sampai 3 menit sebelumnya, lalu klik **Muat ulang data demo** di dasbor agar izin 0003 dijadwalkan sebentar lagi (siap didemokan mulai pekerjaan).

## 4. Alternatif: satu layanan dengan Docker

`Dockerfile` membangun frontend dan backend sekaligus, lalu backend menyajikan frontend. **Belum di-build di lingkungan pengembangan**, uji dulu di komputer yang punya Docker:

```bash
docker build -t izin-kerja .
docker run --rm -p 8080:8080 -v izin-data:/data izin-kerja
```

Di Render pilih Language **Docker** untuk cara ini. `VITE_API_URL` tidak perlu diisi karena frontend dan backend satu alamat.

## 5. Di website portofolio

Tambahkan kartu proyek di `muhamadivan1.github.io`:

- Demo: `https://muhamadivan1.github.io/izin-kerja/`
- Kode: `https://github.com/muhamadivan1/izin-kerja`
- Catatan: "Data fiktif. Server gratis mungkin butuh beberapa detik untuk bangun. Pilih akun demo apa saja."
