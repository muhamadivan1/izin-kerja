import { Link, useSearchParams } from "react-router";
import { api } from "../api";
import { Galat, Lencana, Memuat } from "../components/ui";
import { LABEL_JENIS, LABEL_STATUS, angka, rentang } from "../format";
import { useData } from "../hooks";

export default function DaftarIzin() {
  // useSearchParams membaca dan mengubah query string (?status=...).
  // Dengan menyimpan filter di URL, tautan bisa dibagikan dan tombol Back berfungsi.
  const [cari, setCari] = useSearchParams();
  const status = cari.get("status") || "";
  const penyulang = cari.get("penyulang") || "";

  const { data, galat, memuat } = useData(async () => {
    const q = new URLSearchParams();
    if (status) q.set("status", status);
    if (penyulang) q.set("penyulang", penyulang);
    const [izin, master] = await Promise.all([api(`/izin?${q}`), api("/master")]);
    return { izin: izin.data, penyulang: master.penyulang };
  }, [status, penyulang]);

  function ubahFilter(kunci, nilai) {
    const baru = new URLSearchParams(cari);
    if (nilai) baru.set(kunci, nilai);
    else baru.delete(kunci);
    setCari(baru);
  }

  return (
    <>
      <div className="judul-halaman">
        <h1>Daftar izin</h1>
        <div className="filter">
          <select value={status} onChange={(e) => ubahFilter("status", e.target.value)} aria-label="Status">
            <option value="">Semua status</option>
            {Object.entries(LABEL_STATUS).map(([k, v]) => <option key={k} value={k}>{v}</option>)}
          </select>
          <select value={penyulang} onChange={(e) => ubahFilter("penyulang", e.target.value)} aria-label="Penyulang">
            <option value="">Semua penyulang</option>
            {data?.penyulang.map((p) => <option key={p.id} value={p.id}>{p.id}</option>)}
          </select>
        </div>
      </div>
      {memuat && !data && <Memuat />}
      <Galat galat={galat} />
      {data && (
        <div className="panel tanpa-pad">
          <table>
            <thead>
              <tr><th>Nomor</th><th>Pekerjaan</th><th>Penyulang</th><th>Jadwal</th><th>Pelanggan</th><th>Status</th></tr>
            </thead>
            <tbody>
              {data.izin.length === 0 && <tr><td colSpan={6} className="redup">Tidak ada izin.</td></tr>}
              {data.izin.map((i) => (
                <tr key={i.id}>
                  <td><Link to={`/izin/${i.id}`} className="id">{i.id}</Link></td>
                  <td>
                    <Link to={`/izin/${i.id}`}><b>{i.judul}</b></Link>
                    <div className="kecil">{LABEL_JENIS[i.jenis]} · {i.nama_pemohon}</div>
                  </td>
                  <td>{i.penyulang_id}</td>
                  <td>
                    {rentang(i.jadwal.mulai, i.jadwal.selesai)}
                    {i.bertumpang.length > 0 && <div className="kecil oranye">⚠ tumpang tindih dengan {i.bertumpang.map((b) => b.id).join(", ")}</div>}
                  </td>
                  <td>{angka(i.dampak.pelanggan)}</td>
                  <td><Lencana status={i.status} /></td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </>
  );
}
