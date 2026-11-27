// Perhitungan tata letak kalender mingguan (fungsi murni, diuji di test/).

const HARI_MS = 24 * 3600 * 1000;
const WIB_MS = 7 * 3600 * 1000;

// awalMinggu mengembalikan Senin 00.00 WIB dari minggu yang memuat tanggal d.
export function awalMinggu(d) {
  const wib = new Date(d.getTime() + WIB_MS);
  const hari = (wib.getUTCDay() + 6) % 7; // Senin = 0 ... Minggu = 6
  const tengahMalamWIB = Date.UTC(wib.getUTCFullYear(), wib.getUTCMonth(), wib.getUTCDate()) - WIB_MS;
  return new Date(tengahMalamWIB - hari * HARI_MS);
}

// daftarHari mengembalikan n tanggal berurutan mulai dari awal.
export function daftarHari(awal, n = 7) {
  return Array.from({ length: n }, (_, i) => new Date(awal.getTime() + i * HARI_MS));
}

// posisiBatang menghitung letak batang izin dalam persen lebar kalender.
// Batang yang keluar dari rentang dipotong. null bila tidak terlihat sama sekali.
export function posisiBatang(mulaiIso, selesaiIso, awal, nHari = 7) {
  const total = nHari * HARI_MS;
  const a = new Date(mulaiIso).getTime() - awal.getTime();
  const b = new Date(selesaiIso).getTime() - awal.getTime();
  if (b <= 0 || a >= total) return null;
  const kiri = Math.max(0, a);
  const kanan = Math.min(total, b);
  return { kiri: (kiri / total) * 100, lebar: Math.max(((kanan - kiri) / total) * 100, 0.6) };
}

// susunBaris membagi izin satu penyulang ke beberapa "jalur" supaya batang
// yang tumpang tindih tidak saling menutupi. Algoritma serakah sederhana:
// taruh setiap izin di jalur pertama yang sudah kosong pada waktu mulainya.
export function susunJalur(izin) {
  const urut = [...izin].sort((x, y) => new Date(x.jadwal.mulai) - new Date(y.jadwal.mulai));
  const akhirJalur = []; // waktu selesai terakhir di tiap jalur
  return urut.map((i) => {
    const mulai = new Date(i.jadwal.mulai).getTime();
    let jalur = akhirJalur.findIndex((akhir) => akhir <= mulai);
    if (jalur === -1) {
      jalur = akhirJalur.length;
      akhirJalur.push(0);
    }
    akhirJalur[jalur] = new Date(i.jadwal.selesai).getTime();
    return { izin: i, jalur };
  });
}
