// Package seed berisi DATA FIKTIF untuk demo: gardu induk, penyulang,
// gardu distribusi, pengguna, dan contoh izin. Nama orang, gardu, dan
// angka pelanggan adalah karangan dan tidak mewakili aset PLN mana pun.
package seed

import (
	"fmt"
	"time"

	"github.com/muhamadivan1/izin-kerja/internal/domain"
)

// Master mengembalikan data master demo.
func Master() *domain.Master {
	penyulang := []domain.Penyulang{
		{ID: "PYL-01", Nama: "Penyulang Demo 01", GI: "GI Demo Utara"},
		{ID: "PYL-02", Nama: "Penyulang Demo 02", GI: "GI Demo Utara"},
		{ID: "PYL-03", Nama: "Penyulang Demo 03", GI: "GI Demo Utara"},
		{ID: "PYL-04", Nama: "Penyulang Demo 04", GI: "GI Demo Selatan"},
		{ID: "PYL-05", Nama: "Penyulang Demo 05", GI: "GI Demo Selatan"},
		{ID: "PYL-06", Nama: "Penyulang Demo 06", GI: "GI Demo Selatan"},
	}

	// Empat gardu per penyulang. Angka dibuat dengan rumus sederhana agar
	// bervariasi tetapi selalu sama setiap kali dijalankan (deterministik).
	var gardu []domain.Gardu
	for pi, p := range penyulang {
		for gi := 0; gi < 4; gi++ {
			huruf := string(rune('A' + gi)) // rune adalah satu karakter Unicode
			n := pi*4 + gi
			gardu = append(gardu, domain.Gardu{
				ID:              fmt.Sprintf("GD-%s%s", p.ID[4:], huruf),
				Nama:            fmt.Sprintf("Gardu Demo %s%s", p.ID[4:], huruf),
				PenyulangID:     p.ID,
				JumlahPelanggan: 180 + (n*137)%320,
				BebanRataKW:     float64(90 + (n*53)%170),
			})
		}
	}

	pengguna := []domain.Pengguna{
		{ID: "U-RINA", Nama: "Rina (Perencana)", Peran: domain.PeranPemohon},
		{ID: "U-BAYU", Nama: "Bayu (Perencana)", Peran: domain.PeranPemohon},
		{ID: "U-DIMAS", Nama: "Dimas (Supervisor Teknik)", Peran: domain.PeranSPV},
		{ID: "U-SARI", Nama: "Sari (Petugas K3)", Peran: domain.PeranK3},
		{ID: "U-HENDRA", Nama: "Hendra (Manajer)", Peran: domain.PeranManajer},
		{ID: "U-AGUS", Nama: "Agus (Pengawas Lapangan)", Peran: domain.PeranPengawas},
	}
	return domain.BaruMaster(penyulang, gardu, pengguna)
}

// Izin membuat contoh izin di berbagai status. Semua waktu dihitung dari
// "sekarang", jadi demo selalu terlihat segar kapan pun dijalankan.
//
// Setiap izin dibuat lewat method domain yang sama dengan aplikasi
// (Ajukan, Putuskan, Centang, Mulai, Selesaikan). Bila aturan domain
// berubah dan data demo melanggarnya, program langsung panic saat start,
// sehingga kesalahan cepat ketahuan.
func Izin(m *domain.Master, sekarang time.Time, zona *time.Location) ([]domain.Izin, map[string]int) {
	u := func(id string) domain.Pengguna { p, _ := m.CariPengguna(id); return p }
	rina, bayu, dimas, sari, hendra, agus := u("U-RINA"), u("U-BAYU"), u("U-DIMAS"), u("U-SARI"), u("U-HENDRA"), u("U-AGUS")

	// hari(d, jam) = pukul "jam" WIB, d hari dari hari ini.
	lokal := sekarang.In(zona)
	tengahMalam := time.Date(lokal.Year(), lokal.Month(), lokal.Day(), 0, 0, 0, 0, zona)
	hari := func(d int, jam float64) time.Time {
		return tengahMalam.AddDate(0, 0, d).Add(time.Duration(jam * float64(time.Hour))).UTC()
	}

	awalan := "IZN-" + lokal.Format("200601")
	nomor := 0
	var hasil []domain.Izin

	wajib := func(err error) {
		if err != nil {
			panic("data demo melanggar aturan: " + err.Error())
		}
	}

	// buat membuat izin DRAF. Waktu pembuatan = 6 hari sebelum jadwal mulai
	// (atau sekarang, bila itu lebih awal).
	buat := func(pemohon domain.Pengguna, judul string, jenis domain.JenisPekerjaan, penyulang string,
		gardu []string, mulai, selesai time.Time, pelaksana, uraian string) *domain.Izin {
		nomor++
		dibuat := mulai.Add(-6 * 24 * time.Hour)
		if dibuat.After(sekarang) {
			dibuat = sekarang.Add(-2 * time.Hour)
		}
		in := domain.IzinMasukan{Judul: judul, Jenis: jenis, Uraian: uraian, Pelaksana: pelaksana,
			PenyulangID: penyulang, GarduID: gardu, Mulai: mulai, Selesai: selesai}
		g, err := in.Validasi(m)
		wajib(err)
		i := &domain.Izin{ID: fmt.Sprintf("%s-%04d", awalan, nomor), Status: domain.StatusDraf,
			PemohonID: pemohon.ID, DibuatPada: dibuat,
			Persetujuan: []domain.Persetujuan{}, Checklist: []domain.ButirChecklist{}}
		i.TerapkanMasukan(in, g)
		i.CatatBuat(dibuat, pemohon)
		return i
	}
	// ajukan dan setujui semua jenjang. Jam keputusan bergeser sedikit agar realistis.
	ajukan := func(i *domain.Izin) time.Time {
		t := i.DibuatPada.Add(time.Hour)
		wajib(i.Ajukan(u(i.PemohonID), t))
		return t
	}
	setujuiSemua := func(i *domain.Izin, t time.Time) {
		penyetuju := map[domain.Peran]domain.Pengguna{domain.PeranSPV: dimas, domain.PeranK3: sari, domain.PeranManajer: hendra}
		for k, p := range i.JenjangDibutuhkan {
			wajib(i.Putuskan(penyetuju[p], domain.KeputusanSetuju, "", t.Add(time.Duration(k+2)*time.Hour)))
		}
	}
	centangSemua := func(i *domain.Izin, tahap domain.Tahap, t time.Time, kecuali int) {
		n := 0
		for _, b := range i.Checklist {
			if b.Tahap == tahap {
				n++
			}
		}
		for _, b := range i.Checklist {
			if b.Tahap == tahap && n > kecuali {
				wajib(i.Centang(agus, b.Kode, true, t))
				n--
			}
		}
	}

	// 1. SELESAI kemarin, tepat waktu.
	i := buat(rina, "Pemeliharaan rutin GD-02A dan GD-02B", domain.JenisPemeliharaanRutin, "PYL-02",
		[]string{"GD-02A", "GD-02B"}, hari(-1, 9), hari(-1, 12), "Regu Pemeliharaan Demo 1", "Pembersihan isolator dan pengencangan konektor.")
	setujuiSemua(i, ajukan(i))
	centangSemua(i, domain.TahapPra, hari(-1, 8.75), 0)
	wajib(i.Mulai(agus, hari(-1, 9)))
	centangSemua(i, domain.TahapPasca, hari(-1, 11.5), 0)
	wajib(i.Selesaikan(agus, hari(-1, 11.75)))
	hasil = append(hasil, *i)

	// 2. BERLANGSUNG sejak 1 jam lalu, checklist pasca sebagian.
	mulai := sekarang.Add(-time.Hour).Truncate(15 * time.Minute)
	i = buat(bayu, "Penggantian trafo GD-03C", domain.JenisPenggantianTrafo, "PYL-03",
		[]string{"GD-03C"}, mulai, mulai.Add(3*time.Hour), "Vendor Demo Trafo", "Trafo lama diganti unit baru, kapasitas sama.")
	setujuiSemua(i, ajukan(i))
	centangSemua(i, domain.TahapPra, mulai.Add(-20*time.Minute), 0)
	wajib(i.Mulai(agus, mulai))
	hasil = append(hasil, *i)

	// 3. DISETUJUI, mulai sekitar 40 menit lagi, checklist pra kurang 2 butir.
	mulai = sekarang.Add(40 * time.Minute).Truncate(15 * time.Minute)
	i = buat(rina, "Perabasan pohon jalur GD-05A", domain.JenisPerabasanPohon, "PYL-05",
		[]string{"GD-05A"}, mulai, mulai.Add(2*time.Hour), "Regu Perabasan Demo", "Pohon menyentuh kawat fasa saat angin kencang.")
	setujuiSemua(i, ajukan(i))
	centangSemua(i, domain.TahapPra, sekarang.Add(-10*time.Minute), 2)
	hasil = append(hasil, *i)

	// 4. DISETUJUI 4 hari lagi, dampak besar sehingga butuh manajer.
	i = buat(bayu, "Penggantian tiang miring seksi GD-01A sampai GD-01D", domain.JenisPenggantianTiang, "PYL-01",
		[]string{"GD-01A", "GD-01B", "GD-01C", "GD-01D"}, hari(4, 8), hari(4, 13), "Vendor Demo Konstruksi", "Tiga tiang miring setelah longsor kecil.")
	setujuiSemua(i, ajukan(i))
	hasil = append(hasil, *i)

	// 5. DIAJUKAN, sudah disetujui SPV, menunggu K3.
	i = buat(rina, "Perbaikan sambungan GD-04B", domain.JenisPerbaikanSambungan, "PYL-04",
		[]string{"GD-04B"}, hari(5, 9), hari(5, 11), "Regu Pemeliharaan Demo 2", "Sambungan panas terdeteksi saat inspeksi termal.")
	t := ajukan(i)
	wajib(i.Putuskan(dimas, domain.KeputusanSetuju, "", t.Add(3*time.Hour)))
	hasil = append(hasil, *i)

	// 6 dan 7. Dua izin DIAJUKAN di PYL-06 yang jadwalnya tumpang tindih:
	// belum bentrok keras karena belum ada yang disetujui, hanya peringatan.
	i = buat(rina, "Pemeliharaan rutin GD-06A", domain.JenisPemeliharaanRutin, "PYL-06",
		[]string{"GD-06A"}, hari(6, 8), hari(6, 11), "Regu Pemeliharaan Demo 1", "")
	ajukan(i)
	hasil = append(hasil, *i)
	i = buat(bayu, "Perluasan jaringan ke perumahan baru GD-06C", domain.JenisPerluasanJaringan, "PYL-06",
		[]string{"GD-06C", "GD-06D"}, hari(6, 10), hari(6, 14), "Vendor Demo Konstruksi", "Penambahan jurusan JTR untuk 40 rumah baru.")
	ajukan(i)
	hasil = append(hasil, *i)

	// 8. REVISI: ditolak SPV.
	i = buat(bayu, "Pemeliharaan GD-02C", domain.JenisPemeliharaanRutin, "PYL-02",
		[]string{"GD-02C"}, hari(5, 13), hari(5, 15), "Regu Pemeliharaan Demo 2", "")
	t = ajukan(i)
	wajib(i.Putuskan(dimas, domain.KeputusanTolak, "bertepatan dengan acara warga, mohon geser ke pagi hari", t.Add(2*time.Hour)))
	hasil = append(hasil, *i)

	// 9. DRAF minggu depan.
	i = buat(rina, "Penggantian trafo GD-04D", domain.JenisPenggantianTrafo, "PYL-04",
		[]string{"GD-04D"}, hari(9, 9), hari(9, 13), "Vendor Demo Trafo", "Draf, menunggu konfirmasi ketersediaan unit.")
	hasil = append(hasil, *i)

	// 10. DIBATALKAN.
	i = buat(rina, "Pemeliharaan GD-05C", domain.JenisPemeliharaanRutin, "PYL-05",
		[]string{"GD-05C"}, hari(7, 9), hari(7, 11), "Regu Pemeliharaan Demo 1", "")
	t = ajukan(i)
	wajib(i.Batalkan(rina, "digabung dengan pekerjaan bulan depan", t.Add(5*time.Hour)))
	hasil = append(hasil, *i)

	return hasil, map[string]int{awalan: nomor}
}
