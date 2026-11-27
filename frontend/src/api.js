// Pembungkus fetch untuk memanggil backend Go.

// import.meta.env berisi variabel dari berkas .env. Hanya variabel berawalan
// VITE_ yang ikut ke browser (demi keamanan).
const BASIS = (import.meta.env.VITE_API_URL || "").replace(/\/$/, "");

// GalatApi membawa kode dan detail dari respons error backend
// {"error": {"kode": "...", "pesan": "...", "detail": ...}}.
export class GalatApi extends Error {
  constructor(status, kode, pesan, detail) {
    super(pesan);
    this.status = status;
    this.kode = kode;
    this.detail = detail;
  }
}

// Token disimpan di localStorage agar tetap masuk setelah halaman dimuat ulang.
// localStorage bisa melempar error (mode privat), jadi dibungkus try/catch.
const KUNCI = "izin-kerja-sesi";
export function bacaSesi() {
  try {
    return JSON.parse(localStorage.getItem(KUNCI)) || null;
  } catch {
    return null;
  }
}
export function simpanSesi(sesi) {
  try {
    if (sesi) localStorage.setItem(KUNCI, JSON.stringify(sesi));
    else localStorage.removeItem(KUNCI);
  } catch {
    /* abaikan */
  }
}

// Dipanggil saat backend menjawab 401 (token kedaluwarsa), diisi oleh auth.jsx.
let saatTidakSah = () => {};
export function aturSaatTidakSah(fn) {
  saatTidakSah = fn;
}

export async function api(path, { metode = "GET", body } = {}) {
  const header = {};
  const sesi = bacaSesi();
  if (sesi?.token) header.Authorization = `Bearer ${sesi.token}`;
  if (body !== undefined) header["Content-Type"] = "application/json";

  let res;
  try {
    res = await fetch(`${BASIS}/api/v1${path}`, {
      method: metode,
      headers: header,
      body: body === undefined ? undefined : JSON.stringify(body),
    });
  } catch {
    throw new GalatApi(0, "JARINGAN", "Server tidak terjangkau. Bila memakai hosting gratis, server mungkin sedang bangun, coba lagi sebentar.");
  }
  const data = await res.json().catch(() => ({}));
  if (!res.ok) {
    const e = data.error || {};
    if (res.status === 401 && e.kode === "TOKEN_TIDAK_VALID") saatTidakSah();
    throw new GalatApi(res.status, e.kode || "HTTP", e.pesan || `HTTP ${res.status}`, e.detail);
  }
  return data;
}
