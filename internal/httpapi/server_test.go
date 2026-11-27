package httpapi

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/muhamadivan1/izin-kerja/internal/auth"
	"github.com/muhamadivan1/izin-kerja/internal/seed"
	"github.com/muhamadivan1/izin-kerja/internal/service"
	"github.com/muhamadivan1/izin-kerja/internal/store"
)

var acuan = time.Date(2026, 11, 26, 1, 0, 0, 0, time.UTC) // Kamis 08.00 WIB

func siapkan(t *testing.T, cfg Konfigurasi) http.Handler {
	t.Helper()
	db, _, _ := store.BaruMemori("")
	jam := func() time.Time { return acuan }
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	svc := service.Baru(db, seed.Master(), service.Opsi{Jam: jam, Log: log})
	if err := svc.IsiDataDemo(); err != nil {
		t.Fatal(err)
	}
	if cfg.SandiDemo == "" {
		cfg.SandiDemo = "demo"
	}
	return Baru(svc, auth.Baru("rahasia-uji", time.Hour, jam), cfg, log).Handler()
}

// kirim membuat request. token boleh kosong.
func kirim(t *testing.T, h http.Handler, metode, path, token, body string) (int, map[string]any) {
	t.Helper()
	var rd io.Reader
	if body != "" {
		rd = strings.NewReader(body)
	}
	req := httptest.NewRequest(metode, path, rd)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var hasil map[string]any
	if strings.HasPrefix(rec.Header().Get("Content-Type"), "application/json") {
		if err := json.Unmarshal(rec.Body.Bytes(), &hasil); err != nil {
			t.Fatalf("bukan JSON: %s", rec.Body.String())
		}
	}
	return rec.Code, hasil
}

func masuk(t *testing.T, h http.Handler, id string) string {
	t.Helper()
	kode, res := kirim(t, h, "POST", "/api/v1/masuk", "", `{"pengguna_id":"`+id+`","sandi":"demo"}`)
	if kode != 200 {
		t.Fatalf("masuk %s: %d %v", id, kode, res)
	}
	return res["token"].(string)
}

func kodeGalat(h map[string]any) string {
	e, _ := h["error"].(map[string]any)
	k, _ := e["kode"].(string)
	return k
}

const izinBaru = `{"judul":"Uji lewat HTTP","jenis":"PEMELIHARAAN_RUTIN","pelaksana":"Regu Uji",
 "penyulang_id":"PYL-03","gardu_id":["GD-03A"],"mulai":"2026-12-02T02:00:00Z","selesai":"2026-12-02T04:00:00Z"}`

func TestAlurLengkapLewatHTTP(t *testing.T) {
	h := siapkan(t, Konfigurasi{ModeDemo: true})
	rina, dimas, sari, agus := masuk(t, h, "U-RINA"), masuk(t, h, "U-DIMAS"), masuk(t, h, "U-SARI"), masuk(t, h, "U-AGUS")

	kode, iz := kirim(t, h, "POST", "/api/v1/izin", rina, izinBaru)
	if kode != 201 {
		t.Fatalf("buat: %d %v", kode, iz)
	}
	id := iz["id"].(string)
	base := "/api/v1/izin/" + id

	if kode, res := kirim(t, h, "POST", base+"/ajukan", rina, ""); kode != 200 || res["status"] != "DIAJUKAN" {
		t.Fatalf("ajukan: %d %v", kode, res)
	}
	if kode, res := kirim(t, h, "POST", base+"/putuskan", sari, `{"keputusan":"SETUJU"}`); kode != 403 || kodeGalat(res) != "TIDAK_BERWENANG" {
		t.Errorf("K3 mendahului: %d %v", kode, res)
	}
	kirim(t, h, "POST", base+"/putuskan", dimas, `{"keputusan":"SETUJU"}`)
	if kode, res := kirim(t, h, "POST", base+"/putuskan", sari, `{"keputusan":"SETUJU","catatan":"JSA lengkap"}`); kode != 200 || res["status"] != "DISETUJUI" {
		t.Fatalf("K3 setuju: %d %v", kode, res)
	}
	// Izin ini dijadwalkan 6 hari lagi: terlalu awal untuk dimulai.
	if kode, res := kirim(t, h, "POST", base+"/mulai", agus, ""); kode != 422 || kodeGalat(res) != "VALIDASI" {
		t.Errorf("mulai terlalu awal: %d %v", kode, res)
	}
	// Izin demo nomor 3 mulai 30 menit lagi tetapi checklist PRA kurang 2 butir.
	if kode, res := kirim(t, h, "POST", "/api/v1/izin/IZN-202611-0003/mulai", agus, ""); kode != 409 || kodeGalat(res) != "CHECKLIST_BELUM_LENGKAP" {
		t.Errorf("mulai tanpa checklist: %d %v", kode, res)
	}
	kode, teks := kirim(t, h, "GET", base+"/pemberitahuan", "", "")
	if kode != 200 || !strings.Contains(teks["teks"].(string), "Rabu, 2 Desember 2026 pukul 09.00 sampai 11.00 WIB") {
		t.Errorf("pemberitahuan: %d %v", kode, teks)
	}
	kode, res := kirim(t, h, "POST", base+"/checklist", agus, `{"kode":"PRA-1","tercentang":true}`)
	if kode != 200 {
		t.Fatalf("checklist: %d %v", kode, res)
	}
	tindakan := res["tindakan"].([]any)
	if len(tindakan) != 2 || tindakan[0] != "centang_pra" || tindakan[1] != "mulai" {
		t.Errorf("tindakan pengawas: %v", tindakan)
	}
}

func TestOtentikasi(t *testing.T) {
	h := siapkan(t, Konfigurasi{ModeDemo: true})
	kasus := []struct {
		nama, metode, path, token, body string
		status                          int
		kode                            string
	}{
		{"buat tanpa masuk", "POST", "/api/v1/izin", "", izinBaru, 401, "BELUM_MASUK"},
		{"token palsu", "GET", "/api/v1/izin", "abc.def", "", 401, "TOKEN_TIDAK_VALID"},
		{"saya tanpa masuk", "GET", "/api/v1/saya", "", "", 401, "BELUM_MASUK"},
		{"perlu_saya tanpa masuk", "GET", "/api/v1/izin?perlu_saya=true", "", "", 401, "BELUM_MASUK"},
		{"sandi salah", "POST", "/api/v1/masuk", "", `{"pengguna_id":"U-RINA","sandi":"salah"}`, 401, "GAGAL_MASUK"},
		{"pengguna tidak ada", "POST", "/api/v1/masuk", "", `{"pengguna_id":"U-X","sandi":"demo"}`, 401, "GAGAL_MASUK"},
	}
	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			status, res := kirim(t, h, k.metode, k.path, k.token, k.body)
			if status != k.status || kodeGalat(res) != k.kode {
				t.Errorf("didapat %d %q, seharusnya %d %q", status, kodeGalat(res), k.status, k.kode)
			}
		})
	}
	// Header tanpa "Bearer ".
	req := httptest.NewRequest("GET", "/api/v1/izin", nil)
	req.Header.Set("Authorization", "Basic xyz")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 401 {
		t.Errorf("Basic auth: %d", rec.Code)
	}

	// Membaca tetap boleh tanpa masuk.
	if status, res := kirim(t, h, "GET", "/api/v1/izin", "", ""); status != 200 || res["jumlah"].(float64) != 10 {
		t.Errorf("daftar publik: %d %v", status, res["jumlah"])
	}
	tok := masuk(t, h, "U-DIMAS")
	if status, res := kirim(t, h, "GET", "/api/v1/saya", tok, ""); status != 200 || res["peran"] != "SPV" {
		t.Errorf("saya: %d %v", status, res)
	}
}

func TestBentrokMengembalikanDetail(t *testing.T) {
	h := siapkan(t, Konfigurasi{})
	rina := masuk(t, h, "U-RINA")
	// Izin demo nomor 4 (PYL-01, hari +4 pukul 08-13) sudah DISETUJUI.
	body := `{"judul":"Uji bentrok","jenis":"PEMELIHARAAN_RUTIN","pelaksana":"Regu Uji","penyulang_id":"PYL-01",
	 "gardu_id":["GD-01A"],"mulai":"2026-11-30T03:00:00Z","selesai":"2026-11-30T05:00:00Z"}`
	_, iz := kirim(t, h, "POST", "/api/v1/izin", rina, body)
	status, res := kirim(t, h, "POST", "/api/v1/izin/"+iz["id"].(string)+"/ajukan", rina, "")
	if status != 409 || kodeGalat(res) != "JADWAL_BENTROK" {
		t.Fatalf("didapat %d %v", status, res)
	}
	detail := res["error"].(map[string]any)["detail"].([]any)
	if len(detail) != 1 || detail[0].(map[string]any)["id"] != "IZN-202611-0004" {
		t.Errorf("detail = %v", detail)
	}

	status, cek := kirim(t, h, "POST", "/api/v1/izin/cek", "", body)
	if status != 200 || len(cek["bentrok"].([]any)) != 1 {
		t.Errorf("cek: %d %v", status, cek)
	}
}

func TestKodeGalatLain(t *testing.T) {
	h := siapkan(t, Konfigurasi{})
	rina := masuk(t, h, "U-RINA")
	kasus := []struct {
		nama, metode, path, body string
		status                   int
		kode                     string
	}{
		{"tidak ada", "GET", "/api/v1/izin/IZN-X", "", 404, "TIDAK_DITEMUKAN"},
		{"json rusak", "POST", "/api/v1/izin", `{"judul":`, 400, "JSON_TIDAK_VALID"},
		{"field asing", "POST", "/api/v1/izin", `{"judull":"x"}`, 400, "JSON_TIDAK_VALID"},
		{"validasi", "POST", "/api/v1/izin", `{"judul":"x"}`, 422, "VALIDASI"},
		{"ubah izin orang lain", "PUT", "/api/v1/izin/IZN-202611-0008", izinBaru, 403, "TIDAK_BERWENANG"},
		{"ajukan yang selesai", "POST", "/api/v1/izin/IZN-202611-0001/ajukan", "", 409, "TRANSISI_TIDAK_VALID"},
		{"kalender salah", "GET", "/api/v1/kalender?dari=kemarin", "", 400, "QUERY_TIDAK_VALID"},
		{"status asing", "GET", "/api/v1/izin?status=X", "", 400, "QUERY_TIDAK_VALID"},
		{"pemberitahuan draf", "GET", "/api/v1/izin/IZN-202611-0009/pemberitahuan", "", 409, "TRANSISI_TIDAK_VALID"},
		{"reset tanpa demo", "POST", "/api/v1/demo/reset", "", 403, "DEMO_NONAKTIF"},
		{"rute asing", "GET", "/api/v1/tidak-ada", "", 404, "RUTE_TIDAK_ADA"},
	}
	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			status, res := kirim(t, h, k.metode, k.path, rina, k.body)
			if status != k.status || kodeGalat(res) != k.kode {
				t.Errorf("didapat %d %q, seharusnya %d %q (%v)", status, kodeGalat(res), k.status, k.kode, res)
			}
		})
	}
}

func TestKalenderDanRingkasan(t *testing.T) {
	h := siapkan(t, Konfigurasi{})
	status, res := kirim(t, h, "GET", "/api/v1/kalender?dari=2026-11-24&sampai=2026-12-03", "", "")
	if status != 200 || res["jumlah"].(float64) != 8 {
		t.Errorf("kalender: %d %v", status, res["jumlah"])
	}
	status, res = kirim(t, h, "GET", "/api/v1/ringkasan", masuk(t, h, "U-DIMAS"), "")
	if status != 200 || res["perlu_saya"].(float64) != 2 || res["berlangsung"].(float64) != 1 {
		t.Errorf("ringkasan: %d %v", status, res)
	}
}

func TestCORSDanFrontend(t *testing.T) {
	fe := fstest.MapFS{"index.html": {Data: []byte("<div id=root></div>")}}
	h := siapkan(t, Konfigurasi{CORSOrigin: "https://muhamadivan1.github.io", Frontend: fe})

	req := httptest.NewRequest("OPTIONS", "/api/v1/izin", nil)
	req.Header.Set("Origin", "https://muhamadivan1.github.io")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 204 || !strings.Contains(rec.Header().Get("Access-Control-Allow-Headers"), "Authorization") {
		t.Errorf("preflight: %d %v", rec.Code, rec.Header())
	}

	req = httptest.NewRequest("GET", "/api/v1/info", nil)
	req.Header.Set("Origin", "https://situs-lain.com")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Error("origin lain tidak boleh diizinkan")
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "root") {
		t.Errorf("frontend: %d", rec.Code)
	}
}

func TestResetDemoDanPenggunaDemo(t *testing.T) {
	h := siapkan(t, Konfigurasi{ModeDemo: true})
	if status, res := kirim(t, h, "GET", "/api/v1/pengguna-demo", "", ""); status != 200 || len(res["data"].([]any)) != 6 {
		t.Errorf("pengguna demo: %d", status)
	}
	if status, _ := kirim(t, h, "POST", "/api/v1/demo/reset", "", ""); status != 200 {
		t.Errorf("reset: %d", status)
	}
	h2 := siapkan(t, Konfigurasi{ModeDemo: false})
	if status, _ := kirim(t, h2, "GET", "/api/v1/pengguna-demo", "", ""); status != 404 {
		t.Errorf("pengguna demo saat mode demo mati: %d", status)
	}
}
