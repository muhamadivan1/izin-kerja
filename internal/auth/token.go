// Package auth membuat dan memeriksa token masuk (login) yang ditandatangani
// dengan HMAC-SHA256.
//
// Bentuk token:   base64url(isi) "." base64url(tanda_tangan)
// Isi token   :   "<id_pengguna>|<waktu_kedaluwarsa_unix>"
//
// Cara kerja HMAC: server punya RAHASIA. Tanda tangan = HMAC(rahasia, isi).
// Siapa pun bisa MEMBACA isi token, tetapi tanpa rahasia tidak ada yang bisa
// MENGUBAH isinya (misalnya mengganti ID pengguna) tanpa ketahuan, karena
// tanda tangannya tidak akan cocok lagi.
//
// Ini konsep yang sama dengan JWT (JSON Web Token) versi HS256, hanya
// ditulis manual agar terlihat cara kerjanya. Untuk produksi, gunakan
// pustaka yang sudah teruji dan tambahkan pencabutan token (logout server).
package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"strconv"
	"strings"
	"time"
)

var (
	ErrTokenTidakValid  = errors.New("token tidak valid")
	ErrTokenKedaluwarsa = errors.New("token sudah kedaluwarsa, silakan masuk lagi")
)

// Penanda menerbitkan dan memeriksa token.
type Penanda struct {
	rahasia []byte
	umur    time.Duration
	jam     func() time.Time
}

// Baru membuat Penanda. Bila rahasia kosong, rahasia acak dibuat sehingga
// semua token lama tidak berlaku lagi setiap aplikasi dinyalakan ulang.
func Baru(rahasia string, umur time.Duration, jam func() time.Time) *Penanda {
	r := []byte(rahasia)
	if len(r) == 0 {
		r = make([]byte, 32)
		// crypto/rand memakai sumber acak sistem operasi yang aman untuk
		// kriptografi. JANGAN memakai math/rand untuk rahasia.
		if _, err := rand.Read(r); err != nil {
			panic("tidak bisa membuat rahasia acak: " + err.Error())
		}
	}
	if jam == nil {
		jam = time.Now
	}
	return &Penanda{rahasia: r, umur: umur, jam: jam}
}

// enc adalah base64 versi URL tanpa tanda "=" sehingga aman ditaruh di header.
var enc = base64.RawURLEncoding

// tandaTangan menghitung HMAC-SHA256 dari isi.
func (p *Penanda) tandaTangan(isi []byte) []byte {
	mac := hmac.New(sha256.New, p.rahasia)
	mac.Write(isi) // Write pada hash tidak pernah mengembalikan error
	return mac.Sum(nil)
}

// Terbitkan membuat token untuk satu pengguna.
func (p *Penanda) Terbitkan(penggunaID string) (token string, kedaluwarsa time.Time) {
	kedaluwarsa = p.jam().Add(p.umur).Truncate(time.Second)
	isi := []byte(penggunaID + "|" + strconv.FormatInt(kedaluwarsa.Unix(), 10))
	return enc.EncodeToString(isi) + "." + enc.EncodeToString(p.tandaTangan(isi)), kedaluwarsa
}

// Periksa memvalidasi token dan mengembalikan ID pengguna di dalamnya.
func (p *Penanda) Periksa(token string) (string, error) {
	// strings.Cut memotong string pada pemisah pertama (Go 1.18+).
	bagianIsi, bagianTanda, ada := strings.Cut(token, ".")
	if !ada {
		return "", ErrTokenTidakValid
	}
	isi, err1 := enc.DecodeString(bagianIsi)
	tanda, err2 := enc.DecodeString(bagianTanda)
	if err1 != nil || err2 != nil {
		return "", ErrTokenTidakValid
	}

	// hmac.Equal membandingkan dalam waktu konstan (anti timing attack).
	if !hmac.Equal(tanda, p.tandaTangan(isi)) {
		return "", ErrTokenTidakValid
	}

	id, detik, ada := strings.Cut(string(isi), "|")
	if !ada || id == "" {
		return "", ErrTokenTidakValid
	}
	unix, err := strconv.ParseInt(detik, 10, 64)
	if err != nil {
		return "", ErrTokenTidakValid
	}
	if !p.jam().Before(time.Unix(unix, 0)) {
		return "", ErrTokenKedaluwarsa
	}
	return id, nil
}
