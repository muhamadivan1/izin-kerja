// Test Vitest: describe mengelompokkan test, it = satu kasus, expect = harapan.
import { describe, expect, it } from "vitest";
import { angka, dariInputLokal, jam, keInputLokal, rentang, tanggalWIB } from "../src/format";

describe("format waktu WIB", () => {
  it("menganggap input datetime-local sebagai WIB", () => {
    expect(dariInputLokal("2026-12-02T09:00")).toBe("2026-12-02T02:00:00.000Z");
    expect(dariInputLokal("")).toBeNull();
  });

  it("keInputLokal adalah kebalikan dariInputLokal", () => {
    expect(keInputLokal("2026-12-02T02:00:00Z")).toBe("2026-12-02T09:00");
    expect(keInputLokal(dariInputLokal("2026-12-31T23:30"))).toBe("2026-12-31T23:30");
  });

  it("menampilkan jam dalam WIB dengan titik", () => {
    expect(jam("2026-12-02T02:05:00Z")).toBe("09.05");
  });

  it("rentang satu hari hanya menulis tanggal sekali", () => {
    const r = rentang("2026-12-02T02:00:00Z", "2026-12-02T04:00:00Z");
    expect(r).toContain("09.00–11.00 WIB");
    expect(r.match(/2026/g)).toHaveLength(1);
  });

  it("tanggalWIB berganti hari pada pukul 17.00 UTC", () => {
    expect(tanggalWIB(new Date("2026-11-25T16:59:00Z"))).toBe("2026-11-25");
    expect(tanggalWIB(new Date("2026-11-25T17:00:00Z"))).toBe("2026-11-26");
  });
});

describe("angka", () => {
  it("memakai pemisah ribuan titik", () => {
    expect(angka(1234)).toBe("1.234");
    expect(angka(1234.56, 1)).toBe("1.234,6");
    expect(angka(null)).toBe("0");
  });
});
