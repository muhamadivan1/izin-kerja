# CHANGELOG

Format mengikuti [Keep a Changelog](https://keepachangelog.com/id-ID/1.1.0/) dan [Semantic Versioning](https://semver.org/lang/id/).

## [1.0.0] - 2026-11-26

### Ditambahkan
- Izin kerja dengan 6 jenis pekerjaan, pilihan penyulang dan gardu, jadwal WIB.
- Perhitungan dampak: pelanggan, beban, pelanggan × jam, estimasi kWh tak tersalur.
- Deteksi tumpang tindih jadwal per penyulang: bentrok keras (409 + detail) dan peringatan.
- Persetujuan berjenjang SPV → K3 → Manajer (manajer bila > 1000 pelanggan atau > 4 jam), penolakan beralasan, putaran revisi.
- Cek bentrok ulang di jenjang terakhir dan mutex service, diuji dengan persetujuan bersamaan.
- Checklist K3 PRA (6 butir) dan PASCA (4 butir) sebagai syarat mulai dan selesai.
- Pelaksanaan: batas mulai lebih awal 60 menit, deteksi melewati jadwal, catatan keterlambatan.
- Teks pemberitahuan pelanggan berbahasa Indonesia.
- Login token HMAC-SHA256, 6 akun demo, otorisasi per peran di backend, daftar `tindakan` untuk UI.
- REST API 21 endpoint dengan format galat seragam.
- Frontend React: masuk, dasbor, daftar dengan filter di URL, form dengan pemeriksaan langsung, detail dengan stepper persetujuan dan checklist, kalender mingguan.
- Data demo fiktif: 6 penyulang, 24 gardu, 10 izin di semua status.
- 38 fungsi test Go (85 dengan sub-test) lolos race detector, 12 test Vitest.
- Dokumen: PRD, arsitektur, UML (Mermaid + PNG), BPMN (.bpmn + .png), API, model data, rencana uji, panduan belajar, menjalankan, GitHub, hosting, catatan wawancara.
- GitHub Actions (CI backend + frontend, deploy Pages), render.yaml, Dockerfile.
