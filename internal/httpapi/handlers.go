package httpapi

import (
	"crypto/subtle"
	"net/http"
	"time"

	"github.com/muhamadivan1/izin-kerja/internal/domain"
	"github.com/muhamadivan1/izin-kerja/internal/service"
)

func (s *Server) kesehatan(w http.ResponseWriter, r *http.Request) {
	tulisJSON(w, http.StatusOK, map[string]any{"status": "ok", "versi": s.cfg.Versi, "waktu": time.Now().UTC()})
}

// info berisi aturan bisnis yang ditampilkan UI, supaya angka di UI selalu
// sama dengan yang dipakai backend.
func (s *Server) info(w http.ResponseWriter, r *http.Request) {
	tulisJSON(w, http.StatusOK, map[string]any{
		"nama":      "Izin Kerja & Pemadaman Terencana",
		"versi":     s.cfg.Versi,
		"mode_demo": s.cfg.ModeDemo,
		"jenis":     domain.SemuaJenis,
		"aturan": map[string]any{
			"durasi_minimum_menit":      domain.DurasiMinimum.Minutes(),
			"durasi_maksimum_jam":       domain.DurasiMaksimum.Hours(),
			"pemberitahuan_minimum_jam": domain.PemberitahuanMinimum.Hours(),
			"mulai_lebih_awal_menit":    domain.MulaiLebihAwal.Minutes(),
			"ambang_pelanggan_manajer":  domain.AmbangPelangganManajer,
			"ambang_durasi_manajer_jam": domain.AmbangDurasiManajer.Hours(),
		},
		"catatan": "Data fiktif. Aturan dan ambang adalah asumsi demo, bukan ketentuan resmi.",
	})
}

func (s *Server) dataMaster(w http.ResponseWriter, r *http.Request) {
	m := s.svc.Master()
	tulisJSON(w, http.StatusOK, map[string]any{"penyulang": m.Penyulang, "gardu": m.Gardu})
}

func (s *Server) penggunaDemo(w http.ResponseWriter, r *http.Request) {
	if !s.cfg.ModeDemo {
		tulisGalat(w, http.StatusNotFound, "DEMO_NONAKTIF", "daftar pengguna demo tidak tersedia")
		return
	}
	tulisJSON(w, http.StatusOK, map[string]any{"data": s.svc.Master().Pengguna})
}

// masuk menerima {"pengguna_id": "...", "sandi": "..."} dan mengembalikan token.
func (s *Server) masuk(w http.ResponseWriter, r *http.Request) {
	var in struct {
		PenggunaID string `json:"pengguna_id"`
		Sandi      string `json:"sandi"`
	}
	if !bacaJSON(w, r, &in) {
		return
	}
	u, err := s.svc.Pengguna(in.PenggunaID)
	sandiBenar := subtle.ConstantTimeCompare([]byte(in.Sandi), []byte(s.cfg.SandiDemo)) == 1
	// Pesan sengaja sama untuk "pengguna tidak ada" dan "sandi salah",
	// agar penyerang tidak bisa menebak ID mana yang terdaftar.
	if err != nil || !sandiBenar || s.cfg.SandiDemo == "" {
		tulisGalat(w, http.StatusUnauthorized, "GAGAL_MASUK", "ID pengguna atau sandi salah")
		return
	}
	token, exp := s.penanda.Terbitkan(u.ID)
	tulisJSON(w, http.StatusOK, map[string]any{"token": token, "kedaluwarsa": exp, "pengguna": u})
}

func (s *Server) saya(w http.ResponseWriter, r *http.Request) {
	u, ok := wajibMasuk(w, r)
	if !ok {
		return
	}
	tulisJSON(w, http.StatusOK, u)
}

func (s *Server) ringkasan(w http.ResponseWriter, r *http.Request) {
	hasil, err := s.svc.Ringkasan(penggunaDari(r))
	if err != nil {
		s.petakanGalat(w, r, err)
		return
	}
	tulisJSON(w, http.StatusOK, hasil)
}

// kalender menerima ?dari=2026-11-23&sampai=2026-11-30 (tanggal WIB, sampai = eksklusif).
func (s *Server) kalender(w http.ResponseWriter, r *http.Request) {
	wib := time.FixedZone("WIB", 7*3600)
	q := r.URL.Query()
	dari, err1 := time.ParseInLocation("2006-01-02", q.Get("dari"), wib)
	sampai, err2 := time.ParseInLocation("2006-01-02", q.Get("sampai"), wib)
	if err1 != nil || err2 != nil {
		tulisGalat(w, http.StatusBadRequest, "QUERY_TIDAK_VALID", "dari dan sampai wajib berformat YYYY-MM-DD")
		return
	}
	hasil, err := s.svc.Kalender(penggunaDari(r), domain.Rentang{Mulai: dari, Selesai: sampai})
	if err != nil {
		s.petakanGalat(w, r, err)
		return
	}
	tulisJSON(w, http.StatusOK, map[string]any{"data": hasil, "jumlah": len(hasil)})
}

// daftarIzin: ?status=DIAJUKAN&penyulang=PYL-01&perlu_saya=true
func (s *Server) daftarIzin(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := service.Filter{
		Status:      domain.Status(q.Get("status")),
		PenyulangID: q.Get("penyulang"),
		PerluSaya:   q.Get("perlu_saya") == "true",
	}
	if f.Status != "" && !f.Status.Valid() {
		tulisGalat(w, http.StatusBadRequest, "QUERY_TIDAK_VALID", "status tidak dikenal")
		return
	}
	u := penggunaDari(r)
	if f.PerluSaya && u == nil {
		tulisGalat(w, http.StatusUnauthorized, "BELUM_MASUK", "perlu_saya membutuhkan login")
		return
	}
	hasil, err := s.svc.Daftar(u, f)
	if err != nil {
		s.petakanGalat(w, r, err)
		return
	}
	tulisJSON(w, http.StatusOK, map[string]any{"data": hasil, "jumlah": len(hasil)})
}

func (s *Server) buatIzin(w http.ResponseWriter, r *http.Request) {
	u, ok := wajibMasuk(w, r)
	if !ok {
		return
	}
	var in domain.IzinMasukan
	if !bacaJSON(w, r, &in) {
		return
	}
	hasil, err := s.svc.BuatIzin(u, in)
	if err != nil {
		s.petakanGalat(w, r, err)
		return
	}
	w.Header().Set("Location", "/api/v1/izin/"+hasil.ID)
	tulisJSON(w, http.StatusCreated, hasil)
}

// cekJadwal menerima masukan form ditambah "kecuali_id" opsional.
func (s *Server) cekJadwal(w http.ResponseWriter, r *http.Request) {
	var in struct {
		domain.IzinMasukan        // embedding: semua field form ikut terbaca dari JSON
		KecualiID          string `json:"kecuali_id"`
	}
	if !bacaJSON(w, r, &in) {
		return
	}
	hasil, err := s.svc.CekJadwal(in.IzinMasukan, in.KecualiID)
	if err != nil {
		s.petakanGalat(w, r, err)
		return
	}
	tulisJSON(w, http.StatusOK, hasil)
}

func (s *Server) ambilIzin(w http.ResponseWriter, r *http.Request) {
	hasil, err := s.svc.Ambil(penggunaDari(r), r.PathValue("id"))
	if err != nil {
		s.petakanGalat(w, r, err)
		return
	}
	tulisJSON(w, http.StatusOK, hasil)
}

func (s *Server) ubahIzin(w http.ResponseWriter, r *http.Request) {
	u, ok := wajibMasuk(w, r)
	if !ok {
		return
	}
	var in domain.IzinMasukan
	if !bacaJSON(w, r, &in) {
		return
	}
	s.balas(w, r)(s.svc.UbahIzin(u, r.PathValue("id"), in))
}

// balas adalah fungsi bantu yang mengembalikan FUNGSI. Dipakai seperti:
//
//	s.balas(w, r)(s.svc.Ajukan(u, id))
//
// Go mengizinkan hasil fungsi dengan banyak nilai (Tampil, error) langsung
// dijadikan argumen fungsi lain yang menerima parameter dengan tipe sama.
func (s *Server) balas(w http.ResponseWriter, r *http.Request) func(service.Tampil, error) {
	return func(hasil service.Tampil, err error) {
		if err != nil {
			s.petakanGalat(w, r, err)
			return
		}
		tulisJSON(w, http.StatusOK, hasil)
	}
}

func (s *Server) ajukan(w http.ResponseWriter, r *http.Request) {
	if u, ok := wajibMasuk(w, r); ok {
		s.balas(w, r)(s.svc.Ajukan(u, r.PathValue("id")))
	}
}

func (s *Server) putuskan(w http.ResponseWriter, r *http.Request) {
	u, ok := wajibMasuk(w, r)
	if !ok {
		return
	}
	var in struct {
		Keputusan domain.Keputusan `json:"keputusan"`
		Catatan   string           `json:"catatan"`
	}
	if !bacaJSON(w, r, &in) {
		return
	}
	s.balas(w, r)(s.svc.Putuskan(u, r.PathValue("id"), in.Keputusan, in.Catatan))
}

func (s *Server) centang(w http.ResponseWriter, r *http.Request) {
	u, ok := wajibMasuk(w, r)
	if !ok {
		return
	}
	var in struct {
		Kode       string `json:"kode"`
		Tercentang bool   `json:"tercentang"`
	}
	if !bacaJSON(w, r, &in) {
		return
	}
	s.balas(w, r)(s.svc.Centang(u, r.PathValue("id"), in.Kode, in.Tercentang))
}

func (s *Server) mulai(w http.ResponseWriter, r *http.Request) {
	if u, ok := wajibMasuk(w, r); ok {
		s.balas(w, r)(s.svc.Mulai(u, r.PathValue("id")))
	}
}

func (s *Server) selesaikan(w http.ResponseWriter, r *http.Request) {
	if u, ok := wajibMasuk(w, r); ok {
		s.balas(w, r)(s.svc.Selesaikan(u, r.PathValue("id")))
	}
}

func (s *Server) batalkan(w http.ResponseWriter, r *http.Request) {
	u, ok := wajibMasuk(w, r)
	if !ok {
		return
	}
	var in struct {
		Alasan string `json:"alasan"`
	}
	if !bacaJSON(w, r, &in) {
		return
	}
	s.balas(w, r)(s.svc.Batalkan(u, r.PathValue("id"), in.Alasan))
}

func (s *Server) pemberitahuan(w http.ResponseWriter, r *http.Request) {
	teks, err := s.svc.Pemberitahuan(r.PathValue("id"))
	if err != nil {
		s.petakanGalat(w, r, err)
		return
	}
	tulisJSON(w, http.StatusOK, map[string]string{"teks": teks})
}

func (s *Server) resetDemo(w http.ResponseWriter, r *http.Request) {
	if !s.cfg.ModeDemo {
		tulisGalat(w, http.StatusForbidden, "DEMO_NONAKTIF", "reset hanya saat DEMO_MODE=true")
		return
	}
	if err := s.svc.IsiDataDemo(); err != nil {
		s.petakanGalat(w, r, err)
		return
	}
	tulisJSON(w, http.StatusOK, map[string]string{"pesan": "data demo dimuat ulang"})
}
