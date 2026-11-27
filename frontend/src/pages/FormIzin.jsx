import { useEffect, useState } from "react";
import { useNavigate, useParams } from "react-router";
import { api } from "../api";
import { Galat, Memuat } from "../components/ui";
import { LABEL_JENIS, LABEL_PERAN, LABEL_STATUS, angka, dariInputLokal, keInputLokal, rentang } from "../format";
import { useData } from "../hooks";

const KOSONG = { judul: "", jenis: "PEMELIHARAAN_RUTIN", uraian: "", pelaksana: "", penyulang_id: "", gardu_id: [], mulai: "", selesai: "" };

// Form dipakai untuk izin baru (/izin/baru) dan mengubah izin (/izin/:id/ubah).
export default function FormIzin() {
  const { id } = useParams(); // undefined untuk izin baru
  const navigasi = useNavigate();
  const [form, setForm] = useState(KOSONG);
  const [cek, setCek] = useState(null);
  const [galat, setGalat] = useState(null);
  const [sibuk, setSibuk] = useState(false);

  const { data: master, galat: galatMaster } = useData(async () => {
    const [m, info] = await Promise.all([api("/master"), api("/info")]);
    if (id) {
      // Mode ubah: isi form dari data izin yang ada.
      const i = await api(`/izin/${id}`);
      setForm({
        judul: i.judul, jenis: i.jenis, uraian: i.uraian, pelaksana: i.pelaksana,
        penyulang_id: i.penyulang_id, gardu_id: i.gardu_id,
        mulai: keInputLokal(i.jadwal.mulai), selesai: keInputLokal(i.jadwal.selesai),
      });
    }
    return { ...m, info };
  }, [id]);

  // Body yang dikirim ke backend (jadwal diubah dari teks lokal WIB ke ISO).
  const body = { ...form, mulai: dariInputLokal(form.mulai), selesai: dariInputLokal(form.selesai) };
  const kunciCek = JSON.stringify(body);

  // Pemeriksaan langsung: setiap kali form berubah, tunggu 400 ms tanpa
  // perubahan (debounce) lalu tanyakan backend soal dampak dan bentrok.
  useEffect(() => {
    if (!form.penyulang_id || !body.mulai || !body.selesai) {
      setCek(null);
      return;
    }
    const t = setTimeout(() => {
      api("/izin/cek", { metode: "POST", body: { ...body, kecuali_id: id || "" } })
        .then(setCek)
        .catch(() => setCek(null));
    }, 400);
    return () => clearTimeout(t); // batalkan timer lama bila form berubah lagi
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [kunciCek]);

  // Fungsi bantu untuk mengubah satu field. [kunci]: nilai = computed property name.
  const atur = (kunci) => (e) => setForm((f) => ({ ...f, [kunci]: e.target.value }));

  function gantiPenyulang(e) {
    setForm((f) => ({ ...f, penyulang_id: e.target.value, gardu_id: [] }));
  }

  function toggleGardu(gid) {
    setForm((f) => ({
      ...f,
      gardu_id: f.gardu_id.includes(gid) ? f.gardu_id.filter((x) => x !== gid) : [...f.gardu_id, gid],
    }));
  }

  async function simpan(laluAjukan) {
    setSibuk(true);
    setGalat(null);
    try {
      const hasil = id
        ? await api(`/izin/${id}`, { metode: "PUT", body })
        : await api("/izin", { metode: "POST", body });
      if (laluAjukan) await api(`/izin/${hasil.id}/ajukan`, { metode: "POST" });
      navigasi(`/izin/${hasil.id}`);
    } catch (e) {
      setGalat(e);
    } finally {
      setSibuk(false);
    }
  }

  if (galatMaster) return <Galat galat={galatMaster} />;
  if (!master) return <Memuat />;
  const gardu = master.gardu.filter((g) => g.penyulang_id === form.penyulang_id);
  const aturan = master.info.aturan;

  return (
    <>
      <h1>{id ? `Ubah ${id}` : "Izin kerja baru"}</h1>
      <div className="dua-kolom lebar-kiri">
        <form className="panel form" onSubmit={(e) => { e.preventDefault(); simpan(false); }}>
          <label>Judul pekerjaan<input value={form.judul} onChange={atur("judul")} maxLength={120} required /></label>
          <div className="dua">
            <label>Jenis pekerjaan
              <select value={form.jenis} onChange={atur("jenis")}>
                {master.info.jenis.map((j) => <option key={j} value={j}>{LABEL_JENIS[j]}</option>)}
              </select>
            </label>
            <label>Pelaksana<input value={form.pelaksana} onChange={atur("pelaksana")} placeholder="Regu / vendor" required /></label>
          </div>
          <label>Uraian<textarea rows={3} value={form.uraian} onChange={atur("uraian")} maxLength={1000} /></label>

          <label>Penyulang
            <select value={form.penyulang_id} onChange={gantiPenyulang} required>
              <option value="">Pilih penyulang</option>
              {master.penyulang.map((p) => <option key={p.id} value={p.id}>{p.id} · {p.gi}</option>)}
            </select>
          </label>
          {form.penyulang_id && (
            <fieldset className="pilih-gardu">
              <legend>Gardu yang dipadamkan</legend>
              {gardu.map((g) => (
                <label key={g.id} className="centang">
                  <input type="checkbox" checked={form.gardu_id.includes(g.id)} onChange={() => toggleGardu(g.id)} />
                  <span>{g.nama}</span>
                  <span className="kecil">{angka(g.jumlah_pelanggan)} pelanggan · {angka(g.beban_rata_kw)} kW</span>
                </label>
              ))}
            </fieldset>
          )}

          <div className="dua">
            <label>Mulai (WIB)<input type="datetime-local" value={form.mulai} onChange={atur("mulai")} required /></label>
            <label>Selesai (WIB)<input type="datetime-local" value={form.selesai} onChange={atur("selesai")} required /></label>
          </div>
          <p className="kecil redup">
            Durasi {aturan.durasi_minimum_menit} menit sampai {aturan.durasi_maksimum_jam} jam. Pengajuan minimal{" "}
            {aturan.pemberitahuan_minimum_jam} jam sebelum mulai. Manajer ikut menyetujui bila pelanggan &gt;{" "}
            {angka(aturan.ambang_pelanggan_manajer)} atau durasi &gt; {aturan.ambang_durasi_manajer_jam} jam.
          </p>

          <Galat galat={galat} />
          <div className="aksi">
            <button className="tombol sekunder" type="submit" disabled={sibuk}>Simpan draf</button>
            <button className="tombol" type="button" disabled={sibuk || (cek && cek.bentrok.length > 0)} onClick={() => simpan(true)}>
              Simpan &amp; ajukan
            </button>
          </div>
        </form>

        <aside className="panel">
          <h2>Pemeriksaan otomatis</h2>
          {!cek && <p className="redup">Pilih penyulang dan jadwal untuk melihat dampak dan bentrok.</p>}
          {cek && <HasilCek cek={cek} />}
        </aside>
      </div>
    </>
  );
}

function HasilCek({ cek }) {
  const d = cek.dampak;
  return (
    <>
      <dl className="dl">
        <dt>Gardu</dt><dd>{d.jumlah_gardu}</dd>
        <dt>Pelanggan padam</dt><dd><b>{angka(d.pelanggan)}</b></dd>
        <dt>Durasi</dt><dd>{angka(d.durasi_jam, 2)} jam</dd>
        <dt>Pelanggan × jam</dt><dd>{angka(d.pelanggan_jam, 1)}</dd>
        <dt>Energi tak tersalur</dt><dd>± {angka(d.energi_kwh, 1)} kWh</dd>
      </dl>
      <h3>Jenjang persetujuan</h3>
      <p>{cek.jenjang.map((p) => LABEL_PERAN[p]).join(" → ")}</p>

      <h3>Jadwal</h3>
      {cek.bentrok.length > 0 && (
        <div className="kotak-galat">
          <b>Bentrok, tidak bisa diajukan.</b> Penyulang yang sama sudah dipakai izin:
          <ul>{cek.bentrok.map((b) => <li key={b.id}>{b.id} · {rentang(b.jadwal.mulai, b.jadwal.selesai)} ({LABEL_STATUS[b.status]})</li>)}</ul>
        </div>
      )}
      {cek.peringatan.length > 0 && (
        <div className="kotak-peringatan">
          <b>Perhatian.</b> Tumpang tindih dengan izin yang belum disetujui:
          <ul>{cek.peringatan.map((b) => <li key={b.id}>{b.id} · {rentang(b.jadwal.mulai, b.jadwal.selesai)}</li>)}</ul>
        </div>
      )}
      {cek.bentrok.length === 0 && cek.peringatan.length === 0 && <p className="hijau">✓ Tidak ada bentrok di penyulang ini.</p>}
      {!cek.pemberitahuan_cukup && <p className="oranye">⚠ Jadwal terlalu dekat. Izin akan ditolak saat diajukan.</p>}
      {cek.galat.length > 0 && <div className="kotak-peringatan">{cek.galat.join(" ")}</div>}
    </>
  );
}
