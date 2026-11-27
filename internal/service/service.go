// Package service berisi logika aplikasi (use case) izin kerja.
//
// Aturan pada satu izin ada di package domain. Service menambahkan aturan
// yang butuh banyak izin sekaligus (bentrok jadwal), mengurus ID, menyimpan
// hasil, dan menyusun data tampilan.
package service

import (
	"fmt"
	"io"
	"log/slog"
	"slices"
	"sort"
	"sync"
	"time"

	"github.com/muhamadivan1/izin-kerja/internal/domain"
	"github.com/muhamadivan1/izin-kerja/internal/seed"
	"github.com/muhamadivan1/izin-kerja/internal/store"
)

// Opsi pengaturan opsional.
type Opsi struct {
	Jam  func() time.Time // sumber waktu, diganti jam palsu saat test
	Zona *time.Location   // zona untuk ID dan teks pemberitahuan (bawaan WIB)
	Log  *slog.Logger
}

// Service adalah pusat logika aplikasi.
type Service struct {
	// mu menyerialkan semua operasi TULIS. Pemeriksaan bentrok jadwal lalu
	// penyimpanan harus terjadi tanpa disela, kalau tidak dua izin yang
	// bentrok bisa sama-sama lolos (race condition "check-then-act").
	mu sync.Mutex

	db     store.Penyimpanan
	master *domain.Master
	jam    func() time.Time
	zona   *time.Location
	log    *slog.Logger
}

// Baru membuat Service.
func Baru(db store.Penyimpanan, master *domain.Master, o Opsi) *Service {
	if o.Jam == nil {
		o.Jam = time.Now
	}
	if o.Zona == nil {
		o.Zona = time.FixedZone("WIB", 7*3600)
	}
	if o.Log == nil {
		o.Log = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	return &Service{db: db, master: master, jam: o.Jam, zona: o.Zona, log: o.Log}
}

func (s *Service) sekarang() time.Time { return s.jam().UTC().Truncate(time.Second) }

// Master mengembalikan data master (untuk endpoint referensi).
func (s *Service) Master() *domain.Master { return s.master }

// Pengguna mencari pengguna berdasarkan ID.
func (s *Service) Pengguna(id string) (domain.Pengguna, error) {
	u, ok := s.master.CariPengguna(id)
	if !ok {
		return domain.Pengguna{}, fmt.Errorf("pengguna %s: %w", id, domain.ErrTidakDitemukan)
	}
	return u, nil
}

// ---------------------------------------------------------------------------
// TAMPILAN
// ---------------------------------------------------------------------------

// Tampil adalah izin yang dilengkapi data turunan untuk UI.
type Tampil struct {
	domain.Izin
	NamaPemohon       string                  `json:"nama_pemohon"`
	Penyulang         domain.Penyulang        `json:"penyulang"`
	Gardu             []domain.Gardu          `json:"gardu"`
	JenjangBerikutnya domain.Peran            `json:"jenjang_berikutnya,omitempty"`
	MelewatiJadwal    bool                    `json:"melewati_jadwal"`
	Tindakan          []string                `json:"tindakan"`
	Bertumpang        []domain.RingkasBentrok `json:"bertumpang"` // izin lain yang jadwalnya tumpang tindih
}

// tampilkan menyusun Tampil. semua = seluruh izin, dipakai mencari tumpang tindih.
// u boleh kosong (pengunjung yang belum masuk), Tindakan menjadi kosong.
func (s *Service) tampilkan(i domain.Izin, semua []domain.Izin, u *domain.Pengguna) Tampil {
	t := Tampil{Izin: i, Tindakan: []string{}, Bertumpang: []domain.RingkasBentrok{}}
	if p, ok := s.master.CariPengguna(i.PemohonID); ok {
		t.NamaPemohon = p.Nama
	}
	t.Penyulang, _ = s.master.CariPenyulang(i.PenyulangID)
	for _, id := range i.GarduID {
		if g, ok := s.master.CariGardu(id); ok {
			t.Gardu = append(t.Gardu, g)
		}
	}
	if i.Status == domain.StatusDiajukan {
		t.JenjangBerikutnya, _ = i.JenjangBerikutnya()
	}
	t.MelewatiJadwal = i.MelewatiJadwal(s.sekarang())
	if u != nil {
		t.Tindakan = append(t.Tindakan, i.TindakanTersedia(*u)...)
	}
	if i.Status.MemakaiJadwal() || i.Status == domain.StatusDraf || i.Status == domain.StatusRevisi {
		t.Bertumpang = cariTumpang(i.ID, i.PenyulangID, i.Jadwal, semua, false)
	}
	return t
}

// ringkas mengubah izin menjadi info singkat untuk daftar bentrok.
func ringkas(i domain.Izin) domain.RingkasBentrok {
	return domain.RingkasBentrok{ID: i.ID, Judul: i.Judul, Status: i.Status, Penyulang: i.PenyulangID, Jadwal: i.Jadwal}
}

// cariTumpang mencari izin lain di penyulang yang sama dengan jadwal tumpang
// tindih. Bila hanyaTerkunci = true, hanya izin DISETUJUI/BERLANGSUNG.
func cariTumpang(kecuali, penyulang string, r domain.Rentang, semua []domain.Izin, hanyaTerkunci bool) []domain.RingkasBentrok {
	hasil := []domain.RingkasBentrok{}
	for _, lain := range semua {
		if lain.ID == kecuali || lain.PenyulangID != penyulang || !lain.Status.MemakaiJadwal() {
			continue
		}
		if hanyaTerkunci && !lain.Status.MengunciJadwal() {
			continue
		}
		if lain.Jadwal.Bertumpang(r) {
			hasil = append(hasil, ringkas(lain))
		}
	}
	return hasil
}

// ---------------------------------------------------------------------------
// BACA
// ---------------------------------------------------------------------------

// Filter daftar izin. Field kosong = tidak disaring.
type Filter struct {
	Status      domain.Status
	PenyulangID string
	PerluSaya   bool // hanya izin yang menunggu tindakan pengguna ini
}

// Daftar mengembalikan izin terurut: jadwal terdekat di atas.
func (s *Service) Daftar(u *domain.Pengguna, f Filter) ([]Tampil, error) {
	semua, err := s.db.Daftar()
	if err != nil {
		return nil, err
	}
	hasil := []Tampil{}
	for _, i := range semua {
		if f.Status != "" && i.Status != f.Status {
			continue
		}
		if f.PenyulangID != "" && i.PenyulangID != f.PenyulangID {
			continue
		}
		t := s.tampilkan(i, semua, u)
		if f.PerluSaya && !perluTindakan(t) {
			continue
		}
		hasil = append(hasil, t)
	}
	sort.SliceStable(hasil, func(a, b int) bool { return hasil[a].Jadwal.Mulai.Before(hasil[b].Jadwal.Mulai) })
	return hasil, nil
}

// perluTindakan: ada tindakan selain ubah/batalkan, atau izin REVISI milik pemohon.
func perluTindakan(t Tampil) bool {
	for _, a := range t.Tindakan {
		switch a {
		case domain.AksiPutuskan, domain.AksiMulai, domain.AksiSelesaikan, domain.AksiCentangPra, domain.AksiCentangPasca:
			return true
		case domain.AksiAjukan:
			if t.Status == domain.StatusRevisi {
				return true
			}
		}
	}
	return false
}

// Ambil mengembalikan satu izin.
func (s *Service) Ambil(u *domain.Pengguna, id string) (Tampil, error) {
	i, err := s.db.Ambil(id)
	if err != nil {
		return Tampil{}, err
	}
	semua, err := s.db.Daftar()
	if err != nil {
		return Tampil{}, err
	}
	return s.tampilkan(i, semua, u), nil
}

// Kalender mengembalikan izin (selain batal) yang jadwalnya menyentuh rentang.
func (s *Service) Kalender(u *domain.Pengguna, r domain.Rentang) ([]Tampil, error) {
	if !r.Selesai.After(r.Mulai) || r.Durasi() > 62*24*time.Hour {
		return nil, fmt.Errorf("%w: rentang kalender harus 1 sampai 62 hari", domain.ErrValidasi)
	}
	semua, err := s.db.Daftar()
	if err != nil {
		return nil, err
	}
	hasil := []Tampil{}
	for _, i := range semua {
		if i.Status != domain.StatusDibatalkan && i.Jadwal.Bertumpang(r) {
			hasil = append(hasil, s.tampilkan(i, semua, u))
		}
	}
	sort.SliceStable(hasil, func(a, b int) bool { return hasil[a].Jadwal.Mulai.Before(hasil[b].Jadwal.Mulai) })
	return hasil, nil
}

// HasilCek adalah jawaban pemeriksaan jadwal untuk form (sebelum disimpan).
type HasilCek struct {
	Galat              []string                `json:"galat"`
	Dampak             domain.Dampak           `json:"dampak"`
	Jenjang            []domain.Peran          `json:"jenjang"`
	Bentrok            []domain.RingkasBentrok `json:"bentrok"`    // dengan izin terkunci: akan ditolak
	Peringatan         []domain.RingkasBentrok `json:"peringatan"` // dengan izin yang baru diajukan
	PemberitahuanCukup bool                    `json:"pemberitahuan_cukup"`
}

// CekJadwal memeriksa masukan form tanpa menyimpan apa pun.
// kecualiID diisi saat mengubah izin yang sudah ada (agar tidak bentrok dengan dirinya).
func (s *Service) CekJadwal(in domain.IzinMasukan, kecualiID string) (HasilCek, error) {
	h := HasilCek{Galat: []string{}, Jenjang: []domain.Peran{}, Bentrok: []domain.RingkasBentrok{}, Peringatan: []domain.RingkasBentrok{}}
	gardu, err := in.Validasi(s.master)
	if err != nil {
		h.Galat = append(h.Galat, err.Error())
	}
	h.Dampak = domain.HitungDampak(gardu, in.Rentang())
	h.Jenjang = domain.JenjangPersetujuan(h.Dampak, in.Rentang())
	h.PemberitahuanCukup = in.Mulai.Sub(s.sekarang()) >= domain.PemberitahuanMinimum

	semua, err := s.db.Daftar()
	if err != nil {
		return h, err
	}
	for _, b := range cariTumpang(kecualiID, in.PenyulangID, in.Rentang(), semua, false) {
		if b.Status.MengunciJadwal() {
			h.Bentrok = append(h.Bentrok, b)
		} else {
			h.Peringatan = append(h.Peringatan, b)
		}
	}
	return h, nil
}

// ---------------------------------------------------------------------------
// TULIS
// ---------------------------------------------------------------------------

// ubahIzin adalah pola umum: kunci, ambil, jalankan fungsi perubahan, simpan.
// Parameter ubah bertipe FUNGSI. Dengan cara ini setiap tindakan (ajukan,
// putuskan, mulai, ...) cukup menulis bagian yang berbeda saja.
func (s *Service) ubahIzin(u domain.Pengguna, id string, ubah func(i *domain.Izin, semua []domain.Izin, now time.Time) error) (Tampil, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	i, err := s.db.Ambil(id)
	if err != nil {
		return Tampil{}, err
	}
	semua, err := s.db.Daftar()
	if err != nil {
		return Tampil{}, err
	}
	now := s.sekarang()
	if err := ubah(&i, semua, now); err != nil {
		return Tampil{}, err
	}
	if err := s.db.Simpan(i); err != nil {
		return Tampil{}, err
	}
	s.log.Info("izin diperbarui", "id", i.ID, "status", i.Status, "oleh", u.ID)

	// Perbarui daftar "semua" dengan versi terbaru izin ini untuk tampilan.
	idx := slices.IndexFunc(semua, func(x domain.Izin) bool { return x.ID == i.ID })
	semua[idx] = i
	return s.tampilkan(i, semua, &u), nil
}

// BuatIzin membuat izin baru berstatus DRAF.
func (s *Service) BuatIzin(u domain.Pengguna, in domain.IzinMasukan) (Tampil, error) {
	if u.Peran != domain.PeranPemohon {
		return Tampil{}, fmt.Errorf("%w: hanya PEMOHON yang bisa membuat izin", domain.ErrTidakBerwenang)
	}
	gardu, err := in.Validasi(s.master)
	if err != nil {
		return Tampil{}, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	now := s.sekarang()
	awalan := "IZN-" + now.In(s.zona).Format("200601") // contoh: IZN-202611
	n, err := s.db.NomorBerikutnya(awalan)
	if err != nil {
		return Tampil{}, err
	}
	i := domain.Izin{
		ID: fmt.Sprintf("%s-%04d", awalan, n), Status: domain.StatusDraf,
		PemohonID: u.ID, DibuatPada: now,
		Persetujuan: []domain.Persetujuan{}, Checklist: []domain.ButirChecklist{},
	}
	i.TerapkanMasukan(in, gardu)
	i.CatatBuat(now, u)
	if err := s.db.Simpan(i); err != nil {
		return Tampil{}, err
	}
	s.log.Info("izin dibuat", "id", i.ID, "penyulang", i.PenyulangID, "pelanggan", i.Dampak.Pelanggan)
	semua, _ := s.db.Daftar()
	return s.tampilkan(i, semua, &u), nil
}

// UbahIzin memperbarui isi izin DRAF atau REVISI.
func (s *Service) UbahIzin(u domain.Pengguna, id string, in domain.IzinMasukan) (Tampil, error) {
	gardu, err := in.Validasi(s.master)
	if err != nil {
		return Tampil{}, err
	}
	return s.ubahIzin(u, id, func(i *domain.Izin, _ []domain.Izin, now time.Time) error {
		if err := i.BisaDiubah(u); err != nil {
			return err
		}
		i.TerapkanMasukan(in, gardu)
		i.CatatUbah(now, u)
		return nil
	})
}

// Ajukan mengirim izin ke persetujuan. Ditolak bila bentrok dengan izin
// yang sudah DISETUJUI atau BERLANGSUNG di penyulang yang sama.
func (s *Service) Ajukan(u domain.Pengguna, id string) (Tampil, error) {
	return s.ubahIzin(u, id, func(i *domain.Izin, semua []domain.Izin, now time.Time) error {
		if b := cariTumpang(i.ID, i.PenyulangID, i.Jadwal, semua, true); len(b) > 0 {
			return &domain.GalatBentrok{Bentrok: b}
		}
		return i.Ajukan(u, now)
	})
}

// Putuskan mencatat keputusan penyetuju. Pada jenjang TERAKHIR, bentrok
// diperiksa sekali lagi karena mungkin ada izin lain yang disetujui lebih
// dulu sejak izin ini diajukan.
func (s *Service) Putuskan(u domain.Pengguna, id string, k domain.Keputusan, catatan string) (Tampil, error) {
	return s.ubahIzin(u, id, func(i *domain.Izin, semua []domain.Izin, now time.Time) error {
		if k == domain.KeputusanSetuju && i.Status == domain.StatusDiajukan {
			if giliran, _ := i.JenjangBerikutnya(); giliran == u.Peran && giliran == i.JenjangDibutuhkan[len(i.JenjangDibutuhkan)-1] {
				if b := cariTumpang(i.ID, i.PenyulangID, i.Jadwal, semua, true); len(b) > 0 {
					return &domain.GalatBentrok{Bentrok: b}
				}
			}
		}
		return i.Putuskan(u, k, catatan, now)
	})
}

// Centang mengubah satu butir checklist K3.
func (s *Service) Centang(u domain.Pengguna, id, kode string, nilai bool) (Tampil, error) {
	return s.ubahIzin(u, id, func(i *domain.Izin, _ []domain.Izin, now time.Time) error {
		return i.Centang(u, kode, nilai, now)
	})
}

// Mulai menandai pekerjaan dimulai.
func (s *Service) Mulai(u domain.Pengguna, id string) (Tampil, error) {
	return s.ubahIzin(u, id, func(i *domain.Izin, _ []domain.Izin, now time.Time) error {
		return i.Mulai(u, now)
	})
}

// Selesaikan menandai jaringan dinormalkan.
func (s *Service) Selesaikan(u domain.Pengguna, id string) (Tampil, error) {
	return s.ubahIzin(u, id, func(i *domain.Izin, _ []domain.Izin, now time.Time) error {
		return i.Selesaikan(u, now)
	})
}

// Batalkan membatalkan izin.
func (s *Service) Batalkan(u domain.Pengguna, id, alasan string) (Tampil, error) {
	return s.ubahIzin(u, id, func(i *domain.Izin, _ []domain.Izin, now time.Time) error {
		return i.Batalkan(u, alasan, now)
	})
}

// IsiDataDemo mengganti seluruh izin dengan data demo fiktif.
func (s *Service) IsiDataDemo() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	izin, nomor := seed.Izin(s.master, s.sekarang(), s.zona)
	if err := s.db.Reset(izin, nomor); err != nil {
		return err
	}
	s.log.Info("data demo dimuat", "izin", len(izin))
	return nil
}
