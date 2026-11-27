# Dokumentasi API

Basis: `http://localhost:8080/api/v1`. JSON UTF-8. Waktu dalam RFC 3339 UTC.

## Autentikasi

1. `POST /masuk` untuk mendapatkan token.
2. Kirim token di setiap request: `Authorization: Bearer <token>`.

Tanpa token, endpoint baca (GET) tetap bisa dipakai. Semua perubahan data wajib token. Token berlaku 12 jam.

## Format galat

```json
{ "error": { "kode": "JADWAL_BENTROK", "pesan": "...", "detail": [ ... ] } }
```

| HTTP | kode | Penyebab |
|---|---|---|
| 400 | `JSON_TIDAK_VALID` | body kosong, rusak, field asing, lebih dari satu objek |
| 400 | `QUERY_TIDAK_VALID` | parameter query salah |
| 401 | `BELUM_MASUK` | perubahan data tanpa token |
| 401 | `TOKEN_TIDAK_VALID` | token rusak, dipalsukan, atau kedaluwarsa |
| 401 | `GAGAL_MASUK` | ID atau sandi salah |
| 403 | `TIDAK_BERWENANG` | peran salah, bukan pemilik, bukan giliran, menyetujui izin sendiri |
| 403 | `DEMO_NONAKTIF` | reset saat `DEMO_MODE=false` |
| 404 | `TIDAK_DITEMUKAN` / `RUTE_TIDAK_ADA` | data atau rute tidak ada |
| 409 | `JADWAL_BENTROK` | bentrok dengan izin DISETUJUI/BERLANGSUNG. `detail` berisi izin terkait |
| 409 | `TRANSISI_TIDAK_VALID` | tindakan tidak sesuai status |
| 409 | `CHECKLIST_BELUM_LENGKAP` | mulai/selesai sebelum checklist lengkap |
| 413 | `BODY_TERLALU_BESAR` | body > 64 KB |
| 422 | `VALIDASI` | isi tidak memenuhi aturan |
| 500 | `INTERNAL` | galat server |

## Ringkasan endpoint

| Metode | Path | Token | Fungsi |
|---|---|---|---|
| GET | `/healthz` (tanpa `/api/v1`) | - | cek hidup |
| GET | `/info` | - | jenis pekerjaan dan angka aturan |
| GET | `/master` | - | penyulang dan gardu |
| GET | `/pengguna-demo` | - | akun demo (hanya mode demo) |
| POST | `/masuk` | - | login |
| GET | `/saya` | wajib | pengguna saat ini |
| GET | `/ringkasan` | opsional | angka dasbor (`perlu_saya` butuh token) |
| GET | `/kalender?dari=&sampai=` | opsional | izin dalam rentang tanggal WIB |
| GET | `/izin?status=&penyulang=&perlu_saya=` | opsional | daftar izin |
| POST | `/izin` | wajib (PEMOHON) | buat DRAF |
| POST | `/izin/cek` | - | pemeriksaan form tanpa menyimpan |
| GET | `/izin/{id}` | opsional | detail + `tindakan` untuk pengguna |
| PUT | `/izin/{id}` | wajib (pemilik) | ubah DRAF/REVISI |
| POST | `/izin/{id}/ajukan` | wajib (pemilik) | ajukan |
| POST | `/izin/{id}/putuskan` | wajib (giliran) | setuju/tolak |
| POST | `/izin/{id}/checklist` | wajib (K3/PENGAWAS) | centang butir |
| POST | `/izin/{id}/mulai` | wajib (PENGAWAS) | mulai pekerjaan |
| POST | `/izin/{id}/selesaikan` | wajib (PENGAWAS) | normalkan jaringan |
| POST | `/izin/{id}/batalkan` | wajib (pemilik/MANAJER) | batalkan |
| GET | `/izin/{id}/pemberitahuan` | - | teks untuk pelanggan |
| POST | `/demo/reset` | - | muat ulang data demo |

---

## POST /masuk

```json
{ "pengguna_id": "U-RINA", "sandi": "demo" }
```

```json
{
  "token": "VS1SSU5BfDE3OTU3MDkzNTQ.cCUvPKhOte9OMJRHPs4ZUYRXf11D-RORstIXTnlz6-4",
  "kedaluwarsa": "2026-11-26T16:09:14Z",
  "pengguna": { "id": "U-RINA", "nama": "Rina (Perencana)", "peran": "PEMOHON" }
}
```

Bagian pertama token adalah base64 dari `U-RINA|1795709354` (ID dan waktu kedaluwarsa). Siapa pun bisa membacanya, tetapi tidak bisa mengubahnya tanpa rahasia server.

## POST /izin

```json
{
  "judul": "Penggantian trafo GD-03C",
  "jenis": "PENGGANTIAN_TRAFO",
  "uraian": "Trafo lama diganti unit baru",
  "pelaksana": "Vendor Demo Trafo",
  "penyulang_id": "PYL-03",
  "gardu_id": ["GD-03C"],
  "mulai": "2026-12-02T02:00:00Z",
  "selesai": "2026-12-02T04:00:00Z"
}
```

Respons `201` berisi izin lengkap (lihat bentuk di bawah) dengan `status: "DRAF"` dan header `Location`.

## Bentuk izin (respons GET /izin/{id})

```json
{
  "id": "IZN-202611-0004",
  "judul": "Penggantian tiang miring seksi GD-01A sampai GD-01D",
  "jenis": "PENGGANTIAN_TIANG",
  "uraian": "Tiga tiang miring setelah longsor kecil.",
  "pelaksana": "Vendor Demo Konstruksi",
  "penyulang_id": "PYL-01",
  "gardu_id": ["GD-01A", "GD-01B", "GD-01C", "GD-01D"],
  "jadwal": { "mulai": "2026-11-30T01:00:00Z", "selesai": "2026-11-30T06:00:00Z" },
  "dampak": { "jumlah_gardu": 4, "pelanggan": 1222, "beban_kw": 678, "energi_kwh": 3390, "pelanggan_jam": 6110, "durasi_jam": 5 },
  "status": "DISETUJUI",
  "pemohon_id": "U-BAYU",
  "jenjang_dibutuhkan": ["SPV", "K3", "MANAJER"],
  "putaran": 1,
  "persetujuan": [
    { "peran": "SPV", "pengguna_id": "U-DIMAS", "nama": "Dimas (Supervisor Teknik)", "keputusan": "SETUJU", "waktu": "2026-11-24T04:00:00Z", "putaran": 1 }
  ],
  "checklist": [
    { "kode": "PRA-1", "tahap": "PRA", "uraian": "Briefing K3 dan analisis keselamatan kerja (JSA) sudah dilakukan", "tercentang": false }
  ],
  "dibuat_pada": "2026-11-24T01:00:00Z",
  "diajukan_pada": "2026-11-24T02:00:00Z",
  "mulai_aktual": null,
  "selesai_aktual": null,
  "riwayat": [ { "waktu": "...", "oleh": "Bayu (Perencana)", "ke": "DRAF", "catatan": "draf izin dibuat" } ],

  "nama_pemohon": "Bayu (Perencana)",
  "penyulang": { "id": "PYL-01", "nama": "Penyulang Demo 01", "gi": "GI Demo Utara" },
  "gardu": [ { "id": "GD-01A", "nama": "Gardu Demo 01A", "penyulang_id": "PYL-01", "jumlah_pelanggan": 180, "beban_rata_kw": 90 } ],
  "melewati_jadwal": false,
  "tindakan": ["centang_pra", "mulai"],
  "bertumpang": []
}
```

`tindakan` bergantung pada token yang dikirim. Nilai yang mungkin: `ubah`, `ajukan`, `putuskan`, `centang_pra`, `mulai`, `centang_pasca`, `selesaikan`, `batalkan`.

## POST /izin/cek

Body sama dengan `POST /izin`, ditambah `kecuali_id` opsional (diisi saat mengubah izin agar tidak bentrok dengan dirinya sendiri).

```json
{
  "galat": [],
  "dampak": { "jumlah_gardu": 1, "pelanggan": 180, "beban_kw": 90, "energi_kwh": 180, "pelanggan_jam": 360, "durasi_jam": 2 },
  "jenjang": ["SPV", "K3"],
  "bentrok": [ { "id": "IZN-202611-0004", "judul": "...", "status": "DISETUJUI", "penyulang": "PYL-01", "jadwal": { "...": "..." } } ],
  "peringatan": [],
  "pemberitahuan_cukup": true
}
```

## POST /izin/{id}/ajukan saat bentrok

```json
{
  "error": {
    "kode": "JADWAL_BENTROK",
    "pesan": "jadwal bentrok dengan izin IZN-202611-0004 pada penyulang yang sama",
    "detail": [
      { "id": "IZN-202611-0004", "judul": "Penggantian tiang miring seksi GD-01A sampai GD-01D", "status": "DISETUJUI",
        "penyulang": "PYL-01", "jadwal": { "mulai": "2026-11-30T01:00:00Z", "selesai": "2026-11-30T06:00:00Z" } }
    ]
  }
}
```

## Body tindakan lain

| Endpoint | Body |
|---|---|
| `/putuskan` | `{"keputusan": "SETUJU" \| "TOLAK", "catatan": "wajib bila TOLAK"}` |
| `/checklist` | `{"kode": "PRA-3", "tercentang": true}` |
| `/batalkan` | `{"alasan": "wajib"}` |
| `/ajukan`, `/mulai`, `/selesaikan` | tanpa body |

## GET /ringkasan

```json
{
  "waktu": "2026-11-26T04:09:14Z",
  "per_status": { "BERLANGSUNG": 1, "DIAJUKAN": 3, "DIBATALKAN": 1, "DISETUJUI": 2, "DRAF": 1, "REVISI": 1, "SELESAI": 1 },
  "perlu_saya": 0,
  "berlangsung": 1,
  "melewati_jadwal": 0,
  "rencana_7_hari": 6,
  "pelanggan_7_hari": 3430,
  "pelanggan_jam_7_hari": 12686,
  "energi_kwh_7_hari": 6244,
  "jumlah_selesai": 1,
  "persen_tepat_waktu": 100,
  "rata_rata_persetujuan_jam": 3.3
}
```

## GET /izin/{id}/pemberitahuan

```json
{ "teks": "PEMBERITAHUAN PEMADAMAN TERENCANA\n(contoh dari aplikasi portofolio, data fiktif)\n\nYth. Pelanggan,\n\nDalam rangka penggantian tiang, akan dilakukan pemadaman listrik sementara pada:\n\nWaktu   : Senin, 30 November 2026 pukul 08.00 sampai 13.00 WIB\nWilayah : Gardu Demo 01A, Gardu Demo 01B, Gardu Demo 01C, Gardu Demo 01D\nNomor   : IZN-202611-0004\n\n..." }
```
