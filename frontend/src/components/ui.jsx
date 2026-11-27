// Komponen kecil yang dipakai di banyak halaman.
import { LABEL_PERAN, LABEL_STATUS } from "../format";

export function Lencana({ status }) {
  return <span className={`lencana s-${status}`}>{LABEL_STATUS[status] || status}</span>;
}

export function Kartu({ judul, nilai, catatan, nada }) {
  return (
    <div className={`kartu ${nada || ""}`}>
      <div className="kartu-nilai">{nilai}</div>
      <div className="kartu-judul">{judul}</div>
      {catatan && <div className="kartu-catatan">{catatan}</div>}
    </div>
  );
}

export function Galat({ galat }) {
  if (!galat) return null;
  return (
    <div className="kotak-galat" role="alert">
      <b>{galat.kode || "Galat"}</b> {galat.message}
      {/* Detail bentrok jadwal dari backend */}
      {Array.isArray(galat.detail) && (
        <ul>
          {galat.detail.map((b) => (
            <li key={b.id}>
              {b.id} · {b.judul} ({LABEL_STATUS[b.status]})
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}

export function Memuat() {
  return <p className="redup">Memuat…</p>;
}

// Jenjang menampilkan langkah persetujuan berjenjang seperti stepper.
export function Jenjang({ izin }) {
  const putaran = izin.persetujuan.filter((p) => p.putaran === izin.putaran);
  return (
    <ol className="jenjang">
      {izin.jenjang_dibutuhkan.map((peran) => {
        const p = putaran.find((x) => x.peran === peran);
        const giliran = izin.status === "DIAJUKAN" && izin.jenjang_berikutnya === peran;
        const kelas = p ? (p.keputusan === "SETUJU" ? "setuju" : "tolak") : giliran ? "giliran" : "";
        return (
          <li key={peran} className={kelas}>
            <span className="titik" />
            <div>
              <b>{LABEL_PERAN[peran]}</b>
              <div className="kecil">
                {p ? `${p.keputusan === "SETUJU" ? "Disetujui" : "Ditolak"} oleh ${p.nama}` : giliran ? "Menunggu keputusan" : "Belum"}
              </div>
              {p?.catatan && <div className="kecil catatan">“{p.catatan}”</div>}
            </div>
          </li>
        );
      })}
    </ol>
  );
}
