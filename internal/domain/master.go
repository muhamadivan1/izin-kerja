package domain

// Data master: penyulang, gardu distribusi, dan pengguna.
// Di aplikasi nyata data ini berasal dari sistem aset. Di sini diisi dari
// package seed (data fiktif).

// Penyulang adalah saluran 20 kV yang keluar dari gardu induk (GI).
type Penyulang struct {
	ID   string `json:"id"`
	Nama string `json:"nama"`
	GI   string `json:"gi"`
}

// Gardu adalah gardu distribusi pada satu penyulang. Pelanggan tegangan
// rendah tersambung ke gardu ini.
type Gardu struct {
	ID              string  `json:"id"`
	Nama            string  `json:"nama"`
	PenyulangID     string  `json:"penyulang_id"`
	JumlahPelanggan int     `json:"jumlah_pelanggan"`
	BebanRataKW     float64 `json:"beban_rata_kw"` // beban rata-rata, untuk estimasi energi tak tersalur
}

// Peran menentukan tindakan apa yang boleh dilakukan pengguna.
type Peran string

const (
	PeranPemohon  Peran = "PEMOHON"  // perencana pemeliharaan, membuat dan mengajukan izin
	PeranSPV      Peran = "SPV"      // supervisor teknik, persetujuan tingkat 1
	PeranK3       Peran = "K3"       // petugas K3, persetujuan tingkat 2 dan checklist
	PeranManajer  Peran = "MANAJER"  // manajer, persetujuan tingkat 3 untuk dampak besar
	PeranPengawas Peran = "PENGAWAS" // pengawas pekerjaan di lapangan
)

// Pengguna adalah akun yang bisa masuk ke aplikasi.
type Pengguna struct {
	ID    string `json:"id"`
	Nama  string `json:"nama"`
	Peran Peran  `json:"peran"`
}

// Master mengumpulkan semua data master dan menyediakan pencarian cepat.
type Master struct {
	Penyulang []Penyulang
	Gardu     []Gardu
	Pengguna  []Pengguna

	// Map dibuat sekali di BaruMaster agar pencarian O(1), tidak perlu
	// mengulang slice setiap kali.
	penyulang map[string]Penyulang
	gardu     map[string]Gardu
	pengguna  map[string]Pengguna
}

// BaruMaster membangun indeks pencarian dari slice data master.
func BaruMaster(p []Penyulang, g []Gardu, u []Pengguna) *Master {
	m := &Master{
		Penyulang: p, Gardu: g, Pengguna: u,
		penyulang: make(map[string]Penyulang, len(p)),
		gardu:     make(map[string]Gardu, len(g)),
		pengguna:  make(map[string]Pengguna, len(u)),
	}
	for _, x := range p {
		m.penyulang[x.ID] = x
	}
	for _, x := range g {
		m.gardu[x.ID] = x
	}
	for _, x := range u {
		m.pengguna[x.ID] = x
	}
	return m
}

// CariPenyulang mengembalikan penyulang dan true bila ditemukan.
// Pola "(nilai, bool)" adalah idiom Go yang mirip pembacaan map.
func (m *Master) CariPenyulang(id string) (Penyulang, bool) {
	p, ok := m.penyulang[id]
	return p, ok
}

// CariGardu mengembalikan gardu dan true bila ditemukan.
func (m *Master) CariGardu(id string) (Gardu, bool) {
	g, ok := m.gardu[id]
	return g, ok
}

// CariPengguna mengembalikan pengguna dan true bila ditemukan.
func (m *Master) CariPengguna(id string) (Pengguna, bool) {
	u, ok := m.pengguna[id]
	return u, ok
}

// GarduPenyulang mengembalikan semua gardu milik satu penyulang.
func (m *Master) GarduPenyulang(penyulangID string) []Gardu {
	var hasil []Gardu
	for _, g := range m.Gardu {
		if g.PenyulangID == penyulangID {
			hasil = append(hasil, g)
		}
	}
	return hasil
}
