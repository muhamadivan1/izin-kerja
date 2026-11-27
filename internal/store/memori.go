package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"

	"github.com/muhamadivan1/izin-kerja/internal/domain"
)

// Memori menyimpan izin di map dan menyalinnya ke berkas JSON (bila path diisi).
type Memori struct {
	mu    sync.RWMutex // banyak pembaca bersamaan, satu penulis
	izin  map[string]domain.Izin
	nomor map[string]int
	path  string
}

// Pemeriksaan saat kompilasi: *Memori wajib memenuhi Penyimpanan.
var _ Penyimpanan = (*Memori)(nil)

type berkas struct {
	Versi int            `json:"versi"`
	Izin  []domain.Izin  `json:"izin"`
	Nomor map[string]int `json:"nomor"`
}

// BaruMemori membuka penyimpanan. terisi = true bila data lama berhasil dibaca.
func BaruMemori(path string) (m *Memori, terisi bool, err error) {
	m = &Memori{izin: map[string]domain.Izin{}, nomor: map[string]int{}, path: path}
	if path == "" {
		return m, false, nil
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return m, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("membaca %s: %w", path, err)
	}
	var b berkas
	if err := json.Unmarshal(data, &b); err != nil {
		return nil, false, fmt.Errorf("berkas %s rusak: %w", path, err)
	}
	for _, i := range b.Izin {
		m.izin[i.ID] = i
	}
	for k, v := range b.Nomor {
		m.nomor[k] = v
	}
	return m, len(m.izin) > 0, nil
}

func (m *Memori) Ambil(id string) (domain.Izin, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	i, ok := m.izin[id]
	if !ok {
		return domain.Izin{}, fmt.Errorf("izin %s: %w", id, domain.ErrTidakDitemukan)
	}
	return salinIzin(i), nil
}

func (m *Memori) Daftar() ([]domain.Izin, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	hasil := make([]domain.Izin, 0, len(m.izin))
	for _, i := range m.izin {
		hasil = append(hasil, salinIzin(i))
	}
	sort.Slice(hasil, func(a, b int) bool { return hasil[a].ID < hasil[b].ID })
	return hasil, nil
}

// Simpan menulis satu izin. Bila berkas gagal ditulis, memori dikembalikan.
func (m *Memori) Simpan(i domain.Izin) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	lama, ada := m.izin[i.ID]
	m.izin[i.ID] = salinIzin(i)
	if err := m.tulis(); err != nil {
		if ada {
			m.izin[i.ID] = lama
		} else {
			delete(m.izin, i.ID)
		}
		return err
	}
	return nil
}

func (m *Memori) NomorBerikutnya(kunci string) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.nomor[kunci]++
	if err := m.tulis(); err != nil {
		m.nomor[kunci]--
		return 0, err
	}
	return m.nomor[kunci], nil
}

func (m *Memori) Reset(izin []domain.Izin, nomor map[string]int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.izin = map[string]domain.Izin{}
	m.nomor = map[string]int{}
	for _, i := range izin {
		m.izin[i.ID] = salinIzin(i)
	}
	for k, v := range nomor {
		m.nomor[k] = v
	}
	return m.tulis()
}

// tulis menyimpan ke disk secara atomik: berkas sementara → Sync → Rename.
// Pemanggil wajib memegang m.mu.Lock().
func (m *Memori) tulis() error {
	if m.path == "" {
		return nil
	}
	b := berkas{Versi: 1, Nomor: m.nomor, Izin: make([]domain.Izin, 0, len(m.izin))}
	for _, i := range m.izin {
		b.Izin = append(b.Izin, i)
	}
	sort.Slice(b.Izin, func(x, y int) bool { return b.Izin[x].ID < b.Izin[y].ID })

	data, err := json.MarshalIndent(b, "", "  ")
	if err != nil {
		return fmt.Errorf("encode JSON: %w", err)
	}
	dir := filepath.Dir(m.path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("membuat folder: %w", err)
	}
	tmp, err := os.CreateTemp(dir, ".izin-*.tmp")
	if err != nil {
		return fmt.Errorf("berkas sementara: %w", err)
	}
	defer os.Remove(tmp.Name()) // tidak berpengaruh bila Rename sudah berhasil

	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), m.path)
}
