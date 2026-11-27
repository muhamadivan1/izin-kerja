import { useState } from "react";
import { Link, useParams } from "react-router";
import { api } from "../api";
import { Galat, Jenjang, Lencana, Memuat } from "../components/ui";
import { LABEL_JENIS, LABEL_STATUS, angka, rentang, tanggalJam } from "../format";
import { useData } from "../hooks";

export default function DetailIzin() {
  const { id } = useParams();
  const { data: izin, galat, memuat, setData } = useData(() => api(`/izin/${id}`), [id]);
  const [galatAksi, setGalatAksi] = useState(null);
  const [catatan, setCatatan] = useState("");
  const [sibuk, setSibuk] = useState(false);
  const [teks, setTeks] = useState("");

  if (memuat && !izin) return <Memuat />;
  if (galat) return <Galat galat={galat} />;

  const boleh = (aksi) => izin.tindakan.includes(aksi);

  // jalankan memanggil endpoint aksi lalu mengganti data dengan respons
  // terbaru dari server (server selalu mengembalikan izin yang sudah diperbarui).
  async function jalankan(path, body) {
    setSibuk(true);
    setGalatAksi(null);
    try {
      const baru = await api(`/izin/${id}/${path}`, { metode: "POST", body });
      setData(baru);
      setCatatan("");
    } catch (e) {
      setGalatAksi(e);
    } finally {
      setSibuk(false);
    }
  }

  async function ambilPemberitahuan() {
    try {
      const r = await api(`/izin/${id}/pemberitahuan`);
      setTeks(r.teks);
    } catch (e) {
      setGalatAksi(e);
    }
  }

  return (
    <>
      <div className="judul-halaman">
        <div>
          <span className="id">{izin.id}</span> <Lencana status={izin.status} />
          {izin.melewati_jadwal && <span className="lencana s-REVISI">Melewati jadwal</span>}
          <h1>{izin.judul}</h1>
        </div>
        <Link to="/izin" className="tombol tipis">← Daftar</Link>
      </div>

      {izin.bertumpang.length > 0 && (
        <div className="kotak-peringatan">
          ⚠ Jadwal tumpang tindih di {izin.penyulang_id} dengan:{" "}
          {izin.bertumpang.map((b) => (
            <Link key={b.id} to={`/izin/${b.id}`}>{b.id} ({LABEL_STATUS[b.status]}) </Link>
          ))}
        </div>
      )}

      <div className="dua-kolom lebar-kiri">
        <div>
          <section className="panel">
            <h2>Rincian</h2>
            <dl className="dl">
              <dt>Jenis</dt><dd>{LABEL_JENIS[izin.jenis]}</dd>
              <dt>Jadwal</dt><dd><b>{rentang(izin.jadwal.mulai, izin.jadwal.selesai)}</b></dd>
              <dt>Penyulang</dt><dd>{izin.penyulang.id} · {izin.penyulang.gi}</dd>
              <dt>Gardu</dt><dd>{izin.gardu.map((g) => g.nama).join(", ")}</dd>
              <dt>Pelaksana</dt><dd>{izin.pelaksana}</dd>
              <dt>Pemohon</dt><dd>{izin.nama_pemohon}</dd>
              <dt>Uraian</dt><dd>{izin.uraian || "-"}</dd>
              <dt>Realisasi</dt><dd>{tanggalJam(izin.mulai_aktual)} s.d. {tanggalJam(izin.selesai_aktual)}</dd>
            </dl>
            <div className="grid-dampak">
              <div><b>{angka(izin.dampak.pelanggan)}</b><span>pelanggan</span></div>
              <div><b>{angka(izin.dampak.durasi_jam, 2)}</b><span>jam</span></div>
              <div><b>{angka(izin.dampak.pelanggan_jam, 1)}</b><span>pelanggan × jam</span></div>
              <div><b>{angka(izin.dampak.energi_kwh, 1)}</b><span>kWh tak tersalur</span></div>
            </div>
          </section>

          {izin.checklist.length > 0 && (
            <section className="panel">
              <h2>Checklist K3</h2>
              <Checklist izin={izin} tahap="PRA" judul="Sebelum pekerjaan" aktif={boleh("centang_pra")} sibuk={sibuk} jalankan={jalankan} />
              <Checklist izin={izin} tahap="PASCA" judul="Sebelum penormalan" aktif={boleh("centang_pasca")} sibuk={sibuk} jalankan={jalankan} />
            </section>
          )}

          <section className="panel">
            <h2>Riwayat</h2>
            <ul className="riwayat">
              {[...izin.riwayat].reverse().map((k, n) => (
                <li key={n}>
                  <span className="kecil">{tanggalJam(k.waktu)}</span> · <b>{k.oleh}</b>
                  {k.ke && <> → <Lencana status={k.ke} /></>}
                  <div>{k.catatan}</div>
                </li>
              ))}
            </ul>
          </section>
        </div>

        <aside>
          <section className="panel">
            <h2>Persetujuan berjenjang</h2>
            <Jenjang izin={izin} />
          </section>

          <section className="panel">
            <h2>Tindakan</h2>
            {izin.tindakan.length === 0 && <p className="redup">Tidak ada tindakan untuk peran Anda pada status ini.</p>}
            <Galat galat={galatAksi} />

            {(boleh("putuskan") || boleh("batalkan")) && (
              <textarea rows={2} placeholder="Catatan / alasan (wajib bila menolak atau membatalkan)" value={catatan} onChange={(e) => setCatatan(e.target.value)} />
            )}
            <div className="aksi kolom">
              {boleh("ubah") && <Link className="tombol sekunder" to={`/izin/${id}/ubah`}>Ubah isi izin</Link>}
              {boleh("ajukan") && <button className="tombol" disabled={sibuk} onClick={() => jalankan("ajukan")}>Ajukan persetujuan</button>}
              {boleh("putuskan") && (
                <>
                  <button className="tombol" disabled={sibuk} onClick={() => jalankan("putuskan", { keputusan: "SETUJU", catatan })}>Setujui</button>
                  <button className="tombol bahaya" disabled={sibuk} onClick={() => jalankan("putuskan", { keputusan: "TOLAK", catatan })}>Tolak (kembalikan untuk revisi)</button>
                </>
              )}
              {boleh("mulai") && <button className="tombol" disabled={sibuk} onClick={() => jalankan("mulai")}>Mulai pekerjaan &amp; pemadaman</button>}
              {boleh("selesaikan") && <button className="tombol" disabled={sibuk} onClick={() => jalankan("selesaikan")}>Selesai, normalkan jaringan</button>}
              {boleh("batalkan") && <button className="tombol bahaya" disabled={sibuk} onClick={() => jalankan("batalkan", { alasan: catatan })}>Batalkan izin</button>}
            </div>
          </section>

          {["DISETUJUI", "BERLANGSUNG"].includes(izin.status) && (
            <section className="panel">
              <h2>Pemberitahuan pelanggan</h2>
              {!teks && <button className="tombol sekunder" onClick={ambilPemberitahuan}>Buat teks pemberitahuan</button>}
              {teks && (
                <>
                  <pre className="teks-pemberitahuan">{teks}</pre>
                  <button className="tombol sekunder" onClick={() => navigator.clipboard?.writeText(teks)}>Salin</button>
                </>
              )}
            </section>
          )}
        </aside>
      </div>
    </>
  );
}

function Checklist({ izin, tahap, judul, aktif, sibuk, jalankan }) {
  const butir = izin.checklist.filter((b) => b.tahap === tahap);
  const selesai = butir.filter((b) => b.tercentang).length;
  return (
    <div className="checklist">
      <h3>{judul} <span className="kecil">({selesai}/{butir.length})</span></h3>
      {butir.map((b) => (
        <label key={b.kode} className={`centang ${b.tercentang ? "sudah" : ""}`}>
          <input
            type="checkbox"
            checked={b.tercentang}
            disabled={!aktif || sibuk}
            onChange={(e) => jalankan("checklist", { kode: b.kode, tercentang: e.target.checked })}
          />
          <span>{b.uraian}</span>
          {b.tercentang && <span className="kecil">{b.oleh} · {tanggalJam(b.waktu)}</span>}
        </label>
      ))}
    </div>
  );
}
