# Belajar Go dan React Lewat Proyek Ini

Proyek ini melanjutkan Posko Gangguan. Konsep dasar Go (struct, method, interface, mutex, goroutine, test) sudah dijelaskan di `docs/BELAJAR_GO.md` proyek Posko Gangguan, jadi dokumen ini fokus ke **konsep baru**.

## 1. Urutan membaca backend

| No | Berkas | Konsep baru |
|---|---|---|
| 1 | `internal/domain/errors.go` | **custom error type** `GalatBentrok` yang membawa data, `errors.As` |
| 2 | `internal/domain/master.go` | membangun indeks map sekali, pola `(nilai, bool)` |
| 3 | `internal/domain/jadwal.go` | rentang setengah terbuka, rumus tumpang tindih, `math.Pow` |
| 4 | `internal/domain/izin.go` | paket `slices` (Contains, IndexFunc, Clone, Sort), fungsi variadic `pastikan(...any)`, pointer ke elemen slice `&i.Checklist[idx]`, map literal sebagai ekspresi |
| 5 | `internal/domain/domain_test.go` | test helper `t.Helper()`, tabel test map[string]func |
| 6 | `internal/auth/token.go` | **HMAC-SHA256**, `crypto/rand`, base64 URL, `strings.Cut`, `hmac.Equal` |
| 7 | `internal/store/store.go` | generics `salinPtr[T any]`, deep copy slice berisi pointer |
| 8 | `internal/seed/seed.go` | closure yang mengubah variabel di luarnya, `rune`, `panic` untuk kesalahan programmer |
| 9 | `internal/service/service.go` | **fungsi sebagai parameter** (`ubahIzin(..., ubah func(...) error)`) untuk menghindari kode berulang |
| 10 | `internal/service/laporan.go` | `strings.Builder`, `fmt.Fprintf` ke builder, array `[...]string` |
| 11 | `internal/service/service_test.go` | test konkurensi dengan gerbang `close(mulai)`, jam palsu |
| 12 | `internal/httpapi/middleware.go` | **context value** dengan kunci bertipe khusus, `strings.CutPrefix`, type assertion aman |
| 13 | `internal/httpapi/handlers.go` | struct anonim dengan embedding, fungsi yang mengembalikan fungsi (`balas`), multi-nilai langsung sebagai argumen |
| 14 | `internal/httpapi/server_test.go` | login lalu memakai token di test |
| 15 | `cmd/izin/main.go` | `os.DirFS` untuk menyajikan folder hasil build |

## 2. Urutan membaca frontend

| No | Berkas | Konsep React |
|---|---|---|
| 1 | `frontend/src/main.jsx` | titik masuk, `StrictMode`, `HashRouter` |
| 2 | `frontend/src/api.js` | `fetch`, kelas `Error` turunan, `import.meta.env` |
| 3 | `frontend/src/auth.jsx` | **Context**, `useState(fungsi)`, `useCallback`, `useMemo`, `useEffect` |
| 4 | `frontend/src/hooks.js` | **custom hook** `useData`, cleanup efek, flag `batal` |
| 5 | `frontend/src/App.jsx` | `Routes`, `Route`, `NavLink`, rute terlindungi dengan `Navigate` |
| 6 | `frontend/src/pages/Masuk.jsx` | `useNavigate`, async handler |
| 7 | `frontend/src/pages/DaftarIzin.jsx` | **`useSearchParams`**: filter disimpan di URL |
| 8 | `frontend/src/pages/FormIzin.jsx` | **form terkendali**, debounce dengan `setTimeout` + cleanup, computed property `[kunci]` |
| 9 | `frontend/src/pages/DetailIzin.jsx` | render bersyarat dari `tindakan`, satu fungsi `jalankan` untuk semua aksi |
| 10 | `frontend/src/kalender.js` + `pages/Kalender.jsx` | logika murni dipisah dari komponen agar bisa diuji, posisi absolut dalam persen |
| 11 | `frontend/test/*.test.js` | Vitest `describe/it/expect` |

## 3. Konsep penting

### 3.1 Sentinel error vs custom error

```go
// Sentinel: hanya "jenis" kesalahan
if errors.Is(err, domain.ErrTidakBerwenang) { ... }

// Custom type: membawa data
var gb *domain.GalatBentrok
if errors.As(err, &gb) { kirim(gb.Bentrok) }
```

### 3.2 Menghindari kode berulang dengan fungsi sebagai parameter

Tanpa pola ini, enam method (Ajukan, Putuskan, Centang, Mulai, Selesaikan, Batalkan) masing-masing menulis ulang: kunci, ambil, ubah, simpan, log, tampilkan. Dengan `ubahIzin`, tiap method cukup satu baris inti:

```go
func (s *Service) Mulai(u domain.Pengguna, id string) (Tampil, error) {
    return s.ubahIzin(u, id, func(i *domain.Izin, _ []domain.Izin, now time.Time) error {
        return i.Mulai(u, now)
    })
}
```

### 3.3 Kenapa otorisasi tetap di backend walau tombol disembunyikan

UI hanya menampilkan tombol dari field `tindakan`. Tetapi siapa pun bisa memanggil API dengan curl. Karena itu setiap method domain memeriksa ulang peran dan status. Coba sendiri:

```bash
# masuk sebagai Sari (K3), lalu coba memulai pekerjaan (hanya PENGAWAS yang boleh)
curl -X POST localhost:8080/api/v1/izin/IZN-202611-0003/mulai -H "Authorization: Bearer <token-sari>"
# → 403 TIDAK_BERWENANG
```

### 3.4 Token HMAC

Buka `internal/auth/token_test.go`, test `TestTokenDiubahDitolak`. Penyerang mengganti isi token menjadi `U-MANAJER` tetapi tidak punya rahasia, sehingga tanda tangannya tidak cocok dan token ditolak.

### 3.5 Debounce di React

```js
useEffect(() => {
  const t = setTimeout(() => cekKeServer(), 400);
  return () => clearTimeout(t); // dijalankan sebelum efek berikutnya
}, [isiForm]);
```

Setiap ketikan membatalkan timer sebelumnya, jadi server hanya dipanggil setelah pengguna berhenti mengetik 400 ms.

## 4. Latihan

| No | Latihan | Petunjuk |
|---|---|---|
| 1 | Tambah butir checklist PRA "Komunikasi dengan dispatcher sudah terhubung" | `ChecklistBaku()`. Perbarui angka di test |
| 2 | Ambang manajer menjadi 800 pelanggan lewat env | ubah konstanta menjadi field konfigurasi, oper dari main |
| 3 | Endpoint `GET /api/v1/izin/{id}/riwayat` | contoh: `pemberitahuan` |
| 4 | Saringan `?dari=&sampai=` di daftar izin | `service.Filter` |
| 5 | Halaman "Profil saya" di React yang memanggil `/saya` | buat `pages/Profil.jsx`, tambah `Route` |
| 6 | Tampilkan sisa waktu sebelum jadwal mulai di detail | hitung di `format.js`, tulis test Vitest |
| 7 | Simpan data ke PostgreSQL | buat `store/postgres.go` yang memenuhi `Penyimpanan` |
| 8 | Saat izin BERLANGSUNG, kirim status padam ke Pantau Distribusi | panggil API Pantau dari `Service.Mulai` |

## 5. Sumber belajar

- Go: https://go.dev/tour, https://gobyexample.com, https://pkg.go.dev/slices
- Error di Go: https://go.dev/blog/go1.13-errors
- React: https://react.dev/learn (bagian "Managing State" dan "Escape Hatches")
- React Router: https://reactrouter.com
- Vitest: https://vitest.dev/guide/
