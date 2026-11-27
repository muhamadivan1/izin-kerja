// Package domain berisi aturan bisnis izin kerja dan pemadaman terencana:
// jenis pekerjaan, status, jenjang persetujuan, checklist K3, jadwal,
// dan perhitungan dampak ke pelanggan.
//
// Package ini tidak mengimpor HTTP, database, maupun berkas, sehingga
// semua aturannya bisa diuji dengan cepat (lihat domain_test.go).
package domain

import (
	"errors"
	"fmt"
	"strings"
)

// Sentinel error: dikenali dengan errors.Is(err, domain.ErrXxx).
// Lapisan HTTP memetakannya ke kode status (lihat httpapi/respon.go).
var (
	ErrTidakDitemukan     = errors.New("data tidak ditemukan")
	ErrValidasi           = errors.New("input tidak valid")
	ErrTransisiTidakValid = errors.New("perubahan status tidak diizinkan")
	ErrTidakBerwenang     = errors.New("peran anda tidak berwenang untuk tindakan ini")
	ErrChecklistBelum     = errors.New("checklist K3 belum lengkap")
)

// GalatBentrok adalah CUSTOM ERROR TYPE: struct biasa yang punya method
// Error() string. Tipe apa pun yang punya method itu otomatis memenuhi
// interface bawaan "error".
//
// Bedanya dengan sentinel error: custom error bisa membawa DATA tambahan.
// Di sini kita membawa daftar izin yang bentrok, supaya API bisa
// menampilkannya ke pengguna. Pemanggil mengambilnya dengan errors.As:
//
//	var gb *domain.GalatBentrok
//	if errors.As(err, &gb) { fmt.Println(gb.Bentrok) }
type GalatBentrok struct {
	Bentrok []RingkasBentrok
}

// RingkasBentrok adalah info singkat satu izin yang jadwalnya bertumpang tindih.
type RingkasBentrok struct {
	ID        string  `json:"id"`
	Judul     string  `json:"judul"`
	Status    Status  `json:"status"`
	Penyulang string  `json:"penyulang"`
	Jadwal    Rentang `json:"jadwal"`
}

// Error membuat GalatBentrok memenuhi interface error.
// Receiver pointer (*GalatBentrok) berarti yang memenuhi interface adalah
// *GalatBentrok, bukan GalatBentrok. Karena itu kita selalu mengembalikan
// &GalatBentrok{...}.
func (g *GalatBentrok) Error() string {
	id := make([]string, len(g.Bentrok))
	for i, b := range g.Bentrok {
		id[i] = b.ID
	}
	return fmt.Sprintf("jadwal bentrok dengan izin %s pada penyulang yang sama", strings.Join(id, ", "))
}

// galatValidasi menggabungkan beberapa pesan menjadi satu ErrValidasi.
func galatValidasi(pesan []string) error {
	if len(pesan) == 0 {
		return nil
	}
	return fmt.Errorf("%w: %s", ErrValidasi, strings.Join(pesan, "; "))
}
