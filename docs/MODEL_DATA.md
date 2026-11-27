# Model Data

Sumber kebenaran: `internal/domain/*.go`. Nama kolom di tabel memakai nama field JSON.

## 1. Relasi

```mermaid
erDiagram
    PENYULANG ||--|{ GARDU : memiliki
    PENYULANG ||--o{ IZIN : "dipadamkan oleh"
    IZIN }o--|{ GARDU : "memadamkan"
    PENGGUNA ||--o{ IZIN : "mengajukan"
    IZIN ||--o{ PERSETUJUAN : "punya"
    PENGGUNA ||--o{ PERSETUJUAN : "memberi"
    IZIN ||--|{ BUTIR_CHECKLIST : "punya 10"
    IZIN ||--o{ KEJADIAN : "riwayat"

    IZIN {
        string id PK "IZN-YYYYMM-NNNN"
        string judul
        string jenis
        string penyulang_id FK
        string gardu_id "array"
        datetime jadwal_mulai
        datetime jadwal_selesai
        string status
        string pemohon_id FK
        string jenjang_dibutuhkan "array peran"
        int putaran
        datetime mulai_aktual "null"
        datetime selesai_aktual "null"
    }
    PERSETUJUAN {
        string peran
        string pengguna_id FK
        string keputusan "SETUJU atau TOLAK"
        string catatan
        int putaran
        datetime waktu
    }
    BUTIR_CHECKLIST {
        string kode "PRA-1 ... PASCA-4"
        string tahap "PRA atau PASCA"
        bool tercentang
        string oleh
    }
    GARDU {
        string id PK "GD-01A"
        string penyulang_id FK
        int jumlah_pelanggan
        float beban_rata_kw
    }
    PENYULANG {
        string id PK "PYL-01"
        string gi
    }
    PENGGUNA {
        string id PK
        string nama
        string peran
    }
    KEJADIAN {
        datetime waktu
        string oleh
        string dari
        string ke
        string catatan
    }
```

Di versi ini data disimpan sebagai dokumen JSON (persetujuan, checklist, dan riwayat menempel di izin). Diagram di atas sekaligus menjadi rancangan tabel bila pindah ke PostgreSQL.

## 2. Izin

| Field | Wajib saat dibuat | Aturan |
|---|---|---|
| `judul` | ya | 5 sampai 120 karakter |
| `jenis` | ya | salah satu enum JenisPekerjaan |
| `pelaksana` | ya | regu atau vendor |
| `uraian` | tidak | maksimal 1000 karakter |
| `penyulang_id` | ya | harus ada di master |
| `gardu_id` | ya | minimal 1, milik penyulang yang sama, tidak dobel |
| `mulai`, `selesai` | ya | durasi 30 menit sampai 8 jam |

Field yang diisi sistem: `id`, `status`, `pemohon_id`, `dampak`, `jenjang_dibutuhkan`, `putaran`, `persetujuan`, `checklist`, `dibuat_pada`, `diajukan_pada`, `mulai_aktual`, `selesai_aktual`, `riwayat`.

Field tambahan di respons API (dihitung, tidak disimpan): `nama_pemohon`, `penyulang`, `gardu`, `jenjang_berikutnya`, `melewati_jadwal`, `tindakan`, `bertumpang`.

## 3. Enum

| Tipe | Nilai |
|---|---|
| JenisPekerjaan | `PEMELIHARAAN_RUTIN`, `PENGGANTIAN_TRAFO`, `PENGGANTIAN_TIANG`, `PERBAIKAN_SAMBUNGAN`, `PERABASAN_POHON`, `PERLUASAN_JARINGAN` |
| Status | `DRAF`, `DIAJUKAN`, `REVISI`, `DISETUJUI`, `BERLANGSUNG`, `SELESAI`, `DIBATALKAN` |
| Peran | `PEMOHON`, `SPV`, `K3`, `MANAJER`, `PENGAWAS` |
| Keputusan | `SETUJU`, `TOLAK` |
| Tahap checklist | `PRA`, `PASCA` |

## 4. Rumus

```
Dampak
  pelanggan      = Σ jumlah_pelanggan gardu terpilih
  beban_kw       = Σ beban_rata_kw gardu terpilih
  energi_kwh     = beban_kw × durasi_jam          (estimasi energi tak tersalur)
  pelanggan_jam  = pelanggan × durasi_jam

Bentrok
  A dan B bertumpang  ⇔  A.mulai < B.selesai  DAN  B.mulai < A.selesai
  (rentang setengah terbuka [mulai, selesai), jadi 08–10 dan 10–12 tidak bentrok)

Jenjang persetujuan
  SPV → K3                       selalu
  SPV → K3 → MANAJER             bila pelanggan > 1000 ATAU durasi > 4 jam
```

## 5. Aturan waktu (asumsi demo)

| Aturan | Nilai |
|---|---|
| Durasi minimum | 30 menit |
| Durasi maksimum | 8 jam |
| Jeda pengajuan ke mulai | ≥ 72 jam |
| Boleh mulai lebih awal dari jadwal | ≤ 60 menit |

## 6. Bentuk berkas `data/izin.json`

```json
{
  "versi": 1,
  "izin": [ { "id": "IZN-202611-0001", "...": "..." } ],
  "nomor": { "IZN-202611": 10 }
}
```
