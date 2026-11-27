package domain

import (
	"fmt"
	"math"
	"time"
)

// Aturan jadwal. SEMUA ANGKA INI ASUMSI DEMO, bukan aturan resmi PLN.
// Di aplikasi nyata, nilai seperti ini sebaiknya bisa diatur tanpa
// mengubah kode (misalnya dari tabel konfigurasi).
const (
	DurasiMinimum  = 30 * time.Minute
	DurasiMaksimum = 8 * time.Hour
	// PemberitahuanMinimum: jarak minimal antara waktu pengajuan dan waktu
	// mulai pemadaman, agar pelanggan sempat diberi tahu.
	PemberitahuanMinimum = 72 * time.Hour
	// MulaiLebihAwal: pekerjaan boleh dimulai paling cepat sekian menit
	// sebelum jadwal (misalnya regu sudah siap lebih dulu).
	MulaiLebihAwal = 60 * time.Minute
)

// Rentang adalah selang waktu [Mulai, Selesai).
// Tanda "[" berarti Mulai termasuk, ")" berarti Selesai tidak termasuk.
// Dengan aturan ini, pekerjaan 08.00-10.00 dan 10.00-12.00 TIDAK dianggap
// bentrok, karena yang satu berakhir tepat saat yang lain dimulai.
type Rentang struct {
	Mulai   time.Time `json:"mulai"`
	Selesai time.Time `json:"selesai"`
}

// Durasi mengembalikan panjang rentang.
func (r Rentang) Durasi() time.Duration {
	return r.Selesai.Sub(r.Mulai)
}

// Bertumpang memeriksa apakah dua rentang saling tumpang tindih.
//
// Rumus klasik: A dan B bertumpang bila A mulai sebelum B selesai DAN
// B mulai sebelum A selesai. Coba gambar di kertas dengan beberapa
// kemungkinan posisi, rumus ini selalu benar.
func (r Rentang) Bertumpang(lain Rentang) bool {
	return r.Mulai.Before(lain.Selesai) && lain.Mulai.Before(r.Selesai)
}

// Validasi memeriksa aturan dasar jadwal (tidak tergantung waktu sekarang).
func (r Rentang) Validasi() []string {
	var salah []string
	if r.Mulai.IsZero() || r.Selesai.IsZero() {
		return []string{"jadwal mulai dan selesai wajib diisi"}
	}
	d := r.Durasi()
	switch {
	case d <= 0:
		salah = append(salah, "jadwal selesai harus setelah jadwal mulai")
	case d < DurasiMinimum:
		salah = append(salah, fmt.Sprintf("durasi minimal %v", DurasiMinimum))
	case d > DurasiMaksimum:
		salah = append(salah, fmt.Sprintf("durasi maksimal %v, pecah menjadi beberapa izin", DurasiMaksimum))
	}
	return salah
}

// Dampak adalah perkiraan akibat pemadaman terhadap pelanggan.
type Dampak struct {
	JumlahGardu  int     `json:"jumlah_gardu"`
	Pelanggan    int     `json:"pelanggan"`
	BebanKW      float64 `json:"beban_kw"`
	EnergiKWh    float64 `json:"energi_kwh"`    // estimasi energi tak tersalur
	PelangganJam float64 `json:"pelanggan_jam"` // pelanggan x jam padam
	DurasiJam    float64 `json:"durasi_jam"`
}

// HitungDampak menjumlahkan pelanggan dan beban dari gardu yang dipadamkan.
//
// Energi tak tersalur dihitung sederhana: beban rata-rata x durasi.
// Ini estimasi kasar untuk perencanaan, bukan angka penagihan.
func HitungDampak(gardu []Gardu, r Rentang) Dampak {
	d := Dampak{JumlahGardu: len(gardu)}
	for _, g := range gardu {
		d.Pelanggan += g.JumlahPelanggan
		d.BebanKW += g.BebanRataKW
	}
	jam := r.Durasi().Hours()
	if jam < 0 {
		jam = 0
	}
	d.DurasiJam = bulat(jam, 2)
	d.BebanKW = bulat(d.BebanKW, 1)
	d.EnergiKWh = bulat(d.BebanKW*jam, 1)
	d.PelangganJam = bulat(float64(d.Pelanggan)*jam, 1)
	return d
}

// bulat membulatkan x ke n angka di belakang koma.
func bulat(x float64, n int) float64 {
	p := math.Pow(10, float64(n))
	return math.Round(x*p) / p
}
