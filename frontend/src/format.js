// Fungsi bantu tampilan. Semua fungsi di sini "murni" (tidak menyentuh DOM
// atau jaringan), jadi mudah diuji dengan Vitest (lihat test/format.test.js).

export const ZONA = "Asia/Jakarta";

// Label yang enak dibaca untuk kode dari backend.
export const LABEL_STATUS = {
  DRAF: "Draf",
  DIAJUKAN: "Menunggu persetujuan",
  REVISI: "Perlu revisi",
  DISETUJUI: "Disetujui",
  BERLANGSUNG: "Berlangsung",
  SELESAI: "Selesai",
  DIBATALKAN: "Dibatalkan",
};

export const LABEL_JENIS = {
  PEMELIHARAAN_RUTIN: "Pemeliharaan rutin",
  PENGGANTIAN_TRAFO: "Penggantian trafo",
  PENGGANTIAN_TIANG: "Penggantian tiang",
  PERBAIKAN_SAMBUNGAN: "Perbaikan sambungan",
  PERABASAN_POHON: "Perabasan pohon",
  PERLUASAN_JARINGAN: "Perluasan jaringan",
};

export const LABEL_PERAN = {
  PEMOHON: "Pemohon",
  SPV: "Supervisor Teknik",
  K3: "Petugas K3",
  MANAJER: "Manajer",
  PENGAWAS: "Pengawas Lapangan",
};

// Intl.DateTimeFormat memformat tanggal sesuai bahasa dan zona waktu.
// Dibuat sekali lalu dipakai ulang karena pembuatannya relatif mahal.
const fmtTanggal = new Intl.DateTimeFormat("id-ID", { timeZone: ZONA, weekday: "short", day: "numeric", month: "short", year: "numeric" });
const fmtJam = new Intl.DateTimeFormat("id-ID", { timeZone: ZONA, hour: "2-digit", minute: "2-digit", hour12: false });

export function tanggal(iso) {
  return iso ? fmtTanggal.format(new Date(iso)) : "-";
}

export function jam(iso) {
  return iso ? fmtJam.format(new Date(iso)).replace(":", ".") : "-";
}

export function tanggalJam(iso) {
  return iso ? `${tanggal(iso)} ${jam(iso)}` : "-";
}

// rentang("2026-12-02T02:00Z", "2026-12-02T04:00Z") → "Rab, 2 Des 2026 · 09.00–11.00 WIB"
export function rentang(mulai, selesai) {
  const hariSama = tanggal(mulai) === tanggal(selesai);
  return hariSama
    ? `${tanggal(mulai)} · ${jam(mulai)}–${jam(selesai)} WIB`
    : `${tanggalJam(mulai)} – ${tanggalJam(selesai)} WIB`;
}

// angka(1234.5) → "1.234,5" (format Indonesia)
export function angka(n, desimal = 0) {
  return Number(n ?? 0).toLocaleString("id-ID", { maximumFractionDigits: desimal });
}

// Input <input type="datetime-local"> menghasilkan teks tanpa zona waktu,
// contoh "2026-12-02T09:00". Kita SELALU menganggapnya WIB (+07:00), supaya
// hasilnya sama walaupun laptop pengguna memakai zona waktu lain.
export function dariInputLokal(teks) {
  if (!teks) return null;
  return new Date(`${teks}:00+07:00`).toISOString();
}

// Kebalikan dariInputLokal: ISO UTC → "YYYY-MM-DDTHH:mm" dalam WIB.
export function keInputLokal(iso) {
  if (!iso) return "";
  const wib = new Date(new Date(iso).getTime() + 7 * 3600 * 1000);
  return wib.toISOString().slice(0, 16);
}

// tanggalWIB(date) → "2026-11-26" (tanggal kalender di WIB)
export function tanggalWIB(d) {
  return new Date(d.getTime() + 7 * 3600 * 1000).toISOString().slice(0, 10);
}
