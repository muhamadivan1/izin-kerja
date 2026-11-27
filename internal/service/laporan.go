package service

import (
	"fmt"
	"strings"
	"time"

	"github.com/muhamadivan1/izin-kerja/internal/domain"
)

// Ringkasan berisi angka untuk dasbor.
type Ringkasan struct {
	Waktu     time.Time             `json:"waktu"`
	PerStatus map[domain.Status]int `json:"per_status"`
	PerluSaya int                   `json:"perlu_saya"` // izin yang menunggu tindakan pengguna ini

	Berlangsung    int `json:"berlangsung"`
	MelewatiJadwal int `json:"melewati_jadwal"`

	// Pemadaman terencana 7 hari ke depan (DIAJUKAN, DISETUJUI, BERLANGSUNG).
	Rencana7Hari      int     `json:"rencana_7_hari"`
	Pelanggan7Hari    int     `json:"pelanggan_7_hari"`
	PelangganJam7Hari float64 `json:"pelanggan_jam_7_hari"`
	EnergiKWh7Hari    float64 `json:"energi_kwh_7_hari"`

	// Kinerja.
	JumlahSelesai          int     `json:"jumlah_selesai"`
	PersenTepatWaktu       float64 `json:"persen_tepat_waktu"`        // selesai aktual <= jadwal selesai
	RataRataPersetujuanJam float64 `json:"rata_rata_persetujuan_jam"` // diajukan sampai disetujui
}

// Ringkasan menghitung statistik dasbor. u boleh nil.
func (s *Service) Ringkasan(u *domain.Pengguna) (Ringkasan, error) {
	semua, err := s.db.Daftar()
	if err != nil {
		return Ringkasan{}, err
	}
	now := s.sekarang()
	batas := now.Add(7 * 24 * time.Hour)
	r := Ringkasan{Waktu: now, PerStatus: map[domain.Status]int{}}
	for _, st := range []domain.Status{domain.StatusDraf, domain.StatusDiajukan, domain.StatusRevisi,
		domain.StatusDisetujui, domain.StatusBerlangsung, domain.StatusSelesai, domain.StatusDibatalkan} {
		r.PerStatus[st] = 0
	}

	var tepat, jumlahSetuju int
	var totalSetuju time.Duration

	for _, i := range semua {
		r.PerStatus[i.Status]++
		if u != nil && perluTindakan(s.tampilkan(i, semua, u)) {
			r.PerluSaya++
		}
		if i.Status == domain.StatusBerlangsung {
			r.Berlangsung++
			if i.MelewatiJadwal(now) {
				r.MelewatiJadwal++
			}
		}
		akanDatang := i.Jadwal.Selesai.After(now) && i.Jadwal.Mulai.Before(batas)
		if i.Status.MemakaiJadwal() && akanDatang {
			r.Rencana7Hari++
			r.Pelanggan7Hari += i.Dampak.Pelanggan
			r.PelangganJam7Hari += i.Dampak.PelangganJam
			r.EnergiKWh7Hari += i.Dampak.EnergiKWh
		}
		if i.Status == domain.StatusSelesai && i.SelesaiAktual != nil {
			r.JumlahSelesai++
			if !i.SelesaiAktual.After(i.Jadwal.Selesai) {
				tepat++
			}
		}
		if d, ok := lamaPersetujuan(i); ok {
			jumlahSetuju++
			totalSetuju += d
		}
	}
	if r.JumlahSelesai > 0 {
		r.PersenTepatWaktu = bulat1(float64(tepat) / float64(r.JumlahSelesai) * 100)
	}
	if jumlahSetuju > 0 {
		r.RataRataPersetujuanJam = bulat1((totalSetuju / time.Duration(jumlahSetuju)).Hours())
	}
	r.PelangganJam7Hari = bulat1(r.PelangganJam7Hari)
	r.EnergiKWh7Hari = bulat1(r.EnergiKWh7Hari)
	return r, nil
}

// lamaPersetujuan mencari selisih waktu dari pengajuan terakhir sampai
// status DISETUJUI, berdasarkan riwayat.
func lamaPersetujuan(i domain.Izin) (time.Duration, bool) {
	var diajukan, disetujui time.Time
	for _, k := range i.Riwayat {
		switch k.Ke {
		case domain.StatusDiajukan:
			diajukan = k.Waktu
		case domain.StatusDisetujui:
			disetujui = k.Waktu
		}
	}
	if diajukan.IsZero() || disetujui.IsZero() || disetujui.Before(diajukan) {
		return 0, false
	}
	return disetujui.Sub(diajukan), true
}

func bulat1(x float64) float64 { return float64(int64(x*10+0.5)) / 10 }

// Nama hari dan bulan bahasa Indonesia. Paket time di Go hanya mengenal
// nama bahasa Inggris, jadi kita sediakan sendiri.
var (
	namaHari  = [...]string{"Minggu", "Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu"}
	namaBulan = [...]string{"", "Januari", "Februari", "Maret", "April", "Mei", "Juni",
		"Juli", "Agustus", "September", "Oktober", "November", "Desember"}
)

// tanggalID memformat waktu menjadi "Kamis, 26 November 2026".
func tanggalID(t time.Time) string {
	return fmt.Sprintf("%s, %d %s %d", namaHari[t.Weekday()], t.Day(), namaBulan[t.Month()], t.Year())
}

// labelJenis mengubah kode jenis menjadi teks yang enak dibaca.
var labelJenis = map[domain.JenisPekerjaan]string{
	domain.JenisPemeliharaanRutin:  "pemeliharaan rutin jaringan",
	domain.JenisPenggantianTrafo:   "penggantian trafo distribusi",
	domain.JenisPenggantianTiang:   "penggantian tiang",
	domain.JenisPerbaikanSambungan: "perbaikan sambungan jaringan",
	domain.JenisPerabasanPohon:     "perabasan pohon di sekitar jaringan",
	domain.JenisPerluasanJaringan:  "perluasan jaringan",
}

// Pemberitahuan menyusun teks pemberitahuan pemadaman untuk pelanggan.
// Hanya tersedia untuk izin yang sudah DISETUJUI atau BERLANGSUNG.
func (s *Service) Pemberitahuan(id string) (string, error) {
	i, err := s.db.Ambil(id)
	if err != nil {
		return "", err
	}
	if !i.Status.MengunciJadwal() {
		return "", fmt.Errorf("%w: pemberitahuan hanya untuk izin DISETUJUI atau BERLANGSUNG", domain.ErrTransisiTidakValid)
	}
	mulai, selesai := i.Jadwal.Mulai.In(s.zona), i.Jadwal.Selesai.In(s.zona)

	var gardu []string
	for _, gid := range i.GarduID {
		if g, ok := s.master.CariGardu(gid); ok {
			gardu = append(gardu, g.Nama)
		}
	}
	waktu := fmt.Sprintf("%s pukul %s sampai %s WIB", tanggalID(mulai), mulai.Format("15.04"), selesai.Format("15.04"))
	if mulai.YearDay() != selesai.YearDay() {
		waktu = fmt.Sprintf("%s pukul %s sampai %s pukul %s WIB",
			tanggalID(mulai), mulai.Format("15.04"), tanggalID(selesai), selesai.Format("15.04"))
	}

	// strings.Builder menyusun string panjang secara efisien.
	var b strings.Builder
	b.WriteString("PEMBERITAHUAN PEMADAMAN TERENCANA\n")
	b.WriteString("(contoh dari aplikasi portofolio, data fiktif)\n\n")
	b.WriteString("Yth. Pelanggan,\n\n")
	fmt.Fprintf(&b, "Dalam rangka %s, akan dilakukan pemadaman listrik sementara pada:\n\n", labelJenis[i.Jenis])
	fmt.Fprintf(&b, "Waktu   : %s\n", waktu)
	fmt.Fprintf(&b, "Wilayah : %s\n", strings.Join(gardu, ", "))
	fmt.Fprintf(&b, "Nomor   : %s\n\n", i.ID)
	b.WriteString("Waktu penyalaan dapat lebih cepat bila pekerjaan selesai lebih awal. ")
	b.WriteString("Mohon maaf atas ketidaknyamanannya. Terima kasih.\n")
	return b.String(), nil
}
