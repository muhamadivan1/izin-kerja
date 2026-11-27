import { NavLink, Navigate, Route, Routes } from "react-router";
import { useAuth } from "./auth";
import { LABEL_PERAN } from "./format";
import Masuk from "./pages/Masuk";
import Dasbor from "./pages/Dasbor";
import DaftarIzin from "./pages/DaftarIzin";
import FormIzin from "./pages/FormIzin";
import DetailIzin from "./pages/DetailIzin";
import Kalender from "./pages/Kalender";

// Wajib menampilkan halaman masuk bila belum ada pengguna.
function Terlindungi({ children }) {
  const { pengguna } = useAuth();
  return pengguna ? children : <Navigate to="/masuk" replace />;
}

export default function App() {
  const { pengguna, keluar } = useAuth();
  return (
    <div className="aplikasi">
      <header className="atas">
        <div className="merek">
          <span className="logo">✓</span>
          <div>
            <b>Izin Kerja &amp; Pemadaman Terencana</b>
            <div className="kecil">Data fiktif · tidak berafiliasi dengan PLN</div>
          </div>
        </div>
        {pengguna && (
          <nav>
            <NavLink to="/" end>Dasbor</NavLink>
            <NavLink to="/izin">Daftar izin</NavLink>
            <NavLink to="/kalender">Kalender</NavLink>
            {pengguna.peran === "PEMOHON" && <NavLink to="/izin/baru">+ Izin baru</NavLink>}
          </nav>
        )}
        {pengguna && (
          <div className="pengguna">
            <div>
              <b>{pengguna.nama}</b>
              <div className="kecil">{LABEL_PERAN[pengguna.peran]}</div>
            </div>
            <button className="tombol tipis" onClick={keluar}>Ganti pengguna</button>
          </div>
        )}
      </header>
      <main className="isi">
        <Routes>
          <Route path="/masuk" element={<Masuk />} />
          <Route path="/" element={<Terlindungi><Dasbor /></Terlindungi>} />
          <Route path="/izin" element={<Terlindungi><DaftarIzin /></Terlindungi>} />
          <Route path="/izin/baru" element={<Terlindungi><FormIzin /></Terlindungi>} />
          <Route path="/izin/:id" element={<Terlindungi><DetailIzin /></Terlindungi>} />
          <Route path="/izin/:id/ubah" element={<Terlindungi><FormIzin /></Terlindungi>} />
          <Route path="/kalender" element={<Terlindungi><Kalender /></Terlindungi>} />
          <Route path="*" element={<Navigate to="/" replace />} />
        </Routes>
      </main>
    </div>
  );
}
