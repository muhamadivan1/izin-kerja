# Rencana dan Hasil Uji

## 1. Strategi

| Tingkat | Alat | Fokus |
|---|---|---|
| Unit domain | Go `testing` | mesin status, jenjang, checklist, tumpang tindih, dampak, tindakan per peran |
| Unit auth | Go `testing` | token sah, dipalsukan, kedaluwarsa, rahasia berbeda |
| Integrasi service | store memori + jam palsu | bentrok, peringatan, cek ulang di jenjang terakhir, konkurensi, ringkasan, kalender |
| API | `httptest` | login, 401/403/404/409/422, detail bentrok, CORS, frontend statis |
| Data demo | Go `testing` | 10 izin demo sah pada 6 jam berbeda |
| Frontend | Vitest | konversi WIB, format angka, posisi kalender, penyusunan jalur |
| Manual | browser (Chrome headless) + curl | alur antar-peran |

Perintah:

```bash
go test -race -count=1 ./...
go test -cover ./internal/...
cd frontend && npm test
```

## 2. Hasil terakhir

- **Go:** 38 fungsi test (85 termasuk sub-test), semua lulus dengan `-race`.
- **Vitest:** 12 test di 2 berkas, semua lulus.

| Paket | Cakupan baris |
|---|---|
| auth | 90,6% |
| domain | 88,9% |
| service | 87,4% |
| httpapi | 83,4% |
| store | 70,1% |
| seed | 98,9% |

## 3. Kasus uji otomatis utama

### Domain (`internal/domain/domain_test.go`)

| ID | Test | Bukti |
|---|---|---|
| D1 | TestBertumpang | 7 posisi rentang, simetris, 08–10 dan 10–12 tidak bentrok |
| D2 | TestValidasiMasukan | 11 jenis masukan salah, gardu diurutkan |
| D3 | TestHitungDampakDanJenjang | 1100 pelanggan × 3 jam = 3300, manajer bila > 1000 atau > 4 jam |
| D4 | TestAlurPersetujuanBerjenjang | pemohon lain ditolak, K3 tidak bisa mendahului SPV |
| D5 | TestTolakLaluAjukanUlang | tolak wajib alasan, putaran naik, persetujuan lama tidak berlaku |
| D6 | TestPemohonTidakBolehMenyetujuiSendiri | 403 |
| D7 | TestPemberitahuanMinimum | ajukan < 72 jam ditolak |
| D8 | TestChecklistDanPelaksanaan | peran, tahap, kode, batas mulai awal, keterlambatan tercatat |
| D9 | TestBatalkan | SPV tidak boleh, alasan wajib, tidak bisa batal dua kali |
| D10 | TestTindakanTersedia | 7 kombinasi peran × status |
| D11 | TestGalatBentrokBisaDikenali | `errors.As` mengambil data dari custom error |

### Service (`internal/service/service_test.go`)

| ID | Test | Bukti |
|---|---|---|
| V1 | TestBuatIzinHanyaPemohon | SPV ditolak, ID berurutan per bulan |
| V2 | TestBentrokDenganIzinTerkunciDitolak | bentrok ditolak, bersambung boleh, penyulang lain boleh |
| V3 | TestBentrokSesamaDiajukanHanyaPeringatan | peringatan saja, lalu ditolak di jenjang terakhir setelah izin lain disetujui |
| V4 | **TestPersetujuanBersamaanTidakMeloloskanDuaIzinBentrok** | 20 percobaan, dua goroutine, tepat satu DISETUJUI |
| V5 | TestCekJadwal | bentrok dan peringatan dipisah, dampak 1222 pelanggan, kecuali_id |
| V6 | TestAlurPelaksanaanDanRingkasan | teks pemberitahuan, mulai, melewati jadwal, persen tepat waktu |
| V7 | TestDaftarPerluSaya | jumlah "menunggu tindakan" per akun demo |
| V8 | TestKalender | 8 izin dalam rentang, rentang > 62 hari ditolak |

### API (`internal/httpapi/server_test.go`)

| ID | Test | Bukti |
|---|---|---|
| H1 | TestAlurLengkapLewatHTTP | buat → ajukan → urutan persetujuan → checklist → tindakan pengawas |
| H2 | TestOtentikasi | 6 kasus 401, Basic auth ditolak, baca publik boleh |
| H3 | TestBentrokMengembalikanDetail | 409 dengan `detail` berisi izin 0004 |
| H4 | TestKodeGalatLain | 11 kasus 400/403/404/409/422 |
| H5 | TestCORSDanFrontend | preflight, origin asing ditolak, index.html disajikan |

### Frontend (`frontend/test/`)

| ID | Test | Bukti |
|---|---|---|
| F1 | format WIB | `09:00` input → `02:00Z`, bolak-balik konsisten, ganti hari pukul 17.00 UTC |
| F2 | angka | `1.234,6` |
| F3 | awalMinggu | Senin 00.00 WIB, termasuk Minggu malam |
| F4 | posisiBatang | persen, dipotong di batas, null di luar minggu |
| F5 | susunJalur | izin tumpang tindih beda jalur, bersambung satu jalur |

### Bukti test konkurensi bermakna

Dua baris `s.mu.Lock()` dan `defer s.mu.Unlock()` di `Service.ubahIzin` sempat dihapus sementara, lalu `go test -count=3 -run TestPersetujuanBersamaan` dijalankan. Hasilnya **gagal** ("2 izin bentrok disetujui, seharusnya 1"). Setelah baris dikembalikan, test lulus.

## 4. Uji manual

| ID | Langkah | Harapan | Hasil |
|---|---|---|---|
| M1 | Buka aplikasi, pilih Rina | dasbor tampil | Lulus |
| M2 | Izin baru di PYL-06 hari +6 pukul 09–12 | panel kanan: 497 pelanggan, jenjang SPV → K3, peringatan 2 izin tumpang tindih | Lulus |
| M3 | Simpan & ajukan | detail berstatus "Menunggu persetujuan" | Lulus |
| M4 | Ganti ke Dimas, buka izin, Setujui | stepper SPV hijau, K3 giliran | Lulus |
| M5 | Kalender, minggu depan | izin PYL-06 bertumpuk di jalur berbeda dengan garis putus-putus | Lulus |
| M6 | Ajukan izin di PYL-01 yang menabrak izin 0004 (curl) | 409 JADWAL_BENTROK + detail | Lulus |
| M7 | Agus: lengkapi checklist izin 0003, Mulai | status Berlangsung | Diuji otomatis (H1, D8), belum lewat UI |
| M8 | Muat ulang halaman setelah masuk | tetap masuk (localStorage) | Lulus |
| M9 | Konsol browser selama M1–M5 | tanpa error | Lulus |

## 5. Belum diuji

- Docker image belum di-build.
- Deploy Render dan GitHub Pages belum dicoba (dilakukan mengikuti PANDUAN_HOSTING).
- Tampilan di ponsel hanya mengandalkan CSS responsif, belum dicoba di perangkat asli.
- Uji beban belum dilakukan.
