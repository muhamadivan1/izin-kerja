package service

import (
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/muhamadivan1/izin-kerja/internal/domain"
	"github.com/muhamadivan1/izin-kerja/internal/seed"
	"github.com/muhamadivan1/izin-kerja/internal/store"
)

// Waktu acuan: Kamis 26 Nov 2026 08.00 WIB.
var acuan = time.Date(2026, 11, 26, 1, 0, 0, 0, time.UTC)

type jamPalsu struct {
	mu sync.Mutex
	t  time.Time
}

func (j *jamPalsu) Sekarang() time.Time  { j.mu.Lock(); defer j.mu.Unlock(); return j.t }
func (j *jamPalsu) Atur(t time.Time)     { j.mu.Lock(); defer j.mu.Unlock(); j.t = t }
func (j *jamPalsu) Maju(d time.Duration) { j.mu.Lock(); defer j.mu.Unlock(); j.t = j.t.Add(d) }

func siapkan(t *testing.T) (*Service, *jamPalsu) {
	t.Helper()
	db, _, err := store.BaruMemori("")
	if err != nil {
		t.Fatal(err)
	}
	jam := &jamPalsu{t: acuan}
	return Baru(db, seed.Master(), Opsi{Jam: jam.Sekarang}), jam
}

func pengguna(t *testing.T, s *Service, id string) domain.Pengguna {
	t.Helper()
	u, err := s.Pengguna(id)
	if err != nil {
		t.Fatal(err)
	}
	return u
}

// masukan membuat izin di PYL-01 pada hari ke-d dari acuan, pukul jam WIB.
func masukan(d int, jamMulai, durasi float64, gardu ...string) domain.IzinMasukan {
	if len(gardu) == 0 {
		gardu = []string{"GD-01A"}
	}
	mulai := acuan.Add(time.Duration(d)*24*time.Hour + time.Duration((jamMulai-8)*float64(time.Hour)))
	return domain.IzinMasukan{
		Judul: "Pekerjaan uji", Jenis: domain.JenisPemeliharaanRutin, Pelaksana: "Regu Uji",
		PenyulangID: "PYL-01", GarduID: gardu,
		Mulai: mulai, Selesai: mulai.Add(time.Duration(durasi * float64(time.Hour))),
	}
}

// setujui membawa izin dari DRAF sampai DISETUJUI.
func setujui(t *testing.T, s *Service, id string) error {
	t.Helper()
	rina := pengguna(t, s, "U-RINA")
	if _, err := s.Ajukan(rina, id); err != nil {
		return err
	}
	for {
		tp, _ := s.Ambil(nil, id)
		if tp.Status != domain.StatusDiajukan {
			return nil
		}
		penyetuju := map[domain.Peran]string{domain.PeranSPV: "U-DIMAS", domain.PeranK3: "U-SARI", domain.PeranManajer: "U-HENDRA"}
		if _, err := s.Putuskan(pengguna(t, s, penyetuju[tp.JenjangBerikutnya]), id, domain.KeputusanSetuju, ""); err != nil {
			return err
		}
	}
}

func TestBuatIzinHanyaPemohon(t *testing.T) {
	s, _ := siapkan(t)
	if _, err := s.BuatIzin(pengguna(t, s, "U-DIMAS"), masukan(5, 9, 2)); !errors.Is(err, domain.ErrTidakBerwenang) {
		t.Errorf("SPV membuat izin: %v", err)
	}
	a, err := s.BuatIzin(pengguna(t, s, "U-RINA"), masukan(5, 9, 2))
	if err != nil {
		t.Fatal(err)
	}
	b, _ := s.BuatIzin(pengguna(t, s, "U-RINA"), masukan(5, 13, 2))
	if a.ID != "IZN-202611-0001" || b.ID != "IZN-202611-0002" {
		t.Errorf("ID %s %s", a.ID, b.ID)
	}
	if a.Status != domain.StatusDraf || a.NamaPemohon != "Rina (Perencana)" || len(a.Gardu) != 1 {
		t.Errorf("tampilan: %+v", a)
	}
	if strings.Join(a.Tindakan, ",") != "ubah,ajukan,batalkan" {
		t.Errorf("tindakan %v", a.Tindakan)
	}
}

func TestBentrokDenganIzinTerkunciDitolak(t *testing.T) {
	s, _ := siapkan(t)
	rina := pengguna(t, s, "U-RINA")
	a, _ := s.BuatIzin(rina, masukan(5, 9, 3))
	if err := setujui(t, s, a.ID); err != nil {
		t.Fatal(err)
	}

	// B di penyulang sama, jam 11-13: bertumpang 1 jam dengan A (9-12).
	b, _ := s.BuatIzin(rina, masukan(5, 11, 2, "GD-01B"))
	_, err := s.Ajukan(rina, b.ID)
	var gb *domain.GalatBentrok
	if !errors.As(err, &gb) || gb.Bentrok[0].ID != a.ID {
		t.Fatalf("seharusnya GalatBentrok dengan %s, didapat %v", a.ID, err)
	}

	// C tepat setelah A selesai (12-14): tidak bentrok.
	c, _ := s.BuatIzin(rina, masukan(5, 12, 2))
	if _, err := s.Ajukan(rina, c.ID); err != nil {
		t.Errorf("izin bersambung seharusnya boleh: %v", err)
	}

	// D di penyulang lain pada jam yang sama: tidak bentrok.
	in := masukan(5, 9, 3)
	in.PenyulangID, in.GarduID = "PYL-02", []string{"GD-02A"}
	d, _ := s.BuatIzin(rina, in)
	if _, err := s.Ajukan(rina, d.ID); err != nil {
		t.Errorf("penyulang lain seharusnya boleh: %v", err)
	}
}

func TestBentrokSesamaDiajukanHanyaPeringatan(t *testing.T) {
	s, _ := siapkan(t)
	rina := pengguna(t, s, "U-RINA")
	a, _ := s.BuatIzin(rina, masukan(5, 9, 3))
	b, _ := s.BuatIzin(rina, masukan(5, 10, 2, "GD-01B"))
	if _, err := s.Ajukan(rina, a.ID); err != nil {
		t.Fatal(err)
	}
	tb, err := s.Ajukan(rina, b.ID)
	if err != nil {
		t.Fatalf("sesama DIAJUKAN seharusnya hanya peringatan: %v", err)
	}
	if len(tb.Bertumpang) != 1 || tb.Bertumpang[0].ID != a.ID {
		t.Errorf("Bertumpang = %+v", tb.Bertumpang)
	}

	// A disetujui penuh lebih dulu. Saat B mencapai jenjang terakhir,
	// pemeriksaan ulang menolak B.
	for _, id := range []string{"U-DIMAS", "U-SARI"} {
		if _, err := s.Putuskan(pengguna(t, s, id), a.ID, domain.KeputusanSetuju, ""); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.Putuskan(pengguna(t, s, "U-DIMAS"), b.ID, domain.KeputusanSetuju, ""); err != nil {
		t.Fatalf("jenjang pertama B belum dicek bentrok: %v", err)
	}
	_, err = s.Putuskan(pengguna(t, s, "U-SARI"), b.ID, domain.KeputusanSetuju, "")
	var gb *domain.GalatBentrok
	if !errors.As(err, &gb) {
		t.Fatalf("jenjang terakhir B seharusnya bentrok, didapat %v", err)
	}
	// Menolak tetap boleh.
	if _, err := s.Putuskan(pengguna(t, s, "U-SARI"), b.ID, domain.KeputusanTolak, "bentrok dengan "+a.ID); err != nil {
		t.Errorf("menolak seharusnya boleh: %v", err)
	}
}

// TestPersetujuanBersamaanTidakMeloloskanDuaIzinBentrok: dua izin yang
// bentrok sama-sama menunggu persetujuan K3 (jenjang terakhir). Dua petugas
// K3 menekan Setuju BERSAMAAN. Tanpa mutex keduanya bisa lolos.
func TestPersetujuanBersamaanTidakMeloloskanDuaIzinBentrok(t *testing.T) {
	for ulang := 0; ulang < 20; ulang++ {
		s, _ := siapkan(t)
		rina := pengguna(t, s, "U-RINA")
		var id []string
		for k := 0; k < 2; k++ {
			iz, _ := s.BuatIzin(rina, masukan(5, 9, 2, []string{"GD-01A", "GD-01B"}[k]))
			_, _ = s.Ajukan(rina, iz.ID)
			_, _ = s.Putuskan(pengguna(t, s, "U-DIMAS"), iz.ID, domain.KeputusanSetuju, "")
			id = append(id, iz.ID)
		}
		sari := pengguna(t, s, "U-SARI")

		var wg sync.WaitGroup
		mulai := make(chan struct{})
		for _, x := range id {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-mulai
				_, _ = s.Putuskan(sari, x, domain.KeputusanSetuju, "")
			}()
		}
		close(mulai)
		wg.Wait()

		disetujui := 0
		for _, x := range id {
			if tp, _ := s.Ambil(nil, x); tp.Status == domain.StatusDisetujui {
				disetujui++
			}
		}
		if disetujui != 1 {
			t.Fatalf("percobaan %d: %d izin bentrok disetujui, seharusnya 1", ulang, disetujui)
		}
	}
}

func TestCekJadwal(t *testing.T) {
	s, _ := siapkan(t)
	rina := pengguna(t, s, "U-RINA")
	a, _ := s.BuatIzin(rina, masukan(5, 9, 3))
	_ = setujui(t, s, a.ID)
	b, _ := s.BuatIzin(rina, masukan(5, 15, 2, "GD-01B"))
	_, _ = s.Ajukan(rina, b.ID)

	// Masukan 10-16 menabrak A (terkunci) dan B (diajukan).
	h, err := s.CekJadwal(masukan(5, 10, 6, "GD-01A", "GD-01B", "GD-01C", "GD-01D"), "")
	if err != nil {
		t.Fatal(err)
	}
	if len(h.Bentrok) != 1 || h.Bentrok[0].ID != a.ID || len(h.Peringatan) != 1 || h.Peringatan[0].ID != b.ID {
		t.Errorf("bentrok %+v peringatan %+v", h.Bentrok, h.Peringatan)
	}
	if h.Dampak.Pelanggan != 1222 || len(h.Jenjang) != 3 || !h.PemberitahuanCukup || len(h.Galat) != 0 {
		t.Errorf("hasil cek %+v", h)
	}

	// Masukan kurang dari 72 jam dan tanpa gardu.
	in := masukan(1, 9, 2)
	in.GarduID = nil
	h, _ = s.CekJadwal(in, "")
	if h.PemberitahuanCukup || len(h.Galat) == 0 {
		t.Errorf("seharusnya ada galat dan pemberitahuan kurang: %+v", h)
	}

	// Mengecek izin A terhadap dirinya sendiri tidak dihitung bentrok.
	h, _ = s.CekJadwal(masukan(5, 9, 3), a.ID)
	if len(h.Bentrok) != 0 {
		t.Errorf("izin bentrok dengan dirinya sendiri: %+v", h.Bentrok)
	}
}

func TestAlurPelaksanaanDanRingkasan(t *testing.T) {
	s, jam := siapkan(t)
	rina := pengguna(t, s, "U-RINA")
	agus := pengguna(t, s, "U-AGUS")
	a, _ := s.BuatIzin(rina, masukan(4, 9, 2))
	if err := setujui(t, s, a.ID); err != nil {
		t.Fatal(err)
	}
	teks, err := s.Pemberitahuan(a.ID)
	if err != nil || !strings.Contains(teks, "Senin, 30 November 2026 pukul 09.00 sampai 11.00 WIB") {
		t.Fatalf("pemberitahuan: %v\n%s", err, teks)
	}

	jam.Atur(a.Jadwal.Mulai.Add(-15 * time.Minute))
	tp, _ := s.Ambil(&agus, a.ID)
	for _, b := range tp.Checklist {
		if b.Tahap == domain.TahapPra {
			if _, err := s.Centang(agus, a.ID, b.Kode, true); err != nil {
				t.Fatal(err)
			}
		}
	}
	if _, err := s.Mulai(agus, a.ID); err != nil {
		t.Fatal(err)
	}
	jam.Atur(a.Jadwal.Selesai.Add(10 * time.Minute))
	r, _ := s.Ringkasan(&agus)
	if r.Berlangsung != 1 || r.MelewatiJadwal != 1 || r.PerluSaya != 1 {
		t.Errorf("ringkasan saat berlangsung %+v", r)
	}

	for _, b := range tp.Checklist {
		if b.Tahap == domain.TahapPasca {
			_, _ = s.Centang(agus, a.ID, b.Kode, true)
		}
	}
	if _, err := s.Selesaikan(agus, a.ID); err != nil {
		t.Fatal(err)
	}
	r, _ = s.Ringkasan(nil)
	if r.JumlahSelesai != 1 || r.PersenTepatWaktu != 0 || r.PerStatus[domain.StatusSelesai] != 1 {
		t.Errorf("ringkasan akhir %+v", r)
	}
	if r.RataRataPersetujuanJam != 0 { // semua keputusan terjadi pada jam yang sama di test
		t.Errorf("rata-rata persetujuan %v", r.RataRataPersetujuanJam)
	}
}

func TestDaftarPerluSaya(t *testing.T) {
	s, _ := siapkan(t)
	if err := s.IsiDataDemo(); err != nil {
		t.Fatal(err)
	}
	harapan := map[string]int{
		"U-DIMAS":  2, // dua izin PYL-06 menunggu SPV
		"U-SARI":   4, // satu menunggu K3 + tiga izin DISETUJUI/BERLANGSUNG untuk checklist
		"U-HENDRA": 0,
		"U-BAYU":   1, // izin REVISI miliknya
	}
	for id, n := range harapan {
		u := pengguna(t, s, id)
		daftar, _ := s.Daftar(&u, Filter{PerluSaya: true})
		r, _ := s.Ringkasan(&u)
		if len(daftar) != n || r.PerluSaya != n {
			t.Errorf("%s: daftar %d ringkasan %d, seharusnya %d", id, len(daftar), r.PerluSaya, n)
		}
	}
	semua, _ := s.Daftar(nil, Filter{})
	for k := 1; k < len(semua); k++ {
		if semua[k].Jadwal.Mulai.Before(semua[k-1].Jadwal.Mulai) {
			t.Fatal("daftar tidak terurut berdasarkan jadwal")
		}
	}
	pyl6, _ := s.Daftar(nil, Filter{PenyulangID: "PYL-06"})
	if len(pyl6) != 2 || len(pyl6[0].Bertumpang) != 1 {
		t.Errorf("PYL-06: %d izin, bertumpang %v", len(pyl6), pyl6[0].Bertumpang)
	}
}

func TestKalender(t *testing.T) {
	s, _ := siapkan(t)
	_ = s.IsiDataDemo()
	r := domain.Rentang{Mulai: acuan.Add(-48 * time.Hour), Selesai: acuan.Add(8 * 24 * time.Hour)}
	hasil, err := s.Kalender(nil, r)
	if err != nil {
		t.Fatal(err)
	}
	if len(hasil) != 8 { // 10 izin demo dikurangi 1 batal dan 1 draf di hari ke-9
		t.Errorf("kalender berisi %d izin", len(hasil))
	}
	if _, err := s.Kalender(nil, domain.Rentang{Mulai: acuan, Selesai: acuan.Add(100 * 24 * time.Hour)}); !errors.Is(err, domain.ErrValidasi) {
		t.Errorf("rentang terlalu panjang: %v", err)
	}
}

func TestPemberitahuanHanyaUntukIzinTerkunci(t *testing.T) {
	s, _ := siapkan(t)
	a, _ := s.BuatIzin(pengguna(t, s, "U-RINA"), masukan(5, 9, 2))
	if _, err := s.Pemberitahuan(a.ID); !errors.Is(err, domain.ErrTransisiTidakValid) {
		t.Errorf("draf: %v", err)
	}
}
