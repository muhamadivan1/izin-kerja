// CATATAN BELAJAR REACT: CUSTOM HOOK
// Custom hook adalah fungsi berawalan "use" yang memakai hook lain.
// useData membungkus pola umum "ambil data → tampilkan loading → tampilkan
// hasil atau error", supaya setiap halaman tidak menulis ulang kodenya.
import { useCallback, useEffect, useState } from "react";

export function useData(ambil, ketergantungan) {
  const [data, setData] = useState(null);
  const [galat, setGalat] = useState(null);
  const [memuat, setMemuat] = useState(true);
  const [versi, setVersi] = useState(0);

  // muatUlang dipanggil setelah aksi (misal setelah menyetujui izin).
  const muatUlang = useCallback(() => setVersi((v) => v + 1), []);

  useEffect(() => {
    let batal = false; // cegah setState setelah komponen ditutup
    setMemuat(true);
    ambil()
      .then((d) => !batal && (setData(d), setGalat(null)))
      .catch((e) => !batal && setGalat(e))
      .finally(() => !batal && setMemuat(false));
    return () => {
      batal = true; // fungsi "cleanup" dijalankan saat efek diganti/dilepas
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [...ketergantungan, versi]);

  return { data, galat, memuat, muatUlang, setData };
}
