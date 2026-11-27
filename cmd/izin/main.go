// Program izin adalah titik masuk backend Izin Kerja & Pemadaman Terencana.
//
//	go run ./cmd/izin
//
// Pola main(): baca konfigurasi → rakit semua komponen (dependency injection
// manual) → jalankan server → tunggu sinyal berhenti → shutdown dengan rapi.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/muhamadivan1/izin-kerja/internal/auth"
	"github.com/muhamadivan1/izin-kerja/internal/httpapi"
	"github.com/muhamadivan1/izin-kerja/internal/seed"
	"github.com/muhamadivan1/izin-kerja/internal/service"
	"github.com/muhamadivan1/izin-kerja/internal/store"
)

var versi = "1.0.0"

func main() {
	if err := jalankan(); err != nil {
		slog.Error("aplikasi berhenti karena error", "err", err)
		os.Exit(1)
	}
}

func jalankan() error {
	var h slog.Handler = slog.NewTextHandler(os.Stdout, nil)
	if os.Getenv("LOG_FORMAT") == "json" {
		h = slog.NewJSONHandler(os.Stdout, nil)
	}
	log := slog.New(h)

	port := env("PORT", "8080")
	berkasData := env("DATA_FILE", "data/izin.json")
	modeDemo := envBool("DEMO_MODE", true)

	// Penyimpanan. DATA_FILE=memori berarti tidak menulis ke disk.
	if berkasData == "memori" {
		berkasData = ""
	}
	db, terisi, err := store.BaruMemori(berkasData)
	if err != nil {
		return err
	}

	svc := service.Baru(db, seed.Master(), service.Opsi{Log: log})
	if !terisi {
		if err := svc.IsiDataDemo(); err != nil {
			return err
		}
	}

	// TOKEN_SECRET kosong = rahasia acak (semua orang harus masuk ulang
	// setiap server restart). Isi di hosting agar token tetap berlaku.
	penanda := auth.Baru(os.Getenv("TOKEN_SECRET"), 12*time.Hour, nil)

	// Frontend hasil build React disajikan bila foldernya ada.
	cfg := httpapi.Konfigurasi{
		Versi: versi, ModeDemo: modeDemo,
		SandiDemo:  env("DEMO_PASSWORD", "demo"),
		CORSOrigin: os.Getenv("CORS_ORIGIN"),
	}
	dirFrontend := env("FRONTEND_DIR", "frontend/dist")
	if st, err := os.Stat(dirFrontend); err == nil && st.IsDir() {
		cfg.Frontend = os.DirFS(dirFrontend)
		log.Info("menyajikan frontend", "folder", dirFrontend)
	}

	ctx, batal := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer batal()

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           httpapi.Baru(svc, penanda, cfg, log).Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
		BaseContext:       func(net.Listener) context.Context { return ctx },
	}

	galat := make(chan error, 1)
	go func() {
		log.Info("Izin Kerja berjalan", "alamat", "http://localhost:"+port, "versi", versi,
			"demo", modeDemo, "data", env("DATA_FILE", "data/izin.json"))
		galat <- srv.ListenAndServe()
	}()

	select {
	case err := <-galat:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
		log.Info("sinyal berhenti diterima")
	}

	ctxMati, batalMati := context.WithTimeout(context.Background(), 10*time.Second)
	defer batalMati()
	if err := srv.Shutdown(ctxMati); err != nil {
		return err
	}
	log.Info("server berhenti")
	return nil
}

func env(k, bawaan string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return bawaan
}

func envBool(k string, bawaan bool) bool {
	v, err := strconv.ParseBool(os.Getenv(k))
	if err != nil {
		return bawaan
	}
	return v
}
