import { describe, expect, it } from "vitest";
import { awalMinggu, daftarHari, posisiBatang, susunJalur } from "../src/kalender";

describe("awalMinggu", () => {
  it("mengembalikan Senin 00.00 WIB", () => {
    // Kamis 26 Nov 2026 10.00 WIB → Senin 23 Nov 00.00 WIB = 22 Nov 17.00 UTC
    expect(awalMinggu(new Date("2026-11-26T03:00:00Z")).toISOString()).toBe("2026-11-22T17:00:00.000Z");
    // Minggu malam tetap masuk minggu yang sama
    expect(awalMinggu(new Date("2026-11-29T16:00:00Z")).toISOString()).toBe("2026-11-22T17:00:00.000Z");
    // Senin 00.30 WIB
    expect(awalMinggu(new Date("2026-11-29T17:30:00Z")).toISOString()).toBe("2026-11-29T17:00:00.000Z");
  });
  it("daftarHari berisi 7 hari berurutan", () => {
    const h = daftarHari(new Date("2026-11-22T17:00:00Z"));
    expect(h).toHaveLength(7);
    expect(h[6].toISOString()).toBe("2026-11-28T17:00:00.000Z");
  });
});

describe("posisiBatang", () => {
  const awal = new Date("2026-11-22T17:00:00Z");
  it("menghitung persen dari lebar seminggu", () => {
    // Senin 00.00 sampai Selasa 00.00 WIB = 1/7 lebar
    const p = posisiBatang("2026-11-22T17:00:00Z", "2026-11-23T17:00:00Z", awal);
    expect(p.kiri).toBe(0);
    expect(p.lebar).toBeCloseTo(100 / 7, 5);
  });
  it("memotong batang yang melewati batas minggu", () => {
    const p = posisiBatang("2026-11-22T10:00:00Z", "2026-11-23T05:00:00Z", awal);
    expect(p.kiri).toBe(0);
  });
  it("null bila di luar minggu", () => {
    expect(posisiBatang("2026-12-10T00:00:00Z", "2026-12-10T02:00:00Z", awal)).toBeNull();
    expect(posisiBatang("2026-11-20T00:00:00Z", "2026-11-22T17:00:00Z", awal)).toBeNull();
  });
});

describe("susunJalur", () => {
  const izin = (id, mulai, selesai) => ({ id, jadwal: { mulai, selesai } });
  it("izin tumpang tindih dipisah ke jalur berbeda, izin bersambung satu jalur", () => {
    const hasil = susunJalur([
      izin("B", "2026-11-23T03:00:00Z", "2026-11-23T07:00:00Z"),
      izin("A", "2026-11-23T01:00:00Z", "2026-11-23T04:00:00Z"),
      izin("C", "2026-11-23T04:00:00Z", "2026-11-23T05:00:00Z"),
    ]);
    const jalur = Object.fromEntries(hasil.map((h) => [h.izin.id, h.jalur]));
    expect(jalur).toEqual({ A: 0, B: 1, C: 0 });
  });
});
