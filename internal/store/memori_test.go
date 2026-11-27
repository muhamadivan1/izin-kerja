package store

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/muhamadivan1/izin-kerja/internal/domain"
)

func contohIzin(id string) domain.Izin {
	now := time.Date(2026, 11, 26, 1, 0, 0, 0, time.UTC)
	return domain.Izin{
		ID: id, Judul: "Uji", GarduID: []string{"G1"}, Status: domain.StatusDraf,
		Checklist: domain.ChecklistBaku(), DibuatPada: now, DiajukanPada: &now,
		Riwayat: []domain.Kejadian{{Waktu: now, Catatan: "asli"}},
	}
}

func TestSimpanBacaUlang(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "izin.json")
	m, terisi, err := BaruMemori(path)
	if err != nil || terisi {
		t.Fatalf("awal: %v %v", terisi, err)
	}
	if err := m.Simpan(contohIzin("IZN-1")); err != nil {
		t.Fatal(err)
	}
	if n, _ := m.NomorBerikutnya("IZN-2611"); n != 1 {
		t.Fatalf("nomor %d", n)
	}

	m2, terisi, err := BaruMemori(path)
	if err != nil || !terisi {
		t.Fatalf("buka ulang: %v %v", terisi, err)
	}
	got, err := m2.Ambil("IZN-1")
	if err != nil || len(got.Checklist) != 10 || got.DiajukanPada == nil {
		t.Fatalf("data tidak utuh: %+v %v", got, err)
	}
	if n, _ := m2.NomorBerikutnya("IZN-2611"); n != 2 {
		t.Errorf("nomor setelah restart %d", n)
	}
	if sisa, _ := filepath.Glob(filepath.Join(filepath.Dir(path), ".izin-*.tmp")); len(sisa) > 0 {
		t.Errorf("berkas sementara tertinggal %v", sisa)
	}
}

func TestSalinanTidakBerbagiMemori(t *testing.T) {
	m, _, _ := BaruMemori("")
	_ = m.Simpan(contohIzin("IZN-1"))

	a, _ := m.Ambil("IZN-1")
	a.GarduID[0] = "DIUBAH"
	a.Checklist[0].Tercentang = true
	a.Riwayat[0].Catatan = "diubah"
	*a.DiajukanPada = time.Time{}

	b, _ := m.Ambil("IZN-1")
	if b.GarduID[0] != "G1" || b.Checklist[0].Tercentang || b.Riwayat[0].Catatan != "asli" || b.DiajukanPada.IsZero() {
		t.Errorf("isi penyimpanan ikut berubah: %+v", b)
	}
}

func TestTidakDitemukanDanBerkasRusak(t *testing.T) {
	m, _, _ := BaruMemori("")
	if _, err := m.Ambil("X"); !errors.Is(err, domain.ErrTidakDitemukan) {
		t.Errorf("Ambil: %v", err)
	}
	path := filepath.Join(t.TempDir(), "rusak.json")
	_ = os.WriteFile(path, []byte("{"), 0o644)
	if _, _, err := BaruMemori(path); err == nil {
		t.Error("berkas rusak seharusnya error")
	}
}

func TestRollbackSaatGagalTulis(t *testing.T) {
	dir := t.TempDir()
	bukanFolder := filepath.Join(dir, "berkas")
	_ = os.WriteFile(bukanFolder, []byte("x"), 0o644)
	m := &Memori{izin: map[string]domain.Izin{}, nomor: map[string]int{}, path: filepath.Join(bukanFolder, "izin.json")}

	if err := m.Simpan(contohIzin("IZN-1")); err == nil {
		t.Fatal("seharusnya gagal")
	}
	if _, err := m.Ambil("IZN-1"); !errors.Is(err, domain.ErrTidakDitemukan) {
		t.Error("rollback tidak terjadi")
	}
}
