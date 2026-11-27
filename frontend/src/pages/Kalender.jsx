import { useState } from "react";
import { Link } from "react-router";
import { api } from "../api";
import { Galat, Memuat } from "../components/ui";
import { LABEL_STATUS, rentang, tanggalWIB } from "../format";
import { useData } from "../hooks";
import { awalMinggu, daftarHari, posisiBatang, susunJalur } from "../kalender";

const fmtHari = new Intl.DateTimeFormat("id-ID", { timeZone: "Asia/Jakarta", weekday: "short", day: "numeric", month: "short" });
const HARI_MS = 24 * 3600 * 1000;

// Batang punya lebar minimum (lihat .kal-batang di styles.css) supaya
// pekerjaan 2 sampai 3 jam tetap terbaca, jadi ujung kanan batang pendek
// bisa tampak lebih panjang dari durasi sebenarnya. Arahkan kursor untuk
// melihat jam tepatnya.
//
// Kalender mingguan: satu baris per penyulang, satu kolom per hari.
// Izin yang tumpang tindih di penyulang yang sama ditaruh di jalur berbeda,
// sehingga bentrok langsung terlihat sebagai batang yang bertumpuk.
export default function Kalender() {
  const [awal, setAwal] = useState(() => awalMinggu(new Date()));
  const hari = daftarHari(awal);
  const akhir = new Date(awal.getTime() + 7 * HARI_MS);

  const { data, galat, memuat } = useData(async () => {
    const [kal, master] = await Promise.all([
      api(`/kalender?dari=${tanggalWIB(awal)}&sampai=${tanggalWIB(akhir)}`),
      api("/master"),
    ]);
    return { izin: kal.data, penyulang: master.penyulang };
  }, [awal.getTime()]);

  const geser = (minggu) => setAwal(new Date(awal.getTime() + minggu * 7 * HARI_MS));
  const sekarang = posisiBatang(new Date().toISOString(), new Date(Date.now() + 1).toISOString(), awal);

  return (
    <>
      <div className="judul-halaman">
        <h1>Kalender pemadaman</h1>
        <div className="filter">
          <button className="tombol tipis" onClick={() => geser(-1)}>← Minggu lalu</button>
          <button className="tombol tipis" onClick={() => setAwal(awalMinggu(new Date()))}>Minggu ini</button>
          <button className="tombol tipis" onClick={() => geser(1)}>Minggu depan →</button>
        </div>
      </div>
      <Galat galat={galat} />
      {memuat && !data && <Memuat />}
      {data && (
        <div className="panel kalender">
          <div className="kal-kepala">
            <div className="kal-label" />
            <div className="kal-hari">{hari.map((h) => <div key={h.getTime()}>{fmtHari.format(h)}</div>)}</div>
          </div>
          {data.penyulang.map((p) => {
            const jalur = susunJalur(data.izin.filter((i) => i.penyulang_id === p.id));
            const tinggi = Math.max(1, ...jalur.map((j) => j.jalur + 1));
            return (
              <div className="kal-baris" key={p.id}>
                <div className="kal-label"><b>{p.id}</b><div className="kecil">{p.gi}</div></div>
                <div className="kal-isi" style={{ height: tinggi * 30 + 10 }}>
                  {hari.map((h, n) => <div key={n} className="kal-garis" style={{ left: `${(n / 7) * 100}%` }} />)}
                  {sekarang && <div className="kal-sekarang" style={{ left: `${sekarang.kiri}%` }} />}
                  {jalur.map(({ izin, jalur: j }) => {
                    const pos = posisiBatang(izin.jadwal.mulai, izin.jadwal.selesai, awal);
                    if (!pos) return null;
                    return (
                      <Link
                        key={izin.id}
                        to={`/izin/${izin.id}`}
                        className={`kal-batang b-${izin.status} ${izin.bertumpang.length ? "tumpang" : ""}`}
                        style={{ left: `${pos.kiri}%`, width: `${pos.lebar}%`, top: j * 30 + 5 }}
                        title={`${izin.id} · ${izin.judul}\n${rentang(izin.jadwal.mulai, izin.jadwal.selesai)}\n${LABEL_STATUS[izin.status]}`}
                      >
                        <b>{izin.id.slice(-4)}</b> {izin.judul}
                      </Link>
                    );
                  })}
                </div>
              </div>
            );
          })}
          <div className="legenda">
            {["DRAF", "DIAJUKAN", "REVISI", "DISETUJUI", "BERLANGSUNG", "SELESAI"].map((s) => (
              <span key={s}><i className={`b-${s}`} /> {LABEL_STATUS[s]}</span>
            ))}
            <span><i className="tumpang-contoh" /> tumpang tindih</span>
          </div>
        </div>
      )}
    </>
  );
}
