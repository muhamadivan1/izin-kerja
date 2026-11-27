"""Membuat diagram BPMN proses izin kerja dan pemadaman terencana.

Satu definisi tata letak dipakai untuk menghasilkan dua berkas:
  - docs/bpmn/izin-kerja.bpmn  (bisa dibuka di Camunda Modeler / bpmn.io)
  - docs/bpmn/izin-kerja.png   (gambar untuk laporan dan README)

Jalankan dari folder proyek:  python scripts/buat_bpmn.py
Butuh: pip install pillow
"""
from pathlib import Path
from xml.sax.saxutils import escape

from PIL import Image, ImageDraw, ImageFont

KELUAR = Path(__file__).resolve().parent.parent / "docs" / "bpmn"

LANE = ["Pemohon", "Supervisor", "Petugas K3", "Manajer", "Sistem", "Pengawas"]
TINGGI_LANE = 130
X_POOL, Y_POOL = 20, 20
LEBAR_KEPALA = 30  # kolom nama pool
LEBAR_NAMA_LANE = 30
X_ISI = X_POOL + LEBAR_KEPALA + LEBAR_NAMA_LANE
LEBAR_POOL = 2540

UKURAN = {"task": (120, 70), "start": (36, 36), "end": (36, 36), "timer": (36, 36), "xor": (50, 50)}

# (id, jenis, nama, lane, x_tengah)
ELEMEN = [
    ("s1", "start", "Pekerjaan butuh pemadaman", 0, 120),
    ("t1", "task", "Susun izin: gardu, jadwal, pelaksana", 0, 240),
    ("t2", "task", "Hitung dampak & jenjang, cek bentrok", 4, 380),
    ("g1", "xor", "Bentrok dengan izin disetujui?", 4, 520),
    ("t3", "task", "Revisi izin atau geser jadwal", 0, 520),
    ("t4", "task", "Tinjau teknis dan jadwal", 1, 660),
    ("g2", "xor", "Setuju?", 1, 800),
    ("t5", "task", "Tinjau K3: JSA, APD, pengamanan", 2, 940),
    ("g3", "xor", "Setuju?", 2, 1080),
    ("g4", "xor", "Pelanggan > 1000 atau > 4 jam?", 4, 1220),
    ("t6", "task", "Tinjau dampak ke pelanggan", 3, 1360),
    ("g5", "xor", "Setuju?", 3, 1500),
    ("t7", "task", "Cek bentrok ulang, DISETUJUI, teks pemberitahuan", 4, 1640),
    ("t8", "task", "Isi checklist K3 PRA", 5, 1780),
    ("t9", "task", "Mulai pekerjaan dan pemadaman", 5, 1920),
    ("t10", "task", "Isi checklist K3 PASCA", 5, 2060),
    ("t11", "task", "Normalkan jaringan", 5, 2200),
    ("t12", "task", "Catat realisasi dan ketepatan waktu", 4, 2340),
    ("e1", "end", "Izin selesai", 4, 2470),
]
POS = {e[0]: e for e in ELEMEN}


def kotak(eid):
    _, jenis, _, lane, cx = POS[eid]
    w, h = UKURAN[jenis]
    cy = Y_POOL + lane * TINGGI_LANE + TINGGI_LANE // 2
    return cx - w // 2, cy - h // 2, w, h


def tengah(eid):
    x, y, w, h = kotak(eid)
    return x + w // 2, y + h // 2


def sisi(eid, arah):
    x, y, w, h = kotak(eid)
    cx, cy = x + w // 2, y + h // 2
    return {"kiri": (x, cy), "kanan": (x + w, cy), "atas": (cx, y), "bawah": (cx, y + h)}[arah]


def otomatis(a, b):
    """Rute siku: keluar kanan a, lalu naik/turun ke b."""
    ax, ay = sisi(a, "kanan")
    bx, by = tengah(b)
    if POS[a][3] == POS[b][3]:
        return [(ax, ay), sisi(b, "kiri")]
    masuk = sisi(b, "atas") if by > ay else sisi(b, "bawah")
    return [(ax, ay), (bx, ay), masuk]


def ke_revisi(g):
    """Penolakan: naik dari gateway ke lajur Pemohon lalu masuk sisi kanan t3."""
    gx, _ = tengah(g)
    _, y0 = tengah("t3")
    return [sisi(g, "atas"), (gx, y0), sisi("t3", "kanan")]


y4 = tengah("g4")[1]
# (id, dari, ke, label, waypoint manual atau None)
ALIRAN = [
    ("f1", "s1", "t1", "", None),
    ("f2", "t1", "t2", "", None),
    ("f3", "t2", "g1", "", None),
    ("f4", "g1", "t3", "Ya", [sisi("g1", "atas"), sisi("t3", "bawah")]),
    ("f5", "t3", "t2", "", [sisi("t3", "kiri"), (tengah("t2")[0], tengah("t3")[1]), sisi("t2", "atas")]),
    ("f6", "g1", "t4", "Tidak", None),
    ("f7", "t4", "g2", "", None),
    ("f8", "g2", "t3", "Tidak", ke_revisi("g2")),
    ("f9", "g2", "t5", "Ya", None),
    ("f10", "t5", "g3", "", None),
    ("f11", "g3", "t3", "Tidak", ke_revisi("g3")),
    ("f12", "g3", "g4", "Ya", [sisi("g3", "kanan"), (1160, tengah("g3")[1]), (1160, y4), sisi("g4", "kiri")]),
    ("f13", "g4", "t6", "Ya", [sisi("g4", "atas"), (tengah("g4")[0], tengah("t6")[1]), sisi("t6", "kiri")]),
    ("f14", "g4", "t7", "Tidak", [sisi("g4", "kanan"), sisi("t7", "kiri")]),
    ("f15", "t6", "g5", "", None),
    ("f16", "g5", "t3", "Tidak", ke_revisi("g5")),
    ("f17", "g5", "t7", "Ya", None),
    ("f18", "t7", "t8", "", None),
    ("f19", "t8", "t9", "", None),
    ("f20", "t9", "t10", "", None),
    ("f21", "t10", "t11", "", None),
    ("f22", "t11", "t12", "", None),
    ("f23", "t12", "e1", "", None),
]
ALIRAN = [(i, a, b, l, w or otomatis(a, b)) for i, a, b, l, w in ALIRAN]


# ------------------------------------------------------------------ XML BPMN
def buat_xml():
    tag = {"task": "task", "start": "startEvent", "end": "endEvent", "timer": "startEvent", "xor": "exclusiveGateway"}
    masuk = {e[0]: [] for e in ELEMEN}
    keluar = {e[0]: [] for e in ELEMEN}
    for fid, a, b, _, _ in ALIRAN:
        keluar[a].append(fid)
        masuk[b].append(fid)

    p = []
    p.append('<?xml version="1.0" encoding="UTF-8"?>')
    p.append('<bpmn:definitions xmlns:bpmn="http://www.omg.org/spec/BPMN/20100524/MODEL" '
             'xmlns:bpmndi="http://www.omg.org/spec/BPMN/20100524/DI" '
             'xmlns:dc="http://www.omg.org/spec/DD/20100524/DC" '
             'xmlns:di="http://www.omg.org/spec/DD/20100524/DI" '
             'id="Definitions_Izin" targetNamespace="https://github.com/muhamadivan1/izin-kerja">')
    p.append('  <bpmn:collaboration id="Kolaborasi">')
    p.append('    <bpmn:participant id="Pool" name="Penanganan Gangguan Distribusi (Izin Kerja)" processRef="Proses" />')
    p.append('  </bpmn:collaboration>')
    p.append('  <bpmn:process id="Proses" isExecutable="false">')
    p.append('    <bpmn:laneSet id="LaneSet">')
    for i, nama in enumerate(LANE):
        p.append(f'      <bpmn:lane id="Lane{i}" name="{escape(nama)}">')
        for e in ELEMEN:
            if e[3] == i:
                p.append(f'        <bpmn:flowNodeRef>{e[0]}</bpmn:flowNodeRef>')
        p.append('      </bpmn:lane>')
    p.append('    </bpmn:laneSet>')
    for eid, jenis, nama, _, _ in ELEMEN:
        p.append(f'    <bpmn:{tag[jenis]} id="{eid}" name="{escape(nama)}">')
        for f in masuk[eid]:
            p.append(f'      <bpmn:incoming>{f}</bpmn:incoming>')
        for f in keluar[eid]:
            p.append(f'      <bpmn:outgoing>{f}</bpmn:outgoing>')
        if jenis == "timer":
            p.append(f'      <bpmn:timerEventDefinition id="{eid}_def"><bpmn:timeCycle>R/PT30S</bpmn:timeCycle></bpmn:timerEventDefinition>')
        p.append(f'    </bpmn:{tag[jenis]}>')
    for fid, a, b, label, _ in ALIRAN:
        nama = f' name="{escape(label)}"' if label else ""
        p.append(f'    <bpmn:sequenceFlow id="{fid}"{nama} sourceRef="{a}" targetRef="{b}" />')
    p.append('  </bpmn:process>')

    p.append('  <bpmndi:BPMNDiagram id="Diagram">')
    p.append('    <bpmndi:BPMNPlane id="Plane" bpmnElement="Kolaborasi">')
    tinggi_pool = TINGGI_LANE * len(LANE)
    p.append(f'      <bpmndi:BPMNShape id="Pool_di" bpmnElement="Pool" isHorizontal="true">'
             f'<dc:Bounds x="{X_POOL}" y="{Y_POOL}" width="{LEBAR_POOL}" height="{tinggi_pool}" /></bpmndi:BPMNShape>')
    for i in range(len(LANE)):
        p.append(f'      <bpmndi:BPMNShape id="Lane{i}_di" bpmnElement="Lane{i}" isHorizontal="true">'
                 f'<dc:Bounds x="{X_POOL + LEBAR_KEPALA}" y="{Y_POOL + i * TINGGI_LANE}" '
                 f'width="{LEBAR_POOL - LEBAR_KEPALA}" height="{TINGGI_LANE}" /></bpmndi:BPMNShape>')
    for eid, jenis, _, _, _ in ELEMEN:
        x, y, w, h = kotak(eid)
        tanda = ' isMarkerVisible="true"' if jenis == "xor" else ""
        p.append(f'      <bpmndi:BPMNShape id="{eid}_di" bpmnElement="{eid}"{tanda}>'
                 f'<dc:Bounds x="{x}" y="{y}" width="{w}" height="{h}" /></bpmndi:BPMNShape>')
    for fid, _, _, _, titik in ALIRAN:
        wp = "".join(f'<di:waypoint x="{x}" y="{y}" />' for x, y in titik)
        p.append(f'      <bpmndi:BPMNEdge id="{fid}_di" bpmnElement="{fid}">{wp}</bpmndi:BPMNEdge>')
    p.append('    </bpmndi:BPMNPlane>')
    p.append('  </bpmndi:BPMNDiagram>')
    p.append('</bpmn:definitions>')
    return "\n".join(p) + "\n"


# ------------------------------------------------------------------ PNG
S = 2  # skala agar gambar tajam


def font(ukuran, tebal=False):
    nama = "DejaVuSans-Bold.ttf" if tebal else "DejaVuSans.ttf"
    for folder in ["/usr/share/fonts/truetype/dejavu/", ""]:
        try:
            return ImageFont.truetype(folder + nama, ukuran * S)
        except OSError:
            continue
    return ImageFont.load_default()


def bungkus(d, teks, f, lebar):
    kata, baris, kini = teks.split(), [], ""
    for k in kata:
        coba = (kini + " " + k).strip()
        if d.textlength(coba, font=f) <= lebar * S:
            kini = coba
        else:
            baris.append(kini)
            kini = k
    baris.append(kini)
    return baris


def teks_tengah(d, cx, cy, teks, f, lebar):
    baris = bungkus(d, teks, f, lebar)
    tinggi = f.size + 2 * S
    y0 = cy * S - tinggi * len(baris) / 2
    for i, b in enumerate(baris):
        w = d.textlength(b, font=f)
        d.text((cx * S - w / 2, y0 + i * tinggi), b, fill="#1f2421", font=f)


def panah(d, titik):
    pts = [(x * S, y * S) for x, y in titik]
    d.line(pts, fill="#333333", width=2 * S)
    (x1, y1), (x2, y2) = pts[-2], pts[-1]
    import math
    sudut = math.atan2(y2 - y1, x2 - x1)
    p = 9 * S
    a = (x2 - p * math.cos(sudut - 0.4), y2 - p * math.sin(sudut - 0.4))
    b = (x2 - p * math.cos(sudut + 0.4), y2 - p * math.sin(sudut + 0.4))
    d.polygon([(x2, y2), a, b], fill="#333333")


def buat_png(path):
    tinggi_pool = TINGGI_LANE * len(LANE)
    img = Image.new("RGB", ((X_POOL * 2 + LEBAR_POOL) * S, (Y_POOL * 2 + tinggi_pool) * S), "white")
    d = ImageDraw.Draw(img)
    f_kecil, f_lane, f_label = font(11), font(12, True), font(11, True)

    # Pool dan lane.
    d.rectangle([X_POOL * S, Y_POOL * S, (X_POOL + LEBAR_POOL) * S, (Y_POOL + tinggi_pool) * S], outline="#333", width=2 * S)
    d.line([((X_POOL + LEBAR_KEPALA) * S, Y_POOL * S), ((X_POOL + LEBAR_KEPALA) * S, (Y_POOL + tinggi_pool) * S)], fill="#333", width=2 * S)
    warna_lane = ["#fbfaf6", "#f6f8fb", "#f5faf5", "#faf5fb", "#fdf7f2", "#f4f8fa"]
    for i, nama in enumerate(LANE):
        y = Y_POOL + i * TINGGI_LANE
        d.rectangle([(X_POOL + LEBAR_KEPALA) * S, y * S, (X_POOL + LEBAR_POOL) * S, (y + TINGGI_LANE) * S],
                    fill=warna_lane[i], outline="#333", width=S)
        d.line([(X_ISI * S, y * S), (X_ISI * S, (y + TINGGI_LANE) * S)], fill="#333", width=S)
        lbl = Image.new("RGBA", (TINGGI_LANE * S, LEBAR_NAMA_LANE * S), (0, 0, 0, 0))
        ld = ImageDraw.Draw(lbl)
        w = ld.textlength(nama, font=f_lane)
        ld.text(((TINGGI_LANE * S - w) / 2, 8 * S), nama, fill="#1f2421", font=f_lane)
        lbl = lbl.rotate(90, expand=True)
        img.paste(lbl, ((X_POOL + LEBAR_KEPALA) * S, y * S), lbl)
    judul = "Izin Kerja"
    lbl = Image.new("RGBA", (tinggi_pool * S, LEBAR_KEPALA * S), (0, 0, 0, 0))
    ld = ImageDraw.Draw(lbl)
    w = ld.textlength(judul, font=f_lane)
    ld.text(((tinggi_pool * S - w) / 2, 8 * S), judul, fill="#1f2421", font=f_lane)
    lbl = lbl.rotate(90, expand=True)
    img.paste(lbl, (X_POOL * S, Y_POOL * S), lbl)

    # Aliran dulu, supaya bentuk digambar di atasnya.
    for _, _, _, label, titik in ALIRAN:
        panah(d, titik)
        if label:
            (x1, y1), (x2, y2) = titik[0], titik[1]
            lx, ly = (x1 + x2) / 2, (y1 + y2) / 2
            d.text(((lx + 4) * S, (ly - 16) * S), label, fill="#9a3412", font=f_label)

    for eid, jenis, nama, _, _ in ELEMEN:
        x, y, w, h = kotak(eid)
        cx, cy = x + w / 2, y + h / 2
        if jenis == "task":
            d.rounded_rectangle([x * S, y * S, (x + w) * S, (y + h) * S], radius=10 * S, fill="white", outline="#333", width=2 * S)
            teks_tengah(d, cx, cy, nama, f_kecil, w - 12)
        elif jenis in ("start", "timer", "end"):
            tebal = 4 if jenis == "end" else 2
            d.ellipse([x * S, y * S, (x + w) * S, (y + h) * S], fill="white", outline="#333", width=tebal * S)
            if jenis == "timer":
                d.ellipse([(x + 5) * S, (y + 5) * S, (x + w - 5) * S, (y + h - 5) * S], outline="#333", width=S)
                d.line([(cx * S, cy * S), (cx * S, (y + 9) * S)], fill="#333", width=S)
                d.line([(cx * S, cy * S), ((cx + 7) * S, cy * S)], fill="#333", width=S)
            teks_tengah(d, cx, y + h + 14, nama, f_kecil, 110)
        elif jenis == "xor":
            d.polygon([(cx * S, y * S), ((x + w) * S, cy * S), (cx * S, (y + h) * S), (x * S, cy * S)], fill="white", outline="#333", width=2 * S)
            o = 12
            d.line([((cx - o) * S, (cy - o) * S), ((cx + o) * S, (cy + o) * S)], fill="#333", width=3 * S)
            d.line([((cx - o) * S, (cy + o) * S), ((cx + o) * S, (cy - o) * S)], fill="#333", width=3 * S)
            teks_tengah(d, cx, y + h + 16, nama, f_kecil, 120)

    img.save(path)


if __name__ == "__main__":
    KELUAR.mkdir(parents=True, exist_ok=True)
    (KELUAR / "izin-kerja.bpmn").write_text(buat_xml(), encoding="utf-8")
    buat_png(KELUAR / "izin-kerja.png")
    print("Selesai:", KELUAR)
