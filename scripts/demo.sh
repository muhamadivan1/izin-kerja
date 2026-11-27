#!/usr/bin/env bash
# Demo API Izin Kerja dengan curl. Jalankan backend dulu: go run ./cmd/izin
# Pemakaian: bash scripts/demo.sh [alamat]   (bawaan http://localhost:8080)
set -euo pipefail
B="${1:-http://localhost:8080}/api/v1"

judul() { printf '\n\033[1;36m== %s ==\033[0m\n' "$1"; }
# ambil KUNCI: mengambil nilai string pertama dari JSON (cukup untuk demo, tanpa jq)
ambil() { grep -o "\"$1\":\"[^\"]*\"" | head -1 | cut -d'"' -f4; }
# iso DETIK: epoch → format RFC 3339 UTC
iso() { date -u -d "@$1" +%Y-%m-%dT%H:%M:%SZ; }
token() { curl -s -X POST "$B/masuk" -d "{\"pengguna_id\":\"$1\",\"sandi\":\"${DEMO_PASSWORD:-demo}\"}" | ambil token; }
post() { curl -s -X POST "$B$1" -H "Authorization: Bearer $2" ${3:+-d "$3"}; }

judul "0. Muat ulang data demo"
curl -s -X POST "$B/demo/reset"; echo

RINA=$(token U-RINA); DIMAS=$(token U-DIMAS); SARI=$(token U-SARI); HENDRA=$(token U-HENDRA)
echo "Token Rina: ${RINA:0:30}..."

# Ambil jadwal izin 0004 (PYL-01, sudah DISETUJUI) untuk membuat bentrok.
J=$(curl -s "$B/izin/$(curl -s "$B/izin?status=DISETUJUI&penyulang=PYL-01" | ambil id)")
MULAI=$(echo "$J" | ambil mulai)
T0=$(date -u -d "$MULAI" +%s)

judul "1. Rina membuat izin di PYL-01 pada jam yang sama dengan izin yang sudah disetujui"
ID=$(post /izin "$RINA" "{\"judul\":\"Demo bentrok dari skrip\",\"jenis\":\"PEMELIHARAAN_RUTIN\",\"pelaksana\":\"Regu Skrip\",\"penyulang_id\":\"PYL-01\",\"gardu_id\":[\"GD-01A\"],\"mulai\":\"$(iso $T0)\",\"selesai\":\"$(iso $((T0 + 7200)))\"}" | ambil id)
echo "Izin baru: $ID"

judul "2. Ajukan → harus 409 JADWAL_BENTROK"
post "/izin/$ID/ajukan" "$RINA"; echo

judul "3. Geser 1 hari, tambah 4 gardu (pelanggan > 1000 → butuh manajer), lalu ajukan"
BARU=$(iso $((T0 + 86400)))
SELESAI=$(iso $((T0 + 86400 + 10800)))
curl -s -X PUT "$B/izin/$ID" -H "Authorization: Bearer $RINA" \
  -d "{\"judul\":\"Demo dari skrip\",\"jenis\":\"PEMELIHARAAN_RUTIN\",\"pelaksana\":\"Regu Skrip\",\"penyulang_id\":\"PYL-01\",\"gardu_id\":[\"GD-01A\",\"GD-01B\",\"GD-01C\",\"GD-01D\"],\"mulai\":\"$BARU\",\"selesai\":\"$SELESAI\"}" \
  | sed -n 's/.*"jenjang_dibutuhkan":\(\[[^]]*\]\).*/jenjang: \1/p'
post "/izin/$ID/ajukan" "$RINA" | sed -n 's/.*"status":"\([A-Z]*\)".*/status: \1/p'

judul "4. Sari (K3) mencoba mendahului SPV → 403"
post "/izin/$ID/putuskan" "$SARI" '{"keputusan":"SETUJU"}'; echo

judul "5. Dimas → Sari → Hendra menyetujui berurutan"
for T in "$DIMAS" "$SARI" "$HENDRA"; do
  post "/izin/$ID/putuskan" "$T" '{"keputusan":"SETUJU"}' | sed -n 's/.*"status":"\([A-Z]*\)".*/status: \1/p'
done

judul "6. Teks pemberitahuan pelanggan"
curl -s "$B/izin/$ID/pemberitahuan" | sed 's/\\n/\n/g'
echo
