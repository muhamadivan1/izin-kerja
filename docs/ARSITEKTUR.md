# Arsitektur

## 1. Gambaran besar

```mermaid
flowchart LR
    subgraph Browser
        R[React 19 + React Router<br/>HashRouter]
    end
    subgraph GH[GitHub Pages]
        D[frontend/dist]
    end
    subgraph Go[Binary Go]
        MW[Middleware<br/>recover · log · CORS · kenali token]
        H[httpapi]
        S[service<br/>mutex tulis]
        DM[domain<br/>aturan murni]
        A[auth<br/>HMAC-SHA256]
        ST[store<br/>interface Penyimpanan]
        SD[seed<br/>master + demo]
    end
    F[(data/izin.json)]

    D -. memuat .-> R
    R -- "fetch + Bearer token" --> MW --> H
    MW --> A
    H --> S --> DM
    S --> ST --> F
    S --> SD
```

Dua cara deploy:

| Mode | Frontend | Backend |
|---|---|---|
| Satu proses | disajikan Go dari `frontend/dist` (`FRONTEND_DIR`) | sama |
| Terpisah | GitHub Pages | Render, dengan `CORS_ORIGIN` |

## 2. Lapisan

```
cmd/izin ──> httpapi ──> service ──> domain
               │           ├──> store ──> domain
               │           └──> seed  ──> domain
               └──> auth
```

- **domain** tidak mengimpor paket proyek lain. Semua aturan satu izin ada di sini, termasuk `TindakanTersedia` yang menjadi sumber tombol UI.
- **service** menambahkan aturan lintas izin (bentrok), ID, dan tampilan. Pola `ubahIzin(u, id, func(...))` menyatukan alur kunci → ambil → ubah → simpan.
- **httpapi** hanya menerjemahkan HTTP. Otorisasi peran tetap di domain, httpapi hanya memastikan pengguna sudah masuk.
- **frontend** tidak menyimpan aturan bisnis. Angka aturan diambil dari `GET /info`, tombol dari field `tindakan`.

## 3. Autentikasi dan otorisasi

```
POST /masuk  →  token = base64url("U-SARI|1764219600") + "." + base64url(HMAC-SHA256(rahasia, isi))
```

| Langkah | Tempat |
|---|---|
| Sandi dibandingkan waktu konstan, pesan gagal sama untuk ID salah dan sandi salah | `httpapi.masuk` |
| Token diperiksa, pengguna dititipkan ke `context` | middleware `kenali` |
| Pengguna wajib ada untuk perubahan data | `wajibMasuk` |
| Peran, kepemilikan, giliran jenjang | method di `domain.Izin` |

Pengunjung tanpa token tetap bisa membaca (daftar, detail, kalender) agar portofolio mudah dilihat, tetapi tidak bisa mengubah apa pun.

## 4. Konkurensi

Masalah klasik: dua izin A dan B bentrok, keduanya DIAJUKAN. Dua petugas K3 menekan Setuju bersamaan. Masing-masing melihat "belum ada izin terkunci", lalu keduanya menjadi DISETUJUI.

Solusi:

1. `Service.mu` (sync.Mutex) menyerialkan semua operasi tulis, sehingga pemeriksaan bentrok dan penyimpanan tidak bisa disela.
2. Pemeriksaan bentrok diulang di jenjang **terakhir**, bukan hanya saat pengajuan.
3. Diuji oleh `TestPersetujuanBersamaanTidakMeloloskanDuaIzinBentrok` (20 percobaan, dua goroutine dilepas bersamaan). Tanpa mutex, test ini gagal.

`store.Memori` memakai `sync.RWMutex` dan selalu mengembalikan deep copy.

Untuk banyak instance, mutex dalam proses tidak cukup. Penggantinya transaksi PostgreSQL dengan constraint eksklusi rentang waktu per penyulang.

## 5. Waktu

- Backend menyimpan UTC. ID dan teks pemberitahuan memakai WIB (`time.FixedZone`, tidak butuh database zona waktu).
- Frontend menganggap input `datetime-local` selalu WIB dan menampilkan dengan `Intl.DateTimeFormat` zona `Asia/Jakarta`, jadi hasilnya sama di laptop berzona apa pun.
- Service menerima sumber waktu (`Opsi.Jam`) agar test deterministik.

## 6. Keamanan lain

| Ancaman | Penanganan |
|---|---|
| Body besar | `MaxBytesReader` 64 KB |
| Field salah ketik / injeksi field | `DisallowUnknownFields`, struct masukan terpisah dari entitas |
| Slowloris | batas waktu server |
| CORS terbuka | hanya origin di `CORS_ORIGIN` |
| Panic | middleware `pulihkan` |
| XSS | React meng-escape teks secara bawaan, tidak ada `dangerouslySetInnerHTML` |

## 7. Keputusan desain

| Keputusan | Alternatif | Alasan |
|---|---|---|
| Token HMAC manual | pustaka JWT | memperlihatkan cara kerja tanda tangan, nol dependensi. Produksi sebaiknya memakai pustaka teruji |
| Tindakan dihitung backend | aturan peran diduplikasi di React | satu sumber kebenaran, UI tidak bisa berbeda dari server |
| Cek jadwal tanpa menyimpan (`POST /izin/cek`) | validasi hanya saat simpan | umpan balik langsung saat mengisi form |
| HashRouter | BrowserRouter | GitHub Pages tidak punya rewrite ke index.html |
| Persetujuan, checklist, riwayat menempel di izin | tabel terpisah | sederhana untuk penyimpanan dokumen. ERD di MODEL_DATA sudah siap untuk SQL |

## 8. Konfigurasi

| Variabel | Bawaan | Fungsi |
|---|---|---|
| `PORT` | 8080 | port HTTP |
| `DATA_FILE` | `data/izin.json` | berkas data, `memori` = tanpa disk |
| `DEMO_MODE` | true | pengguna demo dan reset data |
| `DEMO_PASSWORD` | `demo` | sandi semua akun demo |
| `TOKEN_SECRET` | acak | rahasia HMAC. Isi agar token tetap berlaku setelah restart |
| `CORS_ORIGIN` | kosong | origin frontend, boleh beberapa dipisah koma |
| `FRONTEND_DIR` | `frontend/dist` | folder hasil build React (bila ada, disajikan di `/`) |
| `LOG_FORMAT` | teks | `json` untuk log JSON |
| `VITE_API_URL` (frontend) | kosong | alamat backend saat build untuk GitHub Pages |
