// Package store menyimpan data izin.
//
// Service hanya mengenal interface Penyimpanan. Implementasi bawaan adalah
// Memori (map + berkas JSON atomik). Untuk produksi, buat tipe baru,
// misalnya Postgres, yang memiliki method yang sama.
package store

import (
	"slices"

	"github.com/muhamadivan1/izin-kerja/internal/domain"
)

// Penyimpanan adalah kontrak penyimpanan izin.
type Penyimpanan interface {
	Ambil(id string) (domain.Izin, error)
	Daftar() ([]domain.Izin, error)
	Simpan(i domain.Izin) error
	NomorBerikutnya(kunci string) (int, error)
	Reset(izin []domain.Izin, nomor map[string]int) error
}

// salinIzin membuat deep copy agar slice dan pointer tidak dibagi antar
// goroutine. slices.Clone (Go 1.21+) menyalin isi slice ke array baru.
func salinIzin(i domain.Izin) domain.Izin {
	i.GarduID = slices.Clone(i.GarduID)
	i.JenjangDibutuhkan = slices.Clone(i.JenjangDibutuhkan)
	i.Persetujuan = slices.Clone(i.Persetujuan)
	i.Riwayat = slices.Clone(i.Riwayat)
	i.Checklist = slices.Clone(i.Checklist)
	for k := range i.Checklist {
		i.Checklist[k].Waktu = salinPtr(i.Checklist[k].Waktu)
	}
	i.DiajukanPada = salinPtr(i.DiajukanPada)
	i.MulaiAktual = salinPtr(i.MulaiAktual)
	i.SelesaiAktual = salinPtr(i.SelesaiAktual)
	return i
}

// salinPtr menyalin nilai yang ditunjuk pointer (generics: untuk tipe apa pun).
func salinPtr[T any](p *T) *T {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}
