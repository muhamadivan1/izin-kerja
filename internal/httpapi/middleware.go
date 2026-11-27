package httpapi

import (
	"context"
	"net/http"
	"runtime/debug"
	"strings"
	"time"

	"github.com/muhamadivan1/izin-kerja/internal/domain"
)

// CATATAN BELAJAR GO: CONTEXT VALUE
// Middleware autentikasi memeriksa token, lalu MENITIPKAN data pengguna ke
// context request dengan context.WithValue. Handler mengambilnya kembali
// dengan r.Context().Value(kunci).
//
// Kunci context sebaiknya bertipe khusus yang tidak diekspor (seperti
// kunciPengguna di bawah) agar tidak bisa bentrok dengan kunci dari paket lain.
type kunciPengguna struct{}

// penggunaDari mengambil pengguna yang sudah masuk. nil bila belum masuk.
func penggunaDari(r *http.Request) *domain.Pengguna {
	// Type assertion "x.(T)" dengan dua nilai tidak akan panic bila tipenya
	// tidak cocok, ok saja yang bernilai false.
	u, ok := r.Context().Value(kunciPengguna{}).(domain.Pengguna)
	if !ok {
		return nil
	}
	return &u
}

// kenali membaca header "Authorization: Bearer <token>".
//   - tanpa header      : lanjut sebagai pengunjung (hanya bisa membaca)
//   - token valid       : pengguna dititipkan ke context
//   - token tidak valid : langsung 401
func (s *Server) kenali(berikut http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := r.Header.Get("Authorization")
		if h == "" {
			berikut.ServeHTTP(w, r)
			return
		}
		token, ada := strings.CutPrefix(h, "Bearer ")
		if !ada {
			tulisGalat(w, http.StatusUnauthorized, "TOKEN_TIDAK_VALID", "format header: Authorization: Bearer <token>")
			return
		}
		id, err := s.penanda.Periksa(token)
		if err != nil {
			s.petakanGalat(w, r, err)
			return
		}
		u, err := s.svc.Pengguna(id)
		if err != nil {
			tulisGalat(w, http.StatusUnauthorized, "TOKEN_TIDAK_VALID", "pengguna pada token tidak ada")
			return
		}
		ctx := context.WithValue(r.Context(), kunciPengguna{}, u)
		berikut.ServeHTTP(w, r.WithContext(ctx))
	})
}

// wajibMasuk dipakai handler yang mengubah data.
func wajibMasuk(w http.ResponseWriter, r *http.Request) (domain.Pengguna, bool) {
	u := penggunaDari(r)
	if u == nil {
		tulisGalat(w, http.StatusUnauthorized, "BELUM_MASUK", "silakan masuk terlebih dahulu")
		return domain.Pengguna{}, false
	}
	return *u, true
}

type perekamStatus struct {
	http.ResponseWriter
	status int
}

func (p *perekamStatus) WriteHeader(k int)           { p.status = k; p.ResponseWriter.WriteHeader(k) }
func (p *perekamStatus) Unwrap() http.ResponseWriter { return p.ResponseWriter }

func (s *Server) catat(berikut http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mulai := time.Now()
		p := &perekamStatus{ResponseWriter: w, status: http.StatusOK}
		berikut.ServeHTTP(p, r)
		if strings.HasPrefix(r.URL.Path, "/api/") {
			s.log.Info("http", "metode", r.Method, "path", r.URL.Path, "status", p.status,
				"durasi", time.Since(mulai).Round(time.Microsecond))
		}
	})
}

func (s *Server) pulihkan(berikut http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				s.log.Error("panic", "nilai", v, "stack", string(debug.Stack()))
				tulisGalat(w, http.StatusInternalServerError, "INTERNAL", "terjadi kesalahan pada server")
			}
		}()
		berikut.ServeHTTP(w, r)
	})
}

// cors mengizinkan frontend di domain lain (GitHub Pages) memanggil API.
// CORSOrigin boleh berisi beberapa origin dipisah koma.
func (s *Server) cors(berikut http.Handler) http.Handler {
	izin := map[string]bool{}
	for _, o := range strings.Split(s.cfg.CORSOrigin, ",") {
		if o = strings.TrimSpace(o); o != "" {
			izin[o] = true
		}
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asal := r.Header.Get("Origin")
		if asal != "" && (izin[asal] || izin["*"]) {
			h := w.Header()
			h.Set("Access-Control-Allow-Origin", asal)
			h.Set("Access-Control-Allow-Methods", "GET, POST, PUT, OPTIONS")
			h.Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			h.Set("Access-Control-Max-Age", "600")
			h.Add("Vary", "Origin")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
		}
		berikut.ServeHTTP(w, r)
	})
}
