package domain

import (
	"fmt"
	"slices"
	"strings"
	"time"
)

// ---------------------------------------------------------------------------
// JENIS PEKERJAAN DAN STATUS
// ---------------------------------------------------------------------------

// JenisPekerjaan adalah kategori pekerjaan yang membutuhkan pemadaman.
type JenisPekerjaan string

const (
	JenisPemeliharaanRutin  JenisPekerjaan = "PEMELIHARAAN_RUTIN"
	JenisPenggantianTrafo   JenisPekerjaan = "PENGGANTIAN_TRAFO"
	JenisPenggantianTiang   JenisPekerjaan = "PENGGANTIAN_TIANG"
	JenisPerbaikanSambungan JenisPekerjaan = "PERBAIKAN_SAMBUNGAN"
	JenisPerabasanPohon     JenisPekerjaan = "PERABASAN_POHON"
	JenisPerluasanJaringan  JenisPekerjaan = "PERLUASAN_JARINGAN"
)

// SemuaJenis dipakai untuk validasi dan pilihan di UI.
var SemuaJenis = []JenisPekerjaan{
	JenisPemeliharaanRutin, JenisPenggantianTrafo, JenisPenggantianTiang,
	JenisPerbaikanSambungan, JenisPerabasanPohon, JenisPerluasanJaringan,
}

// Status adalah posisi izin dalam alur kerja.
type Status string

const (
	StatusDraf        Status = "DRAF"        // disimpan, belum diajukan
	StatusDiajukan    Status = "DIAJUKAN"    // menunggu persetujuan berjenjang
	StatusRevisi      Status = "REVISI"      // ditolak salah satu penyetuju, perlu diperbaiki
	StatusDisetujui   Status = "DISETUJUI"   // semua jenjang setuju, siap dilaksanakan
	StatusBerlangsung Status = "BERLANGSUNG" // pekerjaan dan pemadaman sedang berjalan
	StatusSelesai     Status = "SELESAI"     // jaringan sudah dinormalkan
	StatusDibatalkan  Status = "DIBATALKAN"
)

// transisi adalah mesin status. Lihat docs/UML.md bagian state diagram.
var transisi = map[Status][]Status{
	StatusDraf:        {StatusDiajukan, StatusDibatalkan},
	StatusDiajukan:    {StatusDisetujui, StatusRevisi, StatusDibatalkan},
	StatusRevisi:      {StatusDiajukan, StatusDibatalkan},
	StatusDisetujui:   {StatusBerlangsung, StatusDibatalkan},
	StatusBerlangsung: {StatusSelesai},
	StatusSelesai:     {},
	StatusDibatalkan:  {},
}

// Valid memeriksa apakah status dikenal.
func (s Status) Valid() bool {
	_, ok := transisi[s]
	return ok
}

// BolehKe memeriksa apakah transisi dari s ke tujuan sah.
// slices.Contains (paket "slices", sejak Go 1.21) memeriksa apakah sebuah
// nilai ada di dalam slice. Sebelum Go 1.21 kita harus menulis for sendiri.
func (s Status) BolehKe(tujuan Status) bool {
	return slices.Contains(transisi[s], tujuan)
}

// MemakaiJadwal bernilai true bila izin pada status ini ikut "memesan"
// waktu di penyulang, sehingga perlu diperiksa saat mencari bentrok.
func (s Status) MemakaiJadwal() bool {
	return s == StatusDiajukan || s == StatusDisetujui || s == StatusBerlangsung
}

// MengunciJadwal bernilai true bila jadwal izin ini sudah PASTI. Izin baru
// yang bertumpang dengan izin terkunci akan DITOLAK. Bertumpang dengan izin
// yang baru diajukan hanya menghasilkan PERINGATAN.
func (s Status) MengunciJadwal() bool {
	return s == StatusDisetujui || s == StatusBerlangsung
}

// ---------------------------------------------------------------------------
// JENJANG PERSETUJUAN
// ---------------------------------------------------------------------------

// Ambang untuk persetujuan manajer. ASUMSI DEMO.
const (
	AmbangPelangganManajer = 1000
	AmbangDurasiManajer    = 4 * time.Hour
)

// JenjangPersetujuan menentukan siapa saja yang harus menyetujui, BERURUTAN.
// SPV dan K3 selalu dibutuhkan. Manajer hanya untuk dampak besar.
func JenjangPersetujuan(d Dampak, r Rentang) []Peran {
	jenjang := []Peran{PeranSPV, PeranK3}
	if d.Pelanggan > AmbangPelangganManajer || r.Durasi() > AmbangDurasiManajer {
		jenjang = append(jenjang, PeranManajer)
	}
	return jenjang
}

// Keputusan penyetuju.
type Keputusan string

const (
	KeputusanSetuju Keputusan = "SETUJU"
	KeputusanTolak  Keputusan = "TOLAK"
)

// Persetujuan adalah satu keputusan dari satu penyetuju.
type Persetujuan struct {
	Peran      Peran     `json:"peran"`
	PenggunaID string    `json:"pengguna_id"`
	Nama       string    `json:"nama"`
	Keputusan  Keputusan `json:"keputusan"`
	Catatan    string    `json:"catatan,omitempty"`
	Waktu      time.Time `json:"waktu"`
	Putaran    int       `json:"putaran"` // pengajuan ke-berapa (naik setiap revisi)
}

// ---------------------------------------------------------------------------
// CHECKLIST K3
// ---------------------------------------------------------------------------

// Tahap checklist.
type Tahap string

const (
	TahapPra   Tahap = "PRA"   // sebelum pekerjaan dimulai
	TahapPasca Tahap = "PASCA" // sebelum jaringan dinormalkan
)

// ButirChecklist adalah satu butir pemeriksaan K3.
type ButirChecklist struct {
	Kode       string     `json:"kode"`
	Tahap      Tahap      `json:"tahap"`
	Uraian     string     `json:"uraian"`
	Tercentang bool       `json:"tercentang"`
	Oleh       string     `json:"oleh,omitempty"`
	Waktu      *time.Time `json:"waktu,omitempty"`
}

// ChecklistBaku mengembalikan checklist K3 contoh.
// Butir ini disusun dari praktik umum pekerjaan jaringan bertegangan dan
// HANYA CONTOH untuk demo. Prosedur resmi mengikuti SOP perusahaan.
func ChecklistBaku() []ButirChecklist {
	return []ButirChecklist{
		{Kode: "PRA-1", Tahap: TahapPra, Uraian: "Briefing K3 dan analisis keselamatan kerja (JSA) sudah dilakukan"},
		{Kode: "PRA-2", Tahap: TahapPra, Uraian: "APD seluruh personel lengkap dan layak pakai"},
		{Kode: "PRA-3", Tahap: TahapPra, Uraian: "Peralatan pemutus di sisi sumber sudah dibuka, dikunci, dan diberi label"},
		{Kode: "PRA-4", Tahap: TahapPra, Uraian: "Pengukuran memastikan jaringan tidak bertegangan"},
		{Kode: "PRA-5", Tahap: TahapPra, Uraian: "Pentanahan (grounding) lokal sudah terpasang"},
		{Kode: "PRA-6", Tahap: TahapPra, Uraian: "Rambu dan batas area kerja sudah terpasang"},
		{Kode: "PASCA-1", Tahap: TahapPasca, Uraian: "Seluruh personel sudah keluar dari area kerja"},
		{Kode: "PASCA-2", Tahap: TahapPasca, Uraian: "Pentanahan lokal sudah dilepas"},
		{Kode: "PASCA-3", Tahap: TahapPasca, Uraian: "Peralatan kerja sudah diamankan dan dihitung"},
		{Kode: "PASCA-4", Tahap: TahapPasca, Uraian: "Pengawas menyatakan jaringan siap dinormalkan"},
	}
}

// ---------------------------------------------------------------------------
// ENTITAS IZIN
// ---------------------------------------------------------------------------

// Kejadian adalah satu baris riwayat (audit trail).
type Kejadian struct {
	Waktu   time.Time `json:"waktu"`
	Oleh    string    `json:"oleh"`
	Dari    Status    `json:"dari,omitempty"`
	Ke      Status    `json:"ke,omitempty"`
	Catatan string    `json:"catatan"`
}

// Izin adalah izin kerja beserta rencana pemadamannya.
type Izin struct {
	ID          string         `json:"id"`
	Judul       string         `json:"judul"`
	Jenis       JenisPekerjaan `json:"jenis"`
	Uraian      string         `json:"uraian"`
	Pelaksana   string         `json:"pelaksana"`
	PenyulangID string         `json:"penyulang_id"`
	GarduID     []string       `json:"gardu_id"`
	Jadwal      Rentang        `json:"jadwal"`
	Dampak      Dampak         `json:"dampak"`

	Status            Status           `json:"status"`
	PemohonID         string           `json:"pemohon_id"`
	JenjangDibutuhkan []Peran          `json:"jenjang_dibutuhkan"`
	Putaran           int              `json:"putaran"`
	Persetujuan       []Persetujuan    `json:"persetujuan"`
	Checklist         []ButirChecklist `json:"checklist"`

	DibuatPada    time.Time  `json:"dibuat_pada"`
	DiajukanPada  *time.Time `json:"diajukan_pada"`
	MulaiAktual   *time.Time `json:"mulai_aktual"`
	SelesaiAktual *time.Time `json:"selesai_aktual"`
	Riwayat       []Kejadian `json:"riwayat"`
}

// IzinMasukan adalah data dari form. Dipisahkan dari Izin supaya pengguna
// tidak bisa mengisi sendiri status, persetujuan, atau riwayat.
type IzinMasukan struct {
	Judul       string         `json:"judul"`
	Jenis       JenisPekerjaan `json:"jenis"`
	Uraian      string         `json:"uraian"`
	Pelaksana   string         `json:"pelaksana"`
	PenyulangID string         `json:"penyulang_id"`
	GarduID     []string       `json:"gardu_id"`
	Mulai       time.Time      `json:"mulai"`
	Selesai     time.Time      `json:"selesai"`
}

// Rentang mengembalikan jadwal dari masukan.
func (in IzinMasukan) Rentang() Rentang { return Rentang{Mulai: in.Mulai, Selesai: in.Selesai} }

// Validasi memeriksa masukan terhadap data master dan mengembalikan gardu
// yang dipilih (agar pemanggil tidak perlu mencarinya lagi).
func (in *IzinMasukan) Validasi(m *Master) ([]Gardu, error) {
	in.Judul = strings.TrimSpace(in.Judul)
	in.Uraian = strings.TrimSpace(in.Uraian)
	in.Pelaksana = strings.TrimSpace(in.Pelaksana)

	var salah []string
	if len(in.Judul) < 5 || len(in.Judul) > 120 {
		salah = append(salah, "judul 5 sampai 120 karakter")
	}
	if !slices.Contains(SemuaJenis, in.Jenis) {
		salah = append(salah, fmt.Sprintf("jenis pekerjaan %q tidak dikenal", in.Jenis))
	}
	if in.Pelaksana == "" {
		salah = append(salah, "pelaksana wajib diisi")
	}
	if len(in.Uraian) > 1000 {
		salah = append(salah, "uraian maksimal 1000 karakter")
	}

	var gardu []Gardu
	if _, ok := m.CariPenyulang(in.PenyulangID); !ok {
		salah = append(salah, fmt.Sprintf("penyulang %q tidak dikenal", in.PenyulangID))
	} else {
		if len(in.GarduID) == 0 {
			salah = append(salah, "pilih minimal satu gardu yang dipadamkan")
		}
		sudah := map[string]bool{}
		for _, id := range in.GarduID {
			g, ok := m.CariGardu(id)
			switch {
			case !ok:
				salah = append(salah, fmt.Sprintf("gardu %q tidak dikenal", id))
			case g.PenyulangID != in.PenyulangID:
				salah = append(salah, fmt.Sprintf("gardu %s bukan milik penyulang %s", id, in.PenyulangID))
			case sudah[id]:
				salah = append(salah, fmt.Sprintf("gardu %s dipilih dua kali", id))
			default:
				sudah[id] = true
				gardu = append(gardu, g)
			}
		}
	}
	salah = append(salah, in.Rentang().Validasi()...)

	if err := galatValidasi(salah); err != nil {
		return nil, err
	}
	slices.Sort(in.GarduID) // urutan tetap, memudahkan perbandingan dan test
	return gardu, nil
}

// TerapkanMasukan mengisi field izin dari masukan yang sudah divalidasi
// dan menghitung ulang dampak serta jenjang persetujuan.
func (i *Izin) TerapkanMasukan(in IzinMasukan, gardu []Gardu) {
	i.Judul, i.Jenis, i.Uraian, i.Pelaksana = in.Judul, in.Jenis, in.Uraian, in.Pelaksana
	i.PenyulangID = in.PenyulangID
	i.GarduID = slices.Clone(in.GarduID)
	i.Jadwal = in.Rentang()
	i.Dampak = HitungDampak(gardu, i.Jadwal)
	i.JenjangDibutuhkan = JenjangPersetujuan(i.Dampak, i.Jadwal)
}

// catat menambah riwayat dan (bila ke tidak kosong) memindahkan status.
func (i *Izin) catat(waktu time.Time, oleh Pengguna, ke Status, catatan string) {
	k := Kejadian{Waktu: waktu, Oleh: oleh.Nama, Catatan: catatan}
	if ke != "" {
		k.Dari, k.Ke = i.Status, ke
		i.Status = ke
	}
	i.Riwayat = append(i.Riwayat, k)
}

// CatatBuat dipanggil service saat izin pertama kali dibuat.
func (i *Izin) CatatBuat(waktu time.Time, oleh Pengguna) {
	i.Riwayat = append(i.Riwayat, Kejadian{Waktu: waktu, Oleh: oleh.Nama, Ke: StatusDraf, Catatan: "draf izin dibuat"})
}

// CatatUbah dipanggil service saat isi izin diperbarui.
func (i *Izin) CatatUbah(waktu time.Time, oleh Pengguna) {
	i.catat(waktu, oleh, "", "isi izin diperbarui")
}

// pastikan adalah fungsi bantu untuk memeriksa syarat dan menghasilkan error
// yang konsisten. Mengembalikan nil bila syarat terpenuhi.
func pastikan(syarat bool, jenis error, format string, arg ...any) error {
	if syarat {
		return nil
	}
	return fmt.Errorf("%w: "+format, append([]any{jenis}, arg...)...)
}

// ---------------------------------------------------------------------------
// TINDAKAN
// ---------------------------------------------------------------------------
// Setiap tindakan memeriksa tiga hal secara berurutan:
//   1. status sekarang mengizinkan tindakan ini (ErrTransisiTidakValid)
//   2. pengguna punya peran yang tepat (ErrTidakBerwenang)
//   3. syarat bisnis lain terpenuhi (ErrValidasi / ErrChecklistBelum)

// BisaDiubah: hanya pemohon pemilik izin, dan hanya saat DRAF atau REVISI.
func (i *Izin) BisaDiubah(oleh Pengguna) error {
	if err := pastikan(i.Status == StatusDraf || i.Status == StatusRevisi, ErrTransisiTidakValid,
		"izin berstatus %s tidak bisa diubah", i.Status); err != nil {
		return err
	}
	return pastikan(oleh.ID == i.PemohonID, ErrTidakBerwenang, "hanya pemohon yang bisa mengubah izin ini")
}

// Ajukan mengirim izin ke jenjang persetujuan pertama.
// Pemeriksaan bentrok jadwal dilakukan di service karena butuh data izin lain.
func (i *Izin) Ajukan(oleh Pengguna, sekarang time.Time) error {
	if err := pastikan(i.Status.BolehKe(StatusDiajukan), ErrTransisiTidakValid,
		"izin berstatus %s tidak bisa diajukan", i.Status); err != nil {
		return err
	}
	if err := pastikan(oleh.ID == i.PemohonID, ErrTidakBerwenang, "hanya pemohon yang bisa mengajukan"); err != nil {
		return err
	}
	jeda := i.Jadwal.Mulai.Sub(sekarang)
	if err := pastikan(jeda >= PemberitahuanMinimum, ErrValidasi,
		"jadwal mulai minimal %v setelah pengajuan agar pelanggan sempat diberi tahu (sisa %v)",
		PemberitahuanMinimum, jeda.Round(time.Minute)); err != nil {
		return err
	}

	i.Putaran++
	i.DiajukanPada = &sekarang
	i.Checklist = ChecklistBaku() // checklist selalu mulai dari kosong
	i.catat(sekarang, oleh, StatusDiajukan, fmt.Sprintf("diajukan (putaran %d), butuh persetujuan %s",
		i.Putaran, gabungPeran(i.JenjangDibutuhkan)))
	return nil
}

// JenjangBerikutnya mengembalikan peran yang harus memutuskan sekarang.
// ok bernilai false bila semua jenjang sudah setuju.
func (i *Izin) JenjangBerikutnya() (peran Peran, ok bool) {
	sudah := map[Peran]bool{}
	for _, p := range i.Persetujuan {
		if p.Putaran == i.Putaran && p.Keputusan == KeputusanSetuju {
			sudah[p.Peran] = true
		}
	}
	for _, p := range i.JenjangDibutuhkan {
		if !sudah[p] {
			return p, true
		}
	}
	return "", false
}

// Putuskan mencatat keputusan setuju atau tolak dari penyetuju.
func (i *Izin) Putuskan(oleh Pengguna, k Keputusan, catatan string, sekarang time.Time) error {
	if err := pastikan(i.Status == StatusDiajukan, ErrTransisiTidakValid,
		"izin berstatus %s tidak sedang menunggu persetujuan", i.Status); err != nil {
		return err
	}
	giliran, _ := i.JenjangBerikutnya()
	if err := pastikan(oleh.Peran == giliran, ErrTidakBerwenang,
		"giliran persetujuan saat ini adalah %s, bukan %s", giliran, oleh.Peran); err != nil {
		return err
	}
	if err := pastikan(oleh.ID != i.PemohonID, ErrTidakBerwenang, "pemohon tidak boleh menyetujui izinnya sendiri"); err != nil {
		return err
	}
	catatan = strings.TrimSpace(catatan)
	if err := pastikan(k == KeputusanSetuju || k == KeputusanTolak, ErrValidasi, "keputusan harus SETUJU atau TOLAK"); err != nil {
		return err
	}
	if err := pastikan(k == KeputusanSetuju || catatan != "", ErrValidasi, "alasan penolakan wajib diisi"); err != nil {
		return err
	}

	i.Persetujuan = append(i.Persetujuan, Persetujuan{
		Peran: oleh.Peran, PenggunaID: oleh.ID, Nama: oleh.Nama,
		Keputusan: k, Catatan: catatan, Waktu: sekarang, Putaran: i.Putaran,
	})

	if k == KeputusanTolak {
		i.catat(sekarang, oleh, StatusRevisi, fmt.Sprintf("ditolak %s: %s", oleh.Peran, catatan))
		return nil
	}
	if _, masih := i.JenjangBerikutnya(); masih {
		i.catat(sekarang, oleh, "", fmt.Sprintf("disetujui %s", oleh.Peran))
		return nil
	}
	i.catat(sekarang, oleh, StatusDisetujui, fmt.Sprintf("disetujui %s, semua jenjang lengkap", oleh.Peran))
	return nil
}

// Centang mengubah satu butir checklist K3.
func (i *Izin) Centang(oleh Pengguna, kode string, nilai bool, sekarang time.Time) error {
	if err := pastikan(oleh.Peran == PeranK3 || oleh.Peran == PeranPengawas, ErrTidakBerwenang,
		"checklist hanya bisa diisi petugas K3 atau pengawas"); err != nil {
		return err
	}
	idx := slices.IndexFunc(i.Checklist, func(b ButirChecklist) bool { return b.Kode == kode })
	if err := pastikan(idx >= 0, ErrValidasi, "butir checklist %q tidak ada", kode); err != nil {
		return err
	}
	b := &i.Checklist[idx] // pointer ke elemen slice: perubahan langsung tersimpan di slice
	switch b.Tahap {
	case TahapPra:
		if err := pastikan(i.Status == StatusDisetujui, ErrTransisiTidakValid,
			"checklist pra-kerja hanya bisa diisi saat izin DISETUJUI"); err != nil {
			return err
		}
	case TahapPasca:
		if err := pastikan(i.Status == StatusBerlangsung, ErrTransisiTidakValid,
			"checklist pasca-kerja hanya bisa diisi saat pekerjaan BERLANGSUNG"); err != nil {
			return err
		}
	}
	b.Tercentang = nilai
	if nilai {
		b.Oleh, b.Waktu = oleh.Nama, &sekarang
	} else {
		b.Oleh, b.Waktu = "", nil
	}
	aksi := map[bool]string{true: "dicentang", false: "dibatalkan"}[nilai]
	i.catat(sekarang, oleh, "", fmt.Sprintf("checklist %s %s", kode, aksi))
	return nil
}

// ChecklistLengkap memeriksa apakah semua butir pada satu tahap tercentang.
func (i *Izin) ChecklistLengkap(t Tahap) bool {
	ada := false
	for _, b := range i.Checklist {
		if b.Tahap == t {
			ada = true
			if !b.Tercentang {
				return false
			}
		}
	}
	return ada
}

// Mulai menandai pekerjaan dan pemadaman dimulai.
func (i *Izin) Mulai(oleh Pengguna, sekarang time.Time) error {
	if err := pastikan(i.Status == StatusDisetujui, ErrTransisiTidakValid,
		"hanya izin DISETUJUI yang bisa dimulai (status %s)", i.Status); err != nil {
		return err
	}
	if err := pastikan(oleh.Peran == PeranPengawas, ErrTidakBerwenang, "hanya pengawas yang bisa memulai pekerjaan"); err != nil {
		return err
	}
	paling := i.Jadwal.Mulai.Add(-MulaiLebihAwal)
	if err := pastikan(!sekarang.Before(paling), ErrValidasi,
		"pekerjaan paling cepat dimulai %v sebelum jadwal", MulaiLebihAwal); err != nil {
		return err
	}
	if err := pastikan(i.ChecklistLengkap(TahapPra), ErrChecklistBelum, "lengkapi semua butir PRA terlebih dahulu"); err != nil {
		return err
	}
	i.MulaiAktual = &sekarang
	i.catat(sekarang, oleh, StatusBerlangsung, "pemadaman dan pekerjaan dimulai")
	return nil
}

// Selesaikan menandai jaringan sudah dinormalkan.
func (i *Izin) Selesaikan(oleh Pengguna, sekarang time.Time) error {
	if err := pastikan(i.Status == StatusBerlangsung, ErrTransisiTidakValid,
		"hanya pekerjaan BERLANGSUNG yang bisa diselesaikan"); err != nil {
		return err
	}
	if err := pastikan(oleh.Peran == PeranPengawas, ErrTidakBerwenang, "hanya pengawas yang bisa menyelesaikan pekerjaan"); err != nil {
		return err
	}
	if err := pastikan(i.ChecklistLengkap(TahapPasca), ErrChecklistBelum, "lengkapi semua butir PASCA terlebih dahulu"); err != nil {
		return err
	}
	i.SelesaiAktual = &sekarang
	catatan := "jaringan dinormalkan"
	if sekarang.After(i.Jadwal.Selesai) {
		catatan += fmt.Sprintf(", terlambat %v dari jadwal", sekarang.Sub(i.Jadwal.Selesai).Round(time.Minute))
	}
	i.catat(sekarang, oleh, StatusSelesai, catatan)
	return nil
}

// Batalkan membatalkan izin. Boleh oleh pemohon pemilik atau manajer.
func (i *Izin) Batalkan(oleh Pengguna, alasan string, sekarang time.Time) error {
	if err := pastikan(i.Status.BolehKe(StatusDibatalkan), ErrTransisiTidakValid,
		"izin berstatus %s tidak bisa dibatalkan", i.Status); err != nil {
		return err
	}
	if err := pastikan(oleh.ID == i.PemohonID || oleh.Peran == PeranManajer, ErrTidakBerwenang,
		"hanya pemohon atau manajer yang bisa membatalkan"); err != nil {
		return err
	}
	alasan = strings.TrimSpace(alasan)
	if err := pastikan(alasan != "", ErrValidasi, "alasan pembatalan wajib diisi"); err != nil {
		return err
	}
	i.catat(sekarang, oleh, StatusDibatalkan, "dibatalkan: "+alasan)
	return nil
}

// MelewatiJadwal bernilai true bila pekerjaan masih berlangsung padahal
// jadwal selesai sudah lewat. Dipakai untuk peringatan di dasbor.
func (i *Izin) MelewatiJadwal(sekarang time.Time) bool {
	return i.Status == StatusBerlangsung && sekarang.After(i.Jadwal.Selesai)
}

// Kode tindakan untuk UI.
const (
	AksiUbah         = "ubah"
	AksiAjukan       = "ajukan"
	AksiPutuskan     = "putuskan"
	AksiCentangPra   = "centang_pra"
	AksiMulai        = "mulai"
	AksiCentangPasca = "centang_pasca"
	AksiSelesaikan   = "selesaikan"
	AksiBatalkan     = "batalkan"
)

// TindakanTersedia mengembalikan tindakan yang boleh dilakukan pengguna
// terhadap izin ini SAAT INI. UI memakainya untuk menampilkan tombol,
// sehingga aturan peran cukup ditulis sekali di backend.
//
// Perhatikan: daftar ini hanya untuk tampilan. Setiap tindakan TETAP
// diperiksa ulang di method masing-masing, karena klien tidak bisa dipercaya.
func (i *Izin) TindakanTersedia(u Pengguna) []string {
	var aksi []string
	if i.BisaDiubah(u) == nil {
		aksi = append(aksi, AksiUbah, AksiAjukan)
	}
	if giliran, ok := i.JenjangBerikutnya(); i.Status == StatusDiajukan && ok && giliran == u.Peran && u.ID != i.PemohonID {
		aksi = append(aksi, AksiPutuskan)
	}
	bisaCentang := u.Peran == PeranK3 || u.Peran == PeranPengawas
	if i.Status == StatusDisetujui && bisaCentang {
		aksi = append(aksi, AksiCentangPra)
	}
	if i.Status == StatusDisetujui && u.Peran == PeranPengawas {
		aksi = append(aksi, AksiMulai)
	}
	if i.Status == StatusBerlangsung && bisaCentang {
		aksi = append(aksi, AksiCentangPasca)
	}
	if i.Status == StatusBerlangsung && u.Peran == PeranPengawas {
		aksi = append(aksi, AksiSelesaikan)
	}
	if i.Status.BolehKe(StatusDibatalkan) && (u.ID == i.PemohonID || u.Peran == PeranManajer) {
		aksi = append(aksi, AksiBatalkan)
	}
	return aksi
}

func gabungPeran(p []Peran) string {
	s := make([]string, len(p))
	for i, x := range p {
		s[i] = string(x)
	}
	return strings.Join(s, " → ")
}
