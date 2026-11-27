package seed

import (
	"testing"
	"time"

	"github.com/muhamadivan1/izin-kerja/internal/domain"
)

// TestDataDemoSahDiBerbagaiWaktu menjalankan pembuatan data demo pada
// beberapa jam berbeda. Bila ada aturan domain yang dilanggar, seed akan
// panic dan test ini gagal.
func TestDataDemoSahDiBerbagaiWaktu(t *testing.T) {
	m := Master()
	wib := time.FixedZone("WIB", 7*3600)
	for _, jam := range []int{0, 6, 9, 13, 17, 23} {
		now := time.Date(2026, 11, 30, jam, 7, 0, 0, wib)
		izin, nomor := Izin(m, now, wib)
		if len(izin) != 10 || nomor["IZN-202611"] != 10 {
			t.Fatalf("jam %d: %d izin, nomor %v", jam, len(izin), nomor)
		}
		hitung := map[domain.Status]int{}
		for _, i := range izin {
			hitung[i.Status]++
		}
		harapan := map[domain.Status]int{
			domain.StatusSelesai: 1, domain.StatusBerlangsung: 1, domain.StatusDisetujui: 2,
			domain.StatusDiajukan: 3, domain.StatusRevisi: 1, domain.StatusDraf: 1, domain.StatusDibatalkan: 1,
		}
		for st, n := range harapan {
			if hitung[st] != n {
				t.Errorf("jam %d: status %s = %d, seharusnya %d", jam, st, hitung[st], n)
			}
		}
	}
}

func TestMasterKonsisten(t *testing.T) {
	m := Master()
	if len(m.Penyulang) != 6 || len(m.Gardu) != 24 || len(m.Pengguna) != 6 {
		t.Fatalf("jumlah master salah")
	}
	for _, g := range m.Gardu {
		if _, ok := m.CariPenyulang(g.PenyulangID); !ok {
			t.Errorf("gardu %s menunjuk penyulang yang tidak ada", g.ID)
		}
	}
	if _, ok := m.CariGardu("GD-01A"); !ok {
		t.Error("GD-01A tidak ditemukan")
	}
}
