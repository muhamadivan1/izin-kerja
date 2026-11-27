// Package httpapi adalah lapisan REST API.
package httpapi

import (
	"io/fs"
	"log/slog"
	"net/http"

	"github.com/muhamadivan1/izin-kerja/internal/auth"
	"github.com/muhamadivan1/izin-kerja/internal/service"
)

// Konfigurasi lapisan HTTP.
type Konfigurasi struct {
	Versi      string
	ModeDemo   bool   // daftar pengguna demo dan reset data aktif
	SandiDemo  string // sandi untuk semua akun demo
	CORSOrigin string // contoh: https://muhamadivan1.github.io
	Frontend   fs.FS  // hasil build React (opsional), disajikan di "/"
}

// Server menyatukan service, penanda token, dan konfigurasi.
type Server struct {
	svc     *service.Service
	penanda *auth.Penanda
	cfg     Konfigurasi
	log     *slog.Logger
}

// Baru membuat Server.
func Baru(svc *service.Service, penanda *auth.Penanda, cfg Konfigurasi, log *slog.Logger) *Server {
	return &Server{svc: svc, penanda: penanda, cfg: cfg, log: log}
}

// Handler mengembalikan semua rute beserta middleware.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", s.kesehatan)

	// Referensi dan autentikasi.
	mux.HandleFunc("GET /api/v1/info", s.info)
	mux.HandleFunc("GET /api/v1/master", s.dataMaster)
	mux.HandleFunc("GET /api/v1/pengguna-demo", s.penggunaDemo)
	mux.HandleFunc("POST /api/v1/masuk", s.masuk)
	mux.HandleFunc("GET /api/v1/saya", s.saya)

	// Dasbor dan kalender.
	mux.HandleFunc("GET /api/v1/ringkasan", s.ringkasan)
	mux.HandleFunc("GET /api/v1/kalender", s.kalender)

	// Izin.
	mux.HandleFunc("GET /api/v1/izin", s.daftarIzin)
	mux.HandleFunc("POST /api/v1/izin", s.buatIzin)
	mux.HandleFunc("POST /api/v1/izin/cek", s.cekJadwal)
	mux.HandleFunc("GET /api/v1/izin/{id}", s.ambilIzin)
	mux.HandleFunc("PUT /api/v1/izin/{id}", s.ubahIzin)
	mux.HandleFunc("POST /api/v1/izin/{id}/ajukan", s.ajukan)
	mux.HandleFunc("POST /api/v1/izin/{id}/putuskan", s.putuskan)
	mux.HandleFunc("POST /api/v1/izin/{id}/checklist", s.centang)
	mux.HandleFunc("POST /api/v1/izin/{id}/mulai", s.mulai)
	mux.HandleFunc("POST /api/v1/izin/{id}/selesaikan", s.selesaikan)
	mux.HandleFunc("POST /api/v1/izin/{id}/batalkan", s.batalkan)
	mux.HandleFunc("GET /api/v1/izin/{id}/pemberitahuan", s.pemberitahuan)

	mux.HandleFunc("POST /api/v1/demo/reset", s.resetDemo)

	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		tulisGalat(w, http.StatusNotFound, "RUTE_TIDAK_ADA", "rute "+r.Method+" "+r.URL.Path+" tidak ada")
	})
	if s.cfg.Frontend != nil {
		mux.Handle("/", http.FileServerFS(s.cfg.Frontend))
	}

	// Urutan dari luar ke dalam: pulihkan → catat → cors → kenali → mux
	var h http.Handler = mux
	h = s.kenali(h)
	h = s.cors(h)
	h = s.catat(h)
	h = s.pulihkan(h)
	return h
}
