import { useState } from "react";
import { useNavigate } from "react-router";
import { api } from "../api";
import { useAuth } from "../auth";
import { Galat, Memuat } from "../components/ui";
import { LABEL_PERAN } from "../format";
import { useData } from "../hooks";

// Halaman masuk demo: pilih salah satu akun fiktif. Sandi semua akun "demo".
const PENJELASAN = {
  PEMOHON: "Membuat dan mengajukan izin",
  SPV: "Persetujuan tingkat 1",
  K3: "Persetujuan tingkat 2 dan checklist K3",
  MANAJER: "Persetujuan dampak besar, bisa membatalkan",
  PENGAWAS: "Checklist, memulai, dan menyelesaikan pekerjaan",
};

export default function Masuk() {
  const { masuk } = useAuth();
  const navigasi = useNavigate();
  const [galat, setGalat] = useState(null);
  const [sibuk, setSibuk] = useState("");
  const { data, galat: galatMuat, memuat, muatUlang } = useData(() => api("/pengguna-demo"), []);

  async function pilih(id) {
    setSibuk(id);
    setGalat(null);
    try {
      await masuk(id, "demo");
      navigasi("/");
    } catch (e) {
      setGalat(e);
    } finally {
      setSibuk("");
    }
  }

  return (
    <section className="masuk">
      <h1>Masuk sebagai</h1>
      <p className="redup">
        Pilih akun demo untuk mencoba alur persetujuan berjenjang. Coba bergantian: buat izin sebagai Pemohon,
        lalu setujui sebagai Supervisor dan K3.
      </p>
      {memuat && <Memuat />}
      {galatMuat && (
        <>
          <Galat galat={galatMuat} />
          <button className="tombol" onClick={muatUlang}>Coba lagi</button>
        </>
      )}
      <Galat galat={galat} />
      <div className="grid-akun">
        {data?.data.map((u) => (
          <button key={u.id} className="akun" onClick={() => pilih(u.id)} disabled={!!sibuk}>
            <b>{u.nama}</b>
            <span className={`peran p-${u.peran}`}>{LABEL_PERAN[u.peran]}</span>
            <span className="kecil">{PENJELASAN[u.peran]}</span>
            {sibuk === u.id && <span className="kecil">Masuk…</span>}
          </button>
        ))}
      </div>
    </section>
  );
}
