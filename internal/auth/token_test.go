package auth

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestTerbitkanDanPeriksa(t *testing.T) {
	sekarang := time.Date(2026, 11, 26, 1, 0, 0, 0, time.UTC)
	p := Baru("rahasia-uji", time.Hour, func() time.Time { return sekarang })

	token, exp := p.Terbitkan("U-SPV")
	if !exp.Equal(sekarang.Add(time.Hour)) {
		t.Errorf("kedaluwarsa = %v", exp)
	}
	id, err := p.Periksa(token)
	if err != nil || id != "U-SPV" {
		t.Fatalf("Periksa = %q, %v", id, err)
	}
}

func TestTokenDiubahDitolak(t *testing.T) {
	p := Baru("rahasia-uji", time.Hour, nil)
	token, _ := p.Terbitkan("U-PEMOHON")
	isi, tanda, _ := strings.Cut(token, ".")

	// Penyerang mengganti isi menjadi U-MANAJER tetapi memakai tanda tangan lama.
	palsu := enc.EncodeToString([]byte("U-MANAJER|9999999999")) + "." + tanda

	kasus := map[string]string{
		"tanpa titik":       "abc",
		"base64 rusak":      "@@@.###",
		"isi dipalsukan":    palsu,
		"tanda tangan acak": isi + "." + enc.EncodeToString([]byte("acak")),
		"kosong":            "",
	}
	for nama, tk := range kasus {
		t.Run(nama, func(t *testing.T) {
			if _, err := p.Periksa(tk); !errors.Is(err, ErrTokenTidakValid) {
				t.Errorf("seharusnya ErrTokenTidakValid, didapat %v", err)
			}
		})
	}
}

func TestRahasiaBerbedaDitolak(t *testing.T) {
	a := Baru("rahasia-a", time.Hour, nil)
	b := Baru("rahasia-b", time.Hour, nil)
	token, _ := a.Terbitkan("U-1")
	if _, err := b.Periksa(token); !errors.Is(err, ErrTokenTidakValid) {
		t.Errorf("token dari server lain seharusnya ditolak, didapat %v", err)
	}
}

func TestTokenKedaluwarsa(t *testing.T) {
	sekarang := time.Date(2026, 11, 26, 1, 0, 0, 0, time.UTC)
	jam := func() time.Time { return sekarang }
	p := Baru("x", time.Hour, jam)
	token, _ := p.Terbitkan("U-1")

	sekarang = sekarang.Add(time.Hour) // tepat di batas: sudah tidak berlaku
	if _, err := p.Periksa(token); !errors.Is(err, ErrTokenKedaluwarsa) {
		t.Errorf("seharusnya ErrTokenKedaluwarsa, didapat %v", err)
	}
}

func TestRahasiaAcakBilaKosong(t *testing.T) {
	a := Baru("", time.Hour, nil)
	b := Baru("", time.Hour, nil)
	token, _ := a.Terbitkan("U-1")
	if _, err := b.Periksa(token); err == nil {
		t.Error("dua rahasia acak seharusnya berbeda")
	}
}
