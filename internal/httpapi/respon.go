package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/muhamadivan1/izin-kerja/internal/auth"
	"github.com/muhamadivan1/izin-kerja/internal/domain"
)

const batasBody = 64 << 10 // 64 KB

func tulisJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

// galatAPI adalah isi respons error. Detail bersifat opsional, misalnya
// daftar izin yang bentrok.
type galatAPI struct {
	Kode   string `json:"kode"`
	Pesan  string `json:"pesan"`
	Detail any    `json:"detail,omitempty"`
}

func tulisGalat(w http.ResponseWriter, status int, kode, pesan string) {
	tulisJSON(w, status, map[string]galatAPI{"error": {Kode: kode, Pesan: pesan}})
}

// petakanGalat mengubah error dari service menjadi respons HTTP.
func (s *Server) petakanGalat(w http.ResponseWriter, r *http.Request, err error) {
	// errors.As untuk custom error type: GalatBentrok membawa data.
	var bentrok *domain.GalatBentrok
	if errors.As(err, &bentrok) {
		tulisJSON(w, http.StatusConflict, map[string]galatAPI{"error": {
			Kode: "JADWAL_BENTROK", Pesan: err.Error(), Detail: bentrok.Bentrok,
		}})
		return
	}
	// errors.Is untuk sentinel error.
	switch {
	case errors.Is(err, domain.ErrTidakDitemukan):
		tulisGalat(w, http.StatusNotFound, "TIDAK_DITEMUKAN", err.Error())
	case errors.Is(err, domain.ErrValidasi):
		tulisGalat(w, http.StatusUnprocessableEntity, "VALIDASI", err.Error())
	case errors.Is(err, domain.ErrTransisiTidakValid):
		tulisGalat(w, http.StatusConflict, "TRANSISI_TIDAK_VALID", err.Error())
	case errors.Is(err, domain.ErrChecklistBelum):
		tulisGalat(w, http.StatusConflict, "CHECKLIST_BELUM_LENGKAP", err.Error())
	case errors.Is(err, domain.ErrTidakBerwenang):
		tulisGalat(w, http.StatusForbidden, "TIDAK_BERWENANG", err.Error())
	case errors.Is(err, auth.ErrTokenKedaluwarsa), errors.Is(err, auth.ErrTokenTidakValid):
		tulisGalat(w, http.StatusUnauthorized, "TOKEN_TIDAK_VALID", err.Error())
	default:
		s.log.Error("galat internal", "metode", r.Method, "path", r.URL.Path, "err", err)
		tulisGalat(w, http.StatusInternalServerError, "INTERNAL", "terjadi kesalahan pada server")
	}
}

// bacaJSON membaca body ke tujuan. false = gagal, respons sudah ditulis.
func bacaJSON(w http.ResponseWriter, r *http.Request, tujuan any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, batasBody)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(tujuan); err != nil {
		var besar *http.MaxBytesError
		switch {
		case errors.As(err, &besar):
			tulisGalat(w, http.StatusRequestEntityTooLarge, "BODY_TERLALU_BESAR", fmt.Sprintf("maksimal %d byte", besar.Limit))
		case errors.Is(err, io.EOF):
			tulisGalat(w, http.StatusBadRequest, "JSON_TIDAK_VALID", "body request kosong")
		default:
			tulisGalat(w, http.StatusBadRequest, "JSON_TIDAK_VALID", err.Error())
		}
		return false
	}
	if dec.More() {
		tulisGalat(w, http.StatusBadRequest, "JSON_TIDAK_VALID", "body harus berisi satu objek JSON")
		return false
	}
	return true
}
