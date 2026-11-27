# Diagram UML

Semua diagram ditulis dengan Mermaid sehingga tampil langsung di GitHub. Versi PNG ada di folder [uml/](uml/).

## 1. Use case

```mermaid
flowchart LR
    PM([Pemohon])
    SPV([Supervisor Teknik])
    K3([Petugas K3])
    MJ([Manajer])
    PW([Pengawas Lapangan])

    subgraph Aplikasi Izin Kerja
        UC1(Membuat dan mengubah izin)
        UC2(Melihat dampak dan bentrok jadwal)
        UC3(Mengajukan izin)
        UC4(Menyetujui atau menolak)
        UC5(Mengisi checklist K3)
        UC6(Memulai pekerjaan)
        UC7(Menormalkan jaringan)
        UC8(Membatalkan izin)
        UC9(Melihat kalender pemadaman)
        UC10(Membuat teks pemberitahuan pelanggan)
        UC11(Melihat dasbor)
    end

    PM --- UC1 & UC3 & UC8 & UC9 & UC11
    SPV --- UC4 & UC9 & UC11
    K3 --- UC4 & UC5 & UC10
    MJ --- UC4 & UC8 & UC11
    PW --- UC5 & UC6 & UC7
    UC1 -. include .-> UC2
    UC3 -. include .-> UC2
```

## 2. Diagram kelas

```mermaid
classDiagram
    direction LR
    class Izin {
        +string ID
        +string Judul
        +JenisPekerjaan Jenis
        +string PenyulangID
        +[]string GarduID
        +Rentang Jadwal
        +Dampak Dampak
        +Status Status
        +string PemohonID
        +[]Peran JenjangDibutuhkan
        +int Putaran
        +[]Persetujuan Persetujuan
        +[]ButirChecklist Checklist
        +time? MulaiAktual
        +time? SelesaiAktual
        +[]Kejadian Riwayat
        +Ajukan(u, waktu) error
        +Putuskan(u, keputusan, catatan, waktu) error
        +Centang(u, kode, nilai, waktu) error
        +Mulai(u, waktu) error
        +Selesaikan(u, waktu) error
        +Batalkan(u, alasan, waktu) error
        +JenjangBerikutnya() Peran
        +TindakanTersedia(u) []string
    }
    class Rentang {
        +time Mulai
        +time Selesai
        +Bertumpang(lain) bool
        +Durasi() Duration
    }
    class Dampak {
        +int Pelanggan
        +float BebanKW
        +float EnergiKWh
        +float PelangganJam
    }
    class Persetujuan {
        +Peran Peran
        +string Nama
        +Keputusan Keputusan
        +string Catatan
        +int Putaran
    }
    class ButirChecklist {
        +string Kode
        +Tahap Tahap
        +bool Tercentang
    }
    class GalatBentrok {
        +[]RingkasBentrok Bentrok
        +Error() string
    }
    class Master {
        +[]Penyulang Penyulang
        +[]Gardu Gardu
        +[]Pengguna Pengguna
        +CariGardu(id)
        +CariPengguna(id)
    }
    class Penyimpanan {
        <<interface>>
        +Ambil(id)
        +Daftar()
        +Simpan(izin)
        +NomorBerikutnya(kunci)
        +Reset(izin, nomor)
    }
    class Memori
    class Service {
        -Mutex mu
        +BuatIzin()
        +Ajukan()
        +Putuskan()
        +CekJadwal()
        +Kalender()
        +Ringkasan()
        +Pemberitahuan()
    }
    class Penanda {
        +Terbitkan(id) token
        +Periksa(token) id
    }
    class Server {
        +Handler()
    }

    Izin *-- Rentang
    Izin *-- Dampak
    Izin "1" *-- "many" Persetujuan
    Izin "1" *-- "10" ButirChecklist
    Memori ..|> Penyimpanan
    Service --> Penyimpanan
    Service --> Master
    Service ..> GalatBentrok : membuat
    Server --> Service
    Server --> Penanda
```

Tanda `?` berarti field boleh kosong (pointer `*time.Time` bernilai nil).

## 3. State diagram izin

```mermaid
stateDiagram-v2
    [*] --> DRAF: pemohon membuat
    DRAF --> DIAJUKAN: ajukan (≥72 jam sebelum mulai, tidak bentrok)
    DRAF --> DIBATALKAN
    DIAJUKAN --> DIAJUKAN: satu jenjang setuju, masih ada jenjang berikutnya
    DIAJUKAN --> DISETUJUI: jenjang terakhir setuju (cek bentrok ulang)
    DIAJUKAN --> REVISI: salah satu jenjang menolak
    DIAJUKAN --> DIBATALKAN
    REVISI --> DIAJUKAN: diperbaiki lalu diajukan ulang (putaran +1)
    REVISI --> DIBATALKAN
    DISETUJUI --> BERLANGSUNG: checklist PRA lengkap, pengawas memulai
    DISETUJUI --> DIBATALKAN
    BERLANGSUNG --> SELESAI: checklist PASCA lengkap, jaringan dinormalkan
    SELESAI --> [*]
    DIBATALKAN --> [*]
```

Sumber kebenaran: map `transisi` di `internal/domain/izin.go`.

## 4. Sequence: mengajukan izin yang bentrok

```mermaid
sequenceDiagram
    actor P as Pemohon
    participant UI as React
    participant H as httpapi
    participant S as Service
    participant D as domain.Izin
    participant DB as Penyimpanan

    P->>UI: ubah jadwal di form
    UI->>H: POST /izin/cek (debounce 400 ms)
    H->>S: CekJadwal(masukan)
    S-->>UI: dampak, jenjang, bentrok, peringatan
    UI-->>P: tombol "Simpan & ajukan" nonaktif bila bentrok
    P->>UI: klik Ajukan
    UI->>H: POST /izin/{id}/ajukan + Bearer token
    H->>H: kenali(): Periksa token, titip pengguna di context
    H->>S: Ajukan(pengguna, id)
    S->>S: mu.Lock()
    S->>DB: Ambil(id), Daftar()
    S->>S: cariTumpang(hanya izin DISETUJUI/BERLANGSUNG)
    alt ada bentrok
        S-->>H: &GalatBentrok{Bentrok: [...]}
        H-->>UI: 409 JADWAL_BENTROK + detail
    else aman
        S->>D: Ajukan(pengguna, waktu)
        D->>D: cek status, pemilik, jeda 72 jam
        S->>DB: Simpan(izin)
        S-->>H: Tampil
        H-->>UI: 200
    end
```

## 5. Sequence: masuk dan token

```mermaid
sequenceDiagram
    participant UI as React
    participant H as httpapi
    participant A as auth.Penanda

    UI->>H: POST /masuk {pengguna_id, sandi}
    H->>H: ConstantTimeCompare(sandi)
    H->>A: Terbitkan(id)
    A-->>H: base64(id|exp).base64(HMAC)
    H-->>UI: token, kedaluwarsa, pengguna
    UI->>UI: simpan di localStorage
    UI->>H: GET /izin/{id}  Authorization: Bearer token
    H->>A: Periksa(token)
    A->>A: hitung ulang HMAC, hmac.Equal, cek kedaluwarsa
    A-->>H: id pengguna
    H-->>UI: izin + tindakan yang boleh untuk peran ini
```

## 6. Activity: memutuskan persetujuan

```mermaid
flowchart TD
    A([Putuskan izin, pengguna, keputusan]) --> L[Kunci mutex service]
    L --> B{Status DIAJUKAN?}
    B -- tidak --> X1[[409 TRANSISI_TIDAK_VALID]]
    B -- ya --> C{Peran pengguna = giliran<br/>dan bukan pemohon?}
    C -- tidak --> X2[[403 TIDAK_BERWENANG]]
    C -- ya --> D{Keputusan?}
    D -- TOLAK --> E{Alasan diisi?}
    E -- tidak --> X3[[422 VALIDASI]]
    E -- ya --> F[Status REVISI]
    D -- SETUJU --> G{Jenjang terakhir?}
    G -- tidak --> H[Catat persetujuan, tunggu jenjang berikutnya]
    G -- ya --> I{Bentrok dengan izin<br/>yang sudah DISETUJUI?}
    I -- ya --> X4[[409 JADWAL_BENTROK]]
    I -- tidak --> J[Status DISETUJUI]
    F & H & J --> K[Simpan, lepas mutex]
```
