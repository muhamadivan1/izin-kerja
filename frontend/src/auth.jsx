// CATATAN BELAJAR REACT: CONTEXT
// Context membagikan data ke banyak komponen tanpa mengoper props satu per
// satu. Di sini context menyimpan pengguna yang sedang masuk.
//   <AuthProvider> membungkus aplikasi di main.jsx
//   const { pengguna, masuk, keluar } = useAuth()  di komponen mana pun
import { createContext, useCallback, useContext, useEffect, useMemo, useState } from "react";
import { api, aturSaatTidakSah, bacaSesi, simpanSesi } from "./api";

const AuthContext = createContext(null);

export function AuthProvider({ children }) {
  // useState(fungsi) = nilai awal dihitung sekali saat komponen pertama dibuat.
  const [sesi, setSesi] = useState(() => bacaSesi());

  const keluar = useCallback(() => {
    simpanSesi(null);
    setSesi(null);
  }, []);

  // useEffect menjalankan kode setelah render. Array [keluar] berarti
  // efek dijalankan ulang hanya bila "keluar" berubah (praktis sekali saja).
  useEffect(() => {
    aturSaatTidakSah(keluar);
  }, [keluar]);

  const masuk = useCallback(async (penggunaId, sandi) => {
    const hasil = await api("/masuk", { metode: "POST", body: { pengguna_id: penggunaId, sandi } });
    const baru = { token: hasil.token, pengguna: hasil.pengguna, kedaluwarsa: hasil.kedaluwarsa };
    simpanSesi(baru);
    setSesi(baru);
    return baru.pengguna;
  }, []);

  // useMemo mencegah objek nilai dibuat ulang di setiap render, sehingga
  // komponen yang memakai context tidak ikut render ulang tanpa perlu.
  const nilai = useMemo(() => ({ pengguna: sesi?.pengguna || null, masuk, keluar }), [sesi, masuk, keluar]);
  return <AuthContext.Provider value={nilai}>{children}</AuthContext.Provider>;
}

export function useAuth() {
  return useContext(AuthContext);
}
