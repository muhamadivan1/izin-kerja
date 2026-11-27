# Panduan GitHub: dari Folder sampai Push

Jalankan di **Git Bash** dari dalam folder `izin-kerja`. Urutan commit sudah diuji: backend bisa di-build di setiap commit, dan test frontend lulus sejak commit 10.

## A. Persiapan (sekali per komputer, lewati bila sudah)

```bash
git config --global user.name "Muhamad Ivan Fadilah"
git config --global user.email "muhammadivan174@gmail.com"
git config --global init.defaultBranch main
```

## B. Buat repository kosong

1. https://github.com/new
2. Name: `izin-kerja`
3. Description: `Izin kerja & pemadaman terencana: Go + React, persetujuan berjenjang, cek bentrok jadwal, checklist K3 (data fiktif, portofolio)`
4. **Public**. Jangan centang README, .gitignore, atau license.
5. **Create repository**.

## C. Cek sebelum commit

```bash
cd ~/Documents/izin-kerja
go test ./...
gofmt -l .                 # harus kosong
cd frontend && npm install && npm test && cd ..
git init
```

`npm install` membuat folder `frontend/node_modules`. Folder itu sudah diabaikan `.gitignore`.

## D. Urutan commit

**Commit 1**

```bash
git add go.mod .gitignore .gitattributes .dockerignore LICENSE
git commit -m "chore: inisialisasi modul Go izin-kerja"
```

**Commit 2**

```bash
git add internal/domain/errors.go internal/domain/master.go internal/domain/jadwal.go internal/domain/izin.go
git commit -m "feat(domain): data master, jadwal, dampak, izin, persetujuan berjenjang, checklist K3"
```

**Commit 3**

```bash
git add internal/domain/domain_test.go
git commit -m "test(domain): uji mesin status, jenjang, bentrok, checklist, dan tindakan per peran"
```

**Commit 4**

```bash
git add internal/auth
git commit -m "feat(auth): token masuk HMAC-SHA256 beserta test"
```

**Commit 5**

```bash
git add internal/store
git commit -m "feat(store): penyimpanan memori dengan berkas JSON atomik"
```

**Commit 6**

```bash
git add internal/seed
git commit -m "feat(seed): master penyulang, gardu, pengguna, dan 10 izin demo fiktif"
```

**Commit 7**

```bash
git add internal/service
git commit -m "feat(service): cek bentrok, alur persetujuan, ringkasan, kalender, pemberitahuan"
```

**Commit 8**

```bash
git add internal/httpapi
git commit -m "feat(httpapi): REST API, autentikasi Bearer, CORS, dan test HTTP"
```

**Commit 9**

```bash
git add cmd
git commit -m "feat(cmd): titik masuk backend dengan graceful shutdown"
```

**Commit 10**

```bash
git add frontend/package.json frontend/package-lock.json frontend/vite.config.js frontend/.env.example frontend/src/format.js frontend/src/kalender.js frontend/test
git commit -m "feat(frontend): kerangka Vite, fungsi format WIB dan kalender beserta test"
```

**Commit 11**

```bash
git add frontend/index.html frontend/src
git commit -m "feat(frontend): halaman masuk, dasbor, daftar, form, detail, dan kalender"
```

**Commit 12**

```bash
git add .github Dockerfile render.yaml Makefile
git commit -m "ci: GitHub Actions, deploy Pages, blueprint Render, Dockerfile, Makefile"
```

**Commit 13**

```bash
git add docs/PRD.md docs/ARSITEKTUR.md docs/UML.md docs/uml docs/MODEL_DATA.md docs/API.md
git commit -m "docs: PRD, arsitektur, UML, model data, dan dokumentasi API"
```

**Commit 14**

```bash
git add docs/bpmn scripts/buat_bpmn.py
git commit -m "docs: BPMN proses izin kerja (.bpmn dan .png)"
```

**Commit 15**

```bash
git add docs/RENCANA_UJI.md docs/BELAJAR.md docs/PANDUAN_MENJALANKAN.md docs/PANDUAN_HOSTING.md docs/CATATAN_WAWANCARA.md scripts/demo.sh
git commit -m "docs: rencana uji, panduan belajar, menjalankan, hosting, dan catatan wawancara"
```

**Commit 16**

```bash
git add README.md CHANGELOG.md docs/PANDUAN_GITHUB.md
git commit -m "docs: README, CHANGELOG, dan panduan GitHub"
```

Cek:

```bash
git status
# nothing to commit, working tree clean
```

`data/`, `frontend/node_modules/`, dan `frontend/dist/` tidak boleh muncul. Ketiganya sudah diabaikan.

## E. Push

```bash
git remote add origin https://github.com/muhamadivan1/izin-kerja.git
git push -u origin main
git tag -a v1.0.0 -m "Izin Kerja v1.0.0"
git push origin v1.0.0
```

## F. Setelah push

1. **Actions** → workflow **CI** harus hijau di dua job: `backend` dan `frontend`.
2. Workflow **Deploy frontend ke GitHub Pages** akan gagal di percobaan pertama bila Pages belum diaktifkan. Ikuti [PANDUAN_HOSTING.md](PANDUAN_HOSTING.md) bagian 2, lalu jalankan ulang.
3. **About** (ikon gerigi): Website `https://muhamadivan1.github.io/izin-kerja/`, Topics: `golang`, `react`, `vite`, `rest-api`, `workflow`, `approval`, `rbac`, `portfolio`.
4. **Releases** → Draft a new release → tag `v1.0.0` → isi dari CHANGELOG → Publish.

## G. Tangkapan layar (opsional)

Simpan tangkapan layar dasbor, form dengan panel bentrok, dan kalender ke `docs/img/`, tambahkan ke README, lalu:

```bash
git add docs/img README.md
git commit -m "docs: tambah tangkapan layar"
git push
```

## H. Bila repository terlanjur berisi README dari GitHub

```bash
git pull origin main --allow-unrelated-histories
git checkout --ours README.md
git add README.md
git commit -m "chore: gabungkan README awal GitHub"
git push -u origin main
```
