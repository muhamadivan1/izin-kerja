package domain

import (
	"errors"
	"testing"
	"time"
)

// Data uji kecil yang dibuat langsung di test (tidak memakai package seed,
// supaya package domain tetap tidak bergantung pada package lain).
var (
	t0 = time.Date(2026, 11, 26, 1, 0, 0, 0, time.UTC)

	pemohon  = Pengguna{ID: "P1", Nama: "Pemohon", Peran: PeranPemohon}
	pemohon2 = Pengguna{ID: "P2", Nama: "Pemohon Lain", Peran: PeranPemohon}
	spv      = Pengguna{ID: "S1", Nama: "SPV", Peran: PeranSPV}
	k3       = Pengguna{ID: "K1", Nama: "K3", Peran: PeranK3}
	manajer  = Pengguna{ID: "M1", Nama: "Manajer", Peran: PeranManajer}
	pengawas = Pengguna{ID: "W1", Nama: "Pengawas", Peran: PeranPengawas}
)

func masterUji() *Master {
	return BaruMaster(
		[]Penyulang{{ID: "PYL-A"}, {ID: "PYL-B"}},
		[]Gardu{
			{ID: "G1", PenyulangID: "PYL-A", JumlahPelanggan: 300, BebanRataKW: 100},
			{ID: "G2", PenyulangID: "PYL-A", JumlahPelanggan: 800, BebanRataKW: 250},
			{ID: "G3", PenyulangID: "PYL-B", JumlahPelanggan: 100, BebanRataKW: 40},
		},
		nil,
	)
}

func masukanBaik() IzinMasukan {
	return IzinMasukan{
		Judul: "Pemeliharaan uji", Jenis: JenisPemeliharaanRutin, Pelaksana: "Regu Uji",
		PenyulangID: "PYL-A", GarduID: []string{"G1"},
		Mulai: t0.Add(5 * 24 * time.Hour), Selesai: t0.Add(5*24*time.Hour + 2*time.Hour),
	}
}

// izinBaru membuat izin DRAF dari masukan.
func izinBaru(t *testing.T, in IzinMasukan) *Izin {
	t.Helper()
	g, err := in.Validasi(masterUji())
	if err != nil {
		t.Fatal(err)
	}
	i := &Izin{ID: "IZN-1", Status: StatusDraf, PemohonID: pemohon.ID, DibuatPada: t0}
	i.TerapkanMasukan(in, g)
	return i
}

func TestBertumpang(t *testing.T) {
	jam := func(h int) time.Time { return t0.Add(time.Duration(h) * time.Hour) }
	a := Rentang{jam(8), jam(10)}
	kasus := []struct {
		nama string
		b    Rentang
		ya   bool
	}{
		{"sama persis", Rentang{jam(8), jam(10)}, true},
		{"di dalam", Rentang{jam(8), jam(9)}, true},
		{"menutupi", Rentang{jam(7), jam(11)}, true},
		{"menyentuh di akhir", Rentang{jam(10), jam(12)}, false}, // [8,10) dan [10,12) tidak bentrok
		{"menyentuh di awal", Rentang{jam(6), jam(8)}, false},
		{"sebagian", Rentang{jam(9), jam(12)}, true},
		{"jauh", Rentang{jam(13), jam(14)}, false},
	}
	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			if a.Bertumpang(k.b) != k.ya || k.b.Bertumpang(a) != k.ya {
				t.Errorf("Bertumpang = %v, seharusnya %v (harus simetris)", a.Bertumpang(k.b), k.ya)
			}
		})
	}
}

func TestValidasiMasukan(t *testing.T) {
	m := masterUji()
	salah := map[string]func(*IzinMasukan){
		"judul pendek":         func(in *IzinMasukan) { in.Judul = "abc" },
		"jenis asing":          func(in *IzinMasukan) { in.Jenis = "GALI_TANAH" },
		"pelaksana kosong":     func(in *IzinMasukan) { in.Pelaksana = " " },
		"penyulang asing":      func(in *IzinMasukan) { in.PenyulangID = "PYL-X" },
		"tanpa gardu":          func(in *IzinMasukan) { in.GarduID = nil },
		"gardu penyulang lain": func(in *IzinMasukan) { in.GarduID = []string{"G3"} },
		"gardu dobel":          func(in *IzinMasukan) { in.GarduID = []string{"G1", "G1"} },
		"selesai sebelum":      func(in *IzinMasukan) { in.Selesai = in.Mulai.Add(-time.Hour) },
		"terlalu singkat":      func(in *IzinMasukan) { in.Selesai = in.Mulai.Add(10 * time.Minute) },
		"terlalu lama":         func(in *IzinMasukan) { in.Selesai = in.Mulai.Add(9 * time.Hour) },
		"jadwal kosong":        func(in *IzinMasukan) { in.Mulai = time.Time{} },
	}
	for nama, ubah := range salah {
		t.Run(nama, func(t *testing.T) {
			in := masukanBaik()
			ubah(&in)
			if _, err := in.Validasi(m); !errors.Is(err, ErrValidasi) {
				t.Errorf("seharusnya ErrValidasi, didapat %v", err)
			}
		})
	}
	in := masukanBaik()
	in.GarduID = []string{"G2", "G1"}
	g, err := in.Validasi(m)
	if err != nil || len(g) != 2 || in.GarduID[0] != "G1" {
		t.Errorf("masukan benar ditolak atau tidak diurutkan: %v %v", in.GarduID, err)
	}
}

func TestHitungDampakDanJenjang(t *testing.T) {
	m := masterUji()
	g1, _ := m.CariGardu("G1")
	g2, _ := m.CariGardu("G2")
	r := Rentang{t0, t0.Add(3 * time.Hour)}

	d := HitungDampak([]Gardu{g1, g2}, r)
	if d.Pelanggan != 1100 || d.BebanKW != 350 || d.EnergiKWh != 1050 || d.PelangganJam != 3300 {
		t.Errorf("dampak = %+v", d)
	}
	// > 1000 pelanggan: butuh manajer.
	if j := JenjangPersetujuan(d, r); len(j) != 3 || j[2] != PeranManajer {
		t.Errorf("jenjang = %v", j)
	}
	// Dampak kecil dan singkat: cukup SPV dan K3.
	kecil := HitungDampak([]Gardu{g1}, r)
	if j := JenjangPersetujuan(kecil, r); len(j) != 2 {
		t.Errorf("jenjang kecil = %v", j)
	}
	// Dampak kecil tetapi lebih dari 4 jam: butuh manajer.
	panjang := Rentang{t0, t0.Add(5 * time.Hour)}
	if j := JenjangPersetujuan(kecil, panjang); len(j) != 3 {
		t.Errorf("jenjang durasi panjang = %v", j)
	}
}

func TestAlurPersetujuanBerjenjang(t *testing.T) {
	i := izinBaru(t, masukanBaik())

	if err := i.Ajukan(pemohon2, t0); !errors.Is(err, ErrTidakBerwenang) {
		t.Errorf("pemohon lain mengajukan: %v", err)
	}
	if err := i.Ajukan(pemohon, t0); err != nil {
		t.Fatal(err)
	}
	if i.Status != StatusDiajukan || i.Putaran != 1 || len(i.Checklist) != 10 {
		t.Fatalf("setelah ajukan: %s putaran %d", i.Status, i.Putaran)
	}

	// K3 tidak boleh mendahului SPV.
	if err := i.Putuskan(k3, KeputusanSetuju, "", t0); !errors.Is(err, ErrTidakBerwenang) {
		t.Errorf("K3 mendahului SPV: %v", err)
	}
	if err := i.Putuskan(spv, KeputusanSetuju, "", t0); err != nil {
		t.Fatal(err)
	}
	if g, _ := i.JenjangBerikutnya(); g != PeranK3 || i.Status != StatusDiajukan {
		t.Fatalf("giliran %s, status %s", g, i.Status)
	}
	if err := i.Putuskan(k3, KeputusanSetuju, "", t0); err != nil {
		t.Fatal(err)
	}
	if i.Status != StatusDisetujui {
		t.Errorf("status = %s, seharusnya DISETUJUI", i.Status)
	}
}

func TestTolakLaluAjukanUlang(t *testing.T) {
	i := izinBaru(t, masukanBaik())
	_ = i.Ajukan(pemohon, t0)
	_ = i.Putuskan(spv, KeputusanSetuju, "", t0)

	if err := i.Putuskan(k3, KeputusanTolak, "", t0); !errors.Is(err, ErrValidasi) {
		t.Errorf("tolak tanpa alasan: %v", err)
	}
	if err := i.Putuskan(k3, KeputusanTolak, "JSA belum ada", t0); err != nil {
		t.Fatal(err)
	}
	if i.Status != StatusRevisi {
		t.Fatalf("status %s", i.Status)
	}
	if i.BisaDiubah(pemohon) != nil {
		t.Error("izin REVISI seharusnya bisa diubah pemohon")
	}

	// Pengajuan ulang: persetujuan SPV di putaran 1 tidak berlaku lagi.
	if err := i.Ajukan(pemohon, t0.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if g, _ := i.JenjangBerikutnya(); g != PeranSPV || i.Putaran != 2 {
		t.Errorf("setelah ajukan ulang giliran %s putaran %d", g, i.Putaran)
	}
}

func TestPemohonTidakBolehMenyetujuiSendiri(t *testing.T) {
	i := izinBaru(t, masukanBaik())
	i.PemohonID = spv.ID // seolah SPV yang membuat izin
	_ = i.Ajukan(spv, t0)
	if err := i.Putuskan(spv, KeputusanSetuju, "", t0); !errors.Is(err, ErrTidakBerwenang) {
		t.Errorf("menyetujui sendiri: %v", err)
	}
}

func TestPemberitahuanMinimum(t *testing.T) {
	in := masukanBaik()
	in.Mulai = t0.Add(48 * time.Hour)
	in.Selesai = in.Mulai.Add(2 * time.Hour)
	i := izinBaru(t, in)
	if err := i.Ajukan(pemohon, t0); !errors.Is(err, ErrValidasi) {
		t.Errorf("pengajuan kurang dari 72 jam seharusnya ditolak: %v", err)
	}
}

// izinDisetujui menyiapkan izin yang sudah lolos semua jenjang.
func izinDisetujui(t *testing.T) *Izin {
	t.Helper()
	i := izinBaru(t, masukanBaik())
	for _, err := range []error{
		i.Ajukan(pemohon, t0), i.Putuskan(spv, KeputusanSetuju, "", t0), i.Putuskan(k3, KeputusanSetuju, "", t0),
	} {
		if err != nil {
			t.Fatal(err)
		}
	}
	return i
}

func TestChecklistDanPelaksanaan(t *testing.T) {
	i := izinDisetujui(t)
	jadwal := i.Jadwal.Mulai

	if err := i.Centang(spv, "PRA-1", true, jadwal); !errors.Is(err, ErrTidakBerwenang) {
		t.Errorf("SPV mencentang: %v", err)
	}
	if err := i.Centang(k3, "PASCA-1", true, jadwal); !errors.Is(err, ErrTransisiTidakValid) {
		t.Errorf("pasca sebelum berlangsung: %v", err)
	}
	if err := i.Centang(k3, "TIDAK-ADA", true, jadwal); !errors.Is(err, ErrValidasi) {
		t.Errorf("kode asing: %v", err)
	}
	if err := i.Mulai(pengawas, jadwal); !errors.Is(err, ErrChecklistBelum) {
		t.Errorf("mulai tanpa checklist: %v", err)
	}

	for _, b := range i.Checklist {
		if b.Tahap == TahapPra {
			if err := i.Centang(k3, b.Kode, true, jadwal); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := i.Mulai(pengawas, jadwal.Add(-2*time.Hour)); !errors.Is(err, ErrValidasi) {
		t.Errorf("mulai 2 jam sebelum jadwal: %v", err)
	}
	if err := i.Mulai(k3, jadwal); !errors.Is(err, ErrTidakBerwenang) {
		t.Errorf("K3 memulai: %v", err)
	}
	if err := i.Mulai(pengawas, jadwal.Add(-30*time.Minute)); err != nil {
		t.Fatal(err)
	}

	if err := i.Selesaikan(pengawas, jadwal.Add(time.Hour)); !errors.Is(err, ErrChecklistBelum) {
		t.Errorf("selesai tanpa checklist pasca: %v", err)
	}
	for _, b := range i.Checklist {
		if b.Tahap == TahapPasca {
			_ = i.Centang(pengawas, b.Kode, true, jadwal)
		}
	}
	// Uncentang lalu centang lagi tetap tercatat.
	_ = i.Centang(pengawas, "PASCA-2", false, jadwal)
	if i.ChecklistLengkap(TahapPasca) {
		t.Fatal("PASCA-2 sudah dibatalkan, seharusnya belum lengkap")
	}
	_ = i.Centang(pengawas, "PASCA-2", true, jadwal)

	if !i.MelewatiJadwal(i.Jadwal.Selesai.Add(time.Minute)) {
		t.Error("seharusnya terdeteksi melewati jadwal")
	}
	if err := i.Selesaikan(pengawas, i.Jadwal.Selesai.Add(20*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if i.Status != StatusSelesai || i.SelesaiAktual == nil {
		t.Errorf("status %s", i.Status)
	}
	if terakhir := i.Riwayat[len(i.Riwayat)-1].Catatan; terakhir != "jaringan dinormalkan, terlambat 20m0s dari jadwal" {
		t.Errorf("catatan = %q", terakhir)
	}
}

func TestBatalkan(t *testing.T) {
	i := izinDisetujui(t)
	if err := i.Batalkan(spv, "x", t0); !errors.Is(err, ErrTidakBerwenang) {
		t.Errorf("SPV membatalkan: %v", err)
	}
	if err := i.Batalkan(manajer, " ", t0); !errors.Is(err, ErrValidasi) {
		t.Errorf("tanpa alasan: %v", err)
	}
	if err := i.Batalkan(manajer, "cuaca buruk", t0); err != nil || i.Status != StatusDibatalkan {
		t.Fatalf("manajer membatalkan: %v %s", err, i.Status)
	}
	if err := i.Batalkan(pemohon, "lagi", t0); !errors.Is(err, ErrTransisiTidakValid) {
		t.Errorf("batal dua kali: %v", err)
	}
}

func TestTindakanTersedia(t *testing.T) {
	draf := izinBaru(t, masukanBaik())
	diajukan := izinBaru(t, masukanBaik())
	_ = diajukan.Ajukan(pemohon, t0)
	setuju := izinDisetujui(t)

	kasus := []struct {
		nama  string
		izin  *Izin
		u     Pengguna
		harap []string
	}{
		{"pemohon pada draf", draf, pemohon, []string{AksiUbah, AksiAjukan, AksiBatalkan}},
		{"pemohon lain pada draf", draf, pemohon2, nil},
		{"spv pada diajukan", diajukan, spv, []string{AksiPutuskan}},
		{"k3 belum giliran", diajukan, k3, nil},
		{"pengawas pada disetujui", setuju, pengawas, []string{AksiCentangPra, AksiMulai}},
		{"k3 pada disetujui", setuju, k3, []string{AksiCentangPra}},
		{"manajer pada disetujui", setuju, manajer, []string{AksiBatalkan}},
	}
	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			got := k.izin.TindakanTersedia(k.u)
			if len(got) != len(k.harap) {
				t.Fatalf("didapat %v, seharusnya %v", got, k.harap)
			}
			for idx := range got {
				if got[idx] != k.harap[idx] {
					t.Fatalf("didapat %v, seharusnya %v", got, k.harap)
				}
			}
		})
	}
}

func TestGalatBentrokBisaDikenali(t *testing.T) {
	var err error = &GalatBentrok{Bentrok: []RingkasBentrok{{ID: "IZN-9"}}}
	var gb *GalatBentrok
	if !errors.As(err, &gb) || gb.Bentrok[0].ID != "IZN-9" {
		t.Fatal("errors.As gagal mengenali GalatBentrok")
	}
	if err.Error() != "jadwal bentrok dengan izin IZN-9 pada penyulang yang sama" {
		t.Errorf("pesan = %q", err.Error())
	}
}
