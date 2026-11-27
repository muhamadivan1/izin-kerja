import { Link } from "react-router";
import { api } from "../api";
import { useAuth } from "../auth";
import { Galat, Kartu, Lencana, Memuat } from "../components/ui";
import { angka, rentang } from "../format";
import { useData } from "../hooks";

// Objek JSON dari Go diurutkan menurut abjad, jadi urutan alur ditentukan di sini.
const URUTAN_STATUS = ["DRAF", "DIAJUKAN", "REVISI", "DISETUJUI", "BERLANGSUNG", "SELESAI", "DIBATALKAN"];

export default function Dasbor() {
  const { pengguna } = useAuth();
  // Dua permintaan dijalankan BERSAMAAN dengan Promise.all, tidak berurutan.
  const { data, galat, memuat, muatUlang } = useData(
    () => Promise.all([api("/ringkasan"), api("/izin?perlu_saya=true"), api("/izin")]),
    [pengguna.id],
  );

  async function reset() {
    await api("/demo/reset", { metode: "POST" });
    muatUlang();
  }

  if (memuat && !data) return <Memuat />;
  if (galat) return <Galat galat={galat} />;
  const [r, perlu, semua] = data;
  const berjalan = semua.data.filter((i) => i.status === "BERLANGSUNG");

  return (
    <>
      <div className="judul-halaman">
        <h1>Dasbor</h1>
        <button className="tombol tipis" onClick={reset}>Muat ulang data demo</button>
      </div>

      <div className="grid-kartu">
        <Kartu judul="Menunggu tindakan saya" nilai={r.perlu_saya} nada={r.perlu_saya ? "oranye" : ""} />
        <Kartu judul="Sedang berlangsung" nilai={r.berlangsung} catatan={r.melewati_jadwal ? `${r.melewati_jadwal} melewati jadwal` : null} nada={r.melewati_jadwal ? "merah" : ""} />
        <Kartu judul="Pemadaman 7 hari ke depan" nilai={r.rencana_7_hari} catatan={`${angka(r.pelanggan_7_hari)} pelanggan terdampak`} />
        <Kartu judul="Pelanggan × jam (7 hari)" nilai={angka(r.pelanggan_jam_7_hari)} catatan={`± ${angka(r.energi_kwh_7_hari)} kWh tak tersalur`} />
        <Kartu judul="Rata-rata lama persetujuan" nilai={`${angka(r.rata_rata_persetujuan_jam, 1)} jam`} />
        <Kartu judul="Selesai tepat waktu" nilai={r.jumlah_selesai ? `${angka(r.persen_tepat_waktu, 1)}%` : "-"} catatan={`${r.jumlah_selesai} pekerjaan selesai`} />
      </div>

      <div className="dua-kolom">
        <section className="panel">
          <h2>Menunggu tindakan saya</h2>
          {perlu.data.length === 0 && <p className="redup">Tidak ada yang perlu ditindaklanjuti.</p>}
          <DaftarRingkas izin={perlu.data} />
        </section>
        <section className="panel">
          <h2>Sedang berlangsung</h2>
          {berjalan.length === 0 && <p className="redup">Tidak ada pekerjaan berlangsung.</p>}
          <DaftarRingkas izin={berjalan} />
          <h2 style={{ marginTop: 20 }}>Jumlah per status</h2>
          <div className="baris-status">
            {URUTAN_STATUS.map((s) => (
              <Link key={s} to={`/izin?status=${s}`} className="sel-status">
                <Lencana status={s} /> <b>{r.per_status[s]}</b>
              </Link>
            ))}
          </div>
        </section>
      </div>
    </>
  );
}

export function DaftarRingkas({ izin }) {
  return (
    <ul className="daftar-ringkas">
      {izin.map((i) => (
        <li key={i.id}>
          <Link to={`/izin/${i.id}`}>
            <div className="baris">
              <span className="id">{i.id}</span>
              <Lencana status={i.status} />
            </div>
            <b>{i.judul}</b>
            <div className="kecil">
              {i.penyulang_id} · {rentang(i.jadwal.mulai, i.jadwal.selesai)}
              {i.melewati_jadwal && <span className="merah"> · melewati jadwal</span>}
            </div>
          </Link>
        </li>
      ))}
    </ul>
  );
}
