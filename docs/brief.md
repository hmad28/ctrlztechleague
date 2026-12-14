# Brief Proyek

## Masalah
Freelancer digital (video editor, desainer, web developer) sering mengerjakan revisi di luar kesepakatan tanpa dibayar. Penyebabnya bukan tidak tahu aturan, tetapi **sungkan menagih** dan **tidak ada kontrak atau jejak tertulis**, karena transaksi biasanya terjadi lewat chat.

**Pelanggan utama:** freelancer digital perorangan yang menerima proyek lewat chat (WhatsApp/DM).

**Contoh kasus:** editor video deal Rp3 juta untuk video 1 menit dengan 2x revisi. Klien lalu minta ganti musik, ubah warna, tambah scene, dan versi vertikal. Putaran ke-5 sudah gratis.

## Bukti & Data (status)
- **BPS (Sakernas Agustus 2025)** hanya untuk konteks makro: 57,80% pekerja berstatus informal dan minim perlindungan kontrak. **Jangan** diklaim sebagai jumlah freelancer digital, karena kategori "pekerja bebas non-pertanian" juga mencakup konstruksi dan angkutan.
- **Data freelancer digital:** Sudah dirangkum di [docs/research.md](research.md) (BPS & Kemenekraf: tenaga kerja Ekonomi Kreatif naik dari 26,48 juta pada 2024 menjadi 27,40 juta pada 2025 / 18,70% tenaga kerja nasional, ~63% Gen Z & Milenial).
- **Wawancara validasi:** `TODO`, target 8–10 narasumber dan sebagian bukan teman dekat. Contoh hasil yang dicari: "x dari 10 narasumber tidak punya kontrak tertulis".

Pertanyaan wawancara inti:
1. Kapan terakhir kena revisi di luar scope, berapa jam, dan akhirnya ditagih atau tidak?
2. Kalau tidak ditagih, apa alasannya?
3. Mau tidak tagihan dikirim agen atas namamu, asal kamu approve dulu?

## Alur Kolaborasi Manusia–Agen
1. Freelancer mengunggah brief/kesepakatan awal, lalu **agen** mengekstrak scope.
2. Chat klien masuk (ditempel/diteruskan, atau dari nomor WA bisnis yang dipantau), lalu **agen** mengklasifikasikan tiap permintaan.
3. **Agen** menghitung estimasi biaya dan pergeseran deadline (tarif + Google Calendar), lalu menyusun draf *change order* dengan nada sopan.
4. **Freelancer (approval gate)** memutuskan menagih atau memberi gratis demi relasi, sekaligus memilih nada pesan.
5. Setelah disetujui, **agen** mengirim PDF + link persetujuan, mencatat respons klien, dan menjadwalkan pengingat invoice.

## Rencana Tools Agen
| Tool | Fungsi |
|---|---|
| `extract_scope` | Baca brief, lalu simpan scope terstruktur ke DB |
| `classify_request` | Label dalam/di luar/abu-abu terhadap scope |
| `estimate_cost` | Jam kerja × tarif |
| `read_calendar` | Baca beban kerja di Google Calendar untuk estimasi deadline |
| `generate_change_order_pdf` | Buat PDF change order/invoice |
| `create_approval_link` | Link "Setuju" untuk klien, respons dicatat |
| `schedule_reminder` | Pengingat invoice bertahap |

Aksi ke luar (kirim ke klien) **selalu** melewati approval freelancer.

## Keputusan Terbuka
- [x] Nama produk final: **Takar.in**
- [x] Tech stack: **SvelteKit (TS) + Tailwind CSS** (Frontend), **Go Fiber** (Backend & AI Agent), **Google Gemini API** (LLM & Tool Calling), **PostgreSQL** (Database), **`maroto` v2** (PDF) — lihat [docs/architecture.md](architecture.md).
- [ ] Integrasi WhatsApp: inti atau bonus? Jalur resmi hanya WhatsApp Cloud API (webhook, aturan template/24 jam). Library tidak resmi berisiko kena ban dan melanggar ToS. Usulan: demo inti lewat input tempel/web chat, WA sebagai tambahan.
- [ ] Pembagian peran tim

## Checklist Pengumpulan (deadline 6 Jan 2027, 23.59 WIB)
- [ ] Proposal teknis PDF (maks. 10 hal. isi, TNR 12, spasi 1,5, margin 4-3-3-3, template cover resmi)
- [ ] Repo GitHub **publik** + README 9 poin
- [ ] Aplikasi ter-*deploy*, aktif sampai 19 Jan 2027, + akun demo
- [ ] Video demo 90 detik–3 menit, satu take, ≥720p: alur inti, tool call terlihat, approval gate
- [ ] Poster 1080×1350 (4:5) + QR ke preview tanpa login
- [ ] Surat pernyataan orisinalitas (deklarasikan penggunaan alat AI)
- [ ] Semua data demo sintetis/fiktif

## Dokumen Terkait (`/docs`)
- [docs/prd.md](prd.md) — *Product Requirements Document* lengkap dengan diagram Mermaid (alur fitur, *sequence diagram* agen–backend–frontend, *state diagram*, dan ERD sinkron dengan migrasi DB).
- [docs/scope.md](scope.md) — Batas lingkup proyek (*In-Scope MVP*, *Stretch*, *Out-of-Scope*), *Definition of Done*, dan usulan pembagian peran tim.
- [docs/research.md](research.md) — Data makro BPS & Ekraf terverifikasi, analisis celah kompetitor, serta panduan + tracker wawancara 8–10 freelancer.
- [docs/architecture.md](architecture.md) — Alur *Human-in-the-Loop*, spesifikasi 7 tools agen, rancangan UI 3 kolom, skema DB, kontrak API, dan pilihan tech stack.
- [docs/ui-pages.md](ui-pages.md) — Konsep halaman website, wireframe spec, perilaku responsif Desktop–Mobile (PWA), dan checklist review untuk tim UI/UX.
