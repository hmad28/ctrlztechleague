# Konsep Halaman Website & Wireframe Spec — Takar.in

Dokumen ini disusun sebagai acuan desain **UI/UX di Figma** dan **implementasi Frontend Web App Responsif (+ PWA)** oleh tim **ctrlz**. Seluruh struktur halaman dirancang agar memenuhi dua kebutuhan sekaligus:
1. **Nyaman untuk Freelancer di Desktop & HP:** Workspace 3 kolom di layar lebar dan navigasi tab bawah (*app-like*) di layar HP.
2. **Siap Demo & Penjurian Lomba:** Pengunjung/juri yang membuka URL produksi atau scan QR dari Poster bisa mencoba alur lengkap **tanpa login** dalam < 10 detik.

---

## 1. Peta Situs (*Sitemap*) & Alur Navigasi Utama

```mermaid
flowchart TD
    LAND["/ — Beranda / Landing Page (Tanpa Login)"] -->|1-Klik Demo Skenario| WS["/projects/[id] — Workspace 3 Kolom (Inti)"]
    LAND -->|Masuk Akun| LOGIN["/login — Login & 1-Klik Akun Demo"]
    LOGIN -->|Berhasil Masuk| LIST["/projects — Dashboard & Daftar Proyek"]
    LAND -->|Langsung ke Dashboard Demo| LIST
    LIST -->|Bell Icon Header| NOTIF["Drawer Notifikasi (Reminder & Status Klien)"]
    LIST -->|Atur Standar Jasa| RATE["/rate-cards — Setup Rate Card & Identitas Studio"]
    LIST -->|Klik Proyek| WS
    LIST -->|"+ Proyek Baru (extract_scope)"| ONBOARD["/projects/new — Ekstraksi Scope"]
    RATE -->|Auto-fill saat Buat Proyek| ONBOARD
    ONBOARD -->|Scope Dikonfirmasi| WS
    WS -->|Override Rate Card, Kalender & WA| SETTINGS["Drawer /projects/[id]/settings"]
    WS -->|Approve & Buat Change Order| OUT["Panel Output: PDF + Link /approve/:token + wa.me"]
    OUT -->|Klien Buka Link dari WA| APPROVE["/approve/[token] — Halaman Persetujuan Klien (Tanpa Login)"]
```

### Struktur App Shell (Setelah Masuk Dashboard)
- **Top Navbar (Desktop & Mobile):** Logo **Takar.in** | Menu: **Dashboard** (`/projects`), **Rate Card** (`/rate-cards`) | Kanan: **Bell Icon Notifikasi** (dengan *badge* jumlah belum dibaca) + Badge Akun / *Demo Mode*.

---

## 2. Prinsip Layout & Responsivitas (Desktop ↔ Mobile App Feel)

| Ukuran Layar | Pola Layout Utama | Tujuan UX |
|---|---|---|
| **Desktop (`>= 1280px`)** | **3 Kolom Berdampingan** di `/projects/[id]` (`Scope & Chat` 34% \| `Agent Trace` 30% \| `Approval Gate` 36%) | Menunjukkan kolaborasi manusia–AI dalam satu pandangan saat demo & kerja di laptop. |
| **Tablet (`768px–1279px`)** | **2 Kolom + Drawer** (`Chat` di kiri, `Approval Gate` di kanan, `Agent Trace` via toggle drawer/panel atas) | Menghindari kolom yang terlalu sempit dan teks terpotong. |
| **Mobile (`< 768px`, PWA)** | **Single View + Bottom Tab Bar** (`[1] Chat` \| `[2] Agent Trace` + badge \| `[3] Approval` + badge) | Memberi pengalaman seperti *mobile app* saat dibuka di HP tanpa harus bikin aplikasi Android/iOS terpisah. |

**Catatan Desain untuk Tim UI/UX:**
- **Palet Warna Bebas Sepenuhnya:** Tidak ada ketentuan warna di dokumen ini—tim UI/UX bebas menentukan *color palette*, tema (*light/dark*), dan gaya visual utama produk.
- **Kebutuhan Fungsional Pembeda Status:** Pastikan saja pembeda antar status `IN_SCOPE`, `GRAY_AREA`, `OUT_OF_SCOPE`, serta blok `APPROVAL GATE` terlihat jelas dan kontras (melalui kombinasi warna pilihan tim UI/UX, ikon, dan label *badge*).

---

## 3. Konsep Detail Per Halaman

**Ringkasan Jumlah Desain yang Dibutuhkan dari Tim UI/UX:**
- **6 Halaman Utama:** `/` (Beranda/Landing + Demo 1-Klik), `/login` (Masuk + 1-Klik Akun Demo), `/projects` (Dashboard Proyek), `/rate-cards` (Setup Rate Card & Identitas Studio), `/projects/new` (Wizard Ekstraksi Scope), `/projects/[id]` (Workspace 3 Kolom + versi Mobile 3 Tab), dan `/approve/[token]` (Halaman Persetujuan Klien). *(Catatan: `/login` dan `/rate-cards` perlu ditambahkan ke `frontend/src/routes`).*
- **2 Drawer/Overlay Ringan:** **Drawer Notifikasi** (dari Bell Icon di header dashboard) + **Drawer Settings Proyek** (override per proyek).
- **Catatan untuk Halaman `/projects/[id]`:** Disarankan membuat versi **Desktop** (3 kolom) dan **Mobile** (3 tab bawah), plus 1 tampilan **state sesudah Approve** (output PDF + link + `wa.me`).

---

### Halaman 1: Landing Page & 1-Klik Demo (`/`)
**Target Pengguna:** Juri Tech League, pengunjung dari QR Poster, dan freelancer baru.  
**Tujuan:** Dalam 5 detik pengunjung paham masalah *sungkan menagih*, bisa melihat fitur utama Takar.in, lalu memilih **coba demo langsung tanpa login** atau **masuk ke akun/dashboard**.

**Susunan Section (Dari Atas ke Bawah):**
1. **Top Navbar Minimalis:** Logo **Takar.in** (tim ctrlz), tautan ringkas (*Alur Kerja*, *7 Tools Agen*), CTA kanan: **Masuk** (`/login`) & **Coba Demo Gratis**.
2. **Hero Section:**
   - **Headline:** Fokus pada menghentikan revisi gratis di chat klien tanpa merusak relasi.
   - **Subheadline:** Penjelasan singkat alur: atur rate card → agen baca brief → pantau chat → hitung biaya & jadwal → tunggu klik **Setuju** dari kamu sebelum apa pun dikirim.
   - **2 Tombol Utama (CTA):**
     - Primary: **Coba Demo Interaktif (Tanpa Login)** → langsung buka `/projects/demo-video-editor`.
     - Secondary: **Masuk ke Dashboard** → ke `/login` (atau langsung `/projects` untuk sesi demo).
   - **Kartu Pilih Skenario Demo Cepat (3 Preset Sintetis):**
     1. *Video Editor* — Deal Rp3jt, jatah 2x revisi (skenario klien minta tambah scene + format vertikal).
     2. *Web Developer* — Deal Rp5jt, landing page 5 section (skenario klien minta tambah halaman admin/login).
     3. *Desainer Grafis* — Deal Rp1,5jt, 3 konsep feed IG (skenario klien minta ubah konsep total di putaran akhir).
3. **Visualisasi Alur 4 Langkah (*Human–AI Collaboration*):**
   - Step 1: Ekstrak Scope → Step 2: Deteksi di Chat → Step 3: Cek Tarif & Kalender → Step 4: **Approval Gate Manusia** → PDF + Link Klien.
4. **Sorotan Keunggulan 7 Tools Agen:** Ringkasan 3 pilar dari [scope.md](scope.md) agar pengunjung paham ini *Agentic AI* sejati, bukan chatbot biasa.
5. **Footer:** Nama tim **ctrlz** — Tech League 2026 (GDGoC IPB) + catatan seluruh data demo bersifat sintetis/fiktif.

**State Khusus:** Jika server sedang sibuk saat klik demo, tampilkan loading state ringan dengan label skenario yang sedang dibuka.

---

### Halaman 2: Login & Akses Cepat Demo (`/login`)
**Target Pengguna:** Freelancer yang ingin masuk ke dashboard pribadinya, serta juri yang menguji alur autentikasi.  
**Prinsip Wajib:** Halaman ini **tidak boleh menghalangi** akses demo QR Poster (jalur 1-klik demo tetap tersedia di `/` dan di halaman ini).

**Elemen Halaman:**
- Form Login sederhana (Email & Password).
- Tombol menonjol: **"Masuk sebagai Akun Demo Freelancer (1-Klik)"** yang langsung mengisi sesi demo dan mengarahkan ke `/projects`.
- Tautan kembali ke Beranda (`/`).

---

### Halaman 3: Dashboard, Notifikasi, Setup Rate Card & Ekstraksi Scope (`/projects`, `/rate-cards`, `/projects/new`)
**Target Pengguna:** Freelancer yang membuka satu atau beberapa jenis jasa dan mengelola beberapa klien aktif.

#### A. `/projects` (Dashboard Utama + Drawer Notifikasi)
- **Header & Drawer Notifikasi (Bell Icon — Tersedia di Semua Halaman Dashboard):**
  - **Bell Icon** di kanan atas navbar dengan badge angka *unread*.
  - Saat diklik, membuka **Dropdown / Slide-over Drawer Notifikasi** berisi 3 tipe event utama:
    1. **Keputusan Klien (`/approve/:token`):** *"PT Nusantara menyetujui Change Order CO-2026-001 (Rp600.000)"* → klik langsung buka Workspace proyek terkait.
    2. **Pengingat Terjadwal (`schedule_reminder`):** *"Pengingat H+3 untuk CO-2026-001 siap disetujui & dikirim via WA"* → tombol cepat *Tinjau & Kirim*.
    3. **Deteksi Scope Creep Baru:** *"Pesan baru di Proyek Video Company Profile terdeteksi OUT_OF_SCOPE"* → klik langsung menuju Approval Gate.
  - Tombol *"Tandai semua sudah dibaca"* dan filter ringkas (*Semua* | *Butuh Tindakan*).
- **Summary Strip Atas (3 Metrik):**
  - *Proyek Aktif* (mis. `3 Proyek`)
  - *Permintaan Di Luar Scope Terdeteksi* (mis. `4 Item`)
  - *Potensi Pendapatan Diselamatkan (Revenue Protected)* (mis. `Rp1.850.000`)
- **Daftar Kartu Proyek:** Judul proyek, nama klien, kategori jasa & Rate Card aktif, progress bar kuota revisi (mis. `2/2 Terpakai`), badge status (mis. `1 Menunggu Approval`), dan tombol **Buka Workspace**.
- **Tombol `+ Proyek Baru`** & pintasan **Atur Rate Card** di kanan atas.

#### B. `/rate-cards` (Master Data, Identitas Studio & Standar Rate Card per Jasa)
Freelancer mengatur master data sekali di awal (dengan **Standar Rekomendasi** bawaan agar tetap instan):
- **Identitas Freelancer / Studio (Untuk Kop PDF & WA):** Nama Freelancer/Studio, Nomor WhatsApp pribadi/bisnis, dan catatan syarat pembayaran standar (mis. *"DP 50% / Pelunasan H+3 setelah approval"*).
- **Kartu Rate Card per Jasa** (bisa lebih dari 1 jasa, mis. *Video Editing*, *Web Landing Page*, *Desain Konten*) + Mode Hitung:
  - **Persentase Bobot Proyek (*Default Indonesia*):** atur persentase tambahan dari nilai kontrak awal untuk tingkat **Ringan** (mis. `10%`), **Sedang** (mis. `20%`), dan **Berat** (mis. `40%`).
  - **Nominal Tetap per Bobot (*Flat Tier*):** atur nominal rupiah tetap untuk **Ringan**, **Sedang**, **Berat**.
  - **Lama Pengerjaan (*Harian / Per Jam*):** tarif jika pekerjaan dihitung berdasarkan durasi kerja.
- **Kalender Beban Kerja Default (`read_calendar`):** Status koneksi Google Calendar + jadwal sibuk default untuk simulasi demo.
- **Tombol `+ Tambah Jasa`** & **1-Klik Reset ke Standar Industri**.

#### C. `/projects/new` (Wizard 2 Langkah untuk Tool `extract_scope`)
- **Langkah 1 — Input Kesepakatan Awal:**
  - Pilih **Jasa / Rate Card** (otomatis memakai standar gaji freelancer tersebut, dengan opsi *override* khusus klien ini jika perlu).
  - Input Nama Proyek, Nama Klien, Nomor WhatsApp Klien *(opsional, untuk tombol `wa.me`)*, **Nilai Kontrak Awal** (mis. `Rp3.000.000`), & Deadline Awal.
  - Textarea besar: **"Tempel Chat Deal Awal / Brief Proyek"** (atau upload `.txt`/`.pdf` brief sederhana) + tombol contoh teks cepat.
  - CTA: **Ekstrak Scope dengan Agen AI** (`extract_scope`).
- **Langkah 2 — Verifikasi Manusia Sebelum Kunci Scope:**
  - Menampilkan hasil ekstraksi AI dalam bentuk yang bisa diedit langsung:
    - Daftar *Deliverables* (chip/list yang bisa ditambah/hapus).
    - Angka **Kuota Revisi Maksimal** (stepper +/-).
    - Daftar **Hal di Luar Kesepakatan (*Exclusions*)**.
  - CTA Final: **Simpan & Mulai Pantau Chat** → masuk ke `/projects/[id]`.

**States UI:**
- *Empty State (belum ada proyek):* Tampilkan ajakan buat proyek pertama + tombol *"Muat Proyek Demo Sintetis"*.
- *Loading Ekstraksi:* Indikator `Agen sedang memanggil tool extract_scope...`.

---

### Halaman 4: Workspace Utama 3 Kolom (`/projects/[id]`) — *Bintang Utama Aplikasi*
Halaman ini adalah pusat interaksi selama video demo dan penilaian juri.

```
+---------------------------------------------------------------------------------------------------+
| HEADER: Proyek Video Company Profile | Klien: PT Nusantara (Fiktif) | Revisi: [2/2 Habis] | Scope |
+----------------------------------+------------------------------+---------------------------------+
| KOLOM 1: SCOPE & CHAT MONITOR    | KOLOM 2: AGENT TRACE         | KOLOM 3: APPROVAL GATE          |
|----------------------------------|------------------------------|---------------------------------|
| [Ringkasan Scope - Collapsible]  | Timeline Tool Calling Agen:  | (!) MENUNGGU PERSETUJUAN KAMU   |
| - 1 Video 60dtk, maks 2x revisi  |                              | Belum ada pesan terkirim        |
| - Rate Card: Video Edit (20% M)  | [1] classify_request [Done]  |                                 |
|                                  |  -> OUT_OF_SCOPE (94%)       | Ringkasan Tambahan:             |
| Stream Chat Klien:               |  -> Melanggar batas 2x rev   | - Bobot: Sedang (20% x Rp3jt)   |
| [Klien]: "Mas sekalian tambah   |                              | - Estimasi: ±1 hari (Rp600.000) |
|  versi vertical Reels + 2 scene" | [2] estimate_cost [Done]     | - Deadline baru: 18 Des (+2 hr) |
|  Badge: [OUT_OF_SCOPE]           |  -> Sedang (20%) = Rp600rb   |                                 |
|                                  |  -> Durasi kerja: ~4 jam     | Pilih Nada Pesan:               |
|                                  |                              | (o) Sopan & Hangat              |
|----------------------------------| [3] read_calendar [Done]     | ( ) Profesional Netral          |
| Simulasi Cepat:                  |  -> Sumber: Jadwal Proyek    | ( ) Tegas                       |
| [Revisi Warna] [Tambah Reels]    |  -> Bentrok tgl 16-17 Des    |                                 |
|                                  |  -> Usulan baru: 18 Des      | [Textarea Draf Pesan - Editable]|
| [Input: Tempel / Ketik Chat WA]  |                              |                                 |
|                     [Analisis ->]| [4] Approval Gate [WAITING]  | [ Setujui & Buat Change Order ] |
|                                  |  -> Menunggu keputusan user  | [ Gratiskan Demi Relasi ]       |
|                                  |                              | [ Minta Klarifikasi ]           |
+----------------------------------+------------------------------+---------------------------------+
```

#### Detail Komponen per Kolom:
1. **Kolom 1 — Scope Snapshot & Chat Monitor:**
   - **Kartu Scope Ringkas (Collapsible):** Menampilkan deliverables, kuota revisi (`terpakai / maksimal`), nilai kontrak + aturan **Rate Card** aktif, dan tombol kecil *Lihat Detail Brief*.
   - **Stream Chat:** Setiap pesan klien memiliki badge status hasil `classify_request` (`IN_SCOPE` / `GRAY_AREA` / `OUT_OF_SCOPE`) dan label sumber (`Web Demo` / `Tempel WA` / `WA Cloud API`).
   - **Panel Input Bawah:**
     - **3 Tombol Simulasi Cepat (Demo Chips):** Contoh pesan *In-Scope*, *Abu-abu*, dan *Out-of-Scope* agar juri tinggal klik tanpa perlu mengetik panjang.
     - **Textarea + Tombol "Kirim & Analisis":** Untuk menempelkan (*paste*) chat WhatsApp klien yang sebenarnya.

2. **Kolom 2 — Agent Trace (Transparansi Tool Calls):**
   - Menampilkan langkah demi langkah tool yang dipanggil agen secara kronologis (`step_order`).
   - Setiap kartu tool dapat diklik (*expand/collapse*) untuk melihat ringkasan input & output JSON yang rapi (memenuhi syarat video demo: *"tool call terlihat jelas"*).
   - Pada langkah terakhir sebelum dikirim, selalu muncul status **`WAITING HUMAN APPROVAL`** agar terlihat jelas bahwa agen menahan diri.

3. **Kolom 3 — Approval Gate & Output Change Order:**
   - **State 1 — Idle (Belum ada permintaan *out-of-scope*):** Menampilkan panduan singkat / log keputusan sebelumnya.
   - **State 2 — Pending Approval (Untuk item `OUT_OF_SCOPE` / `GRAY_AREA`):**
     - Kartu peringatan visual bahwa **tidak ada yang dikirim otomatis**.
     - Field biaya tambahan (bisa diedit manual jika freelancer mau kasih diskon) & usulan tanggal deadline baru.
     - Selector **Nada Pesan** (`Sopan & Hangat`, `Profesional Netral`, `Tegas`) yang langsung memperbarui teks di textarea draf pesan.
     - **3 Tombol Keputusan:**
       1. `Setujui & Buat Change Order` → memicu `generate_change_order_pdf`, `create_approval_link`, `schedule_reminder`.
       2. `Gratiskan Demi Relasi (Goodwill)` → menandai revisi sebagai *complimentary*, mencetak draf pesan sopan yang menegaskan ini bonus khusus, tanpa menerbitkan invoice.
       3. `Minta Klarifikasi` → (muncul utama untuk `GRAY_AREA`) menyiapkan pertanyaan spesifik ke klien sebelum menentukan biaya.
   - **State 3 — Approved / Output Siap Kirim:**
     - Nomor dokumen *Change Order* (mis. `CO-2026-001`) + badge status respons klien (`Menunggu Klien` / `Disetujui Klien` / `Perlu Diskusi`).
     - Tombol **Unduh / Preview PDF Change Order**.
     - Kotak **Link Persetujuan Klien (`/approve/:token`)** dengan tombol *Copy Link* + *Buka Halaman Klien*.
     - Tombol aksi **Kirim via WhatsApp (`wa.me`)** yang langsung membuka chat WA klien dengan draf pesan + link sudah terisi otomatis *(plus indikator kirim Cloud API jika adapter aktif)*.
     - **Daftar Pengingat Terjadwal (`schedule_reminder`):** Baris jadwal `H+1`, `H+3`, `H+7` beserta pratinjau draf pesan pengingat dan toggle *Batalkan / Tandai Lunas*.

---

### Halaman 5: Halaman Persetujuan Publik Klien (`/approve/[token]`)
**Target Pengguna:** Klien dari freelancer (dibuka dari link WA atau QR Poster **tanpa login**).  
**Desain Wajib:** *Mobile-First* (maksimal lebar baca `640px` di tengah layar agar enak dilihat di HP maupun desktop), bersih, resmi, dan bebas jargon teknis AI.

**Elemen Halaman:**
1. **Header Resmi:** Nama Freelancer/Studio, Nomor Dokumen (`CO-2026-001`), Tanggal Terbit, dan Status Saat Ini (`Menunggu Persetujuan Anda`).
2. **Kotak Konteks Proyek:** Nama proyek & ringkasan kesepakatan awal (kuota revisi & deadline awal) supaya klien ingat batas awal.
3. **Detail Perubahan (*Change Order*):**
   - Permintaan tambahan dari chat.
   - Rincian estimasi waktu kerja & **Biaya Tambahan** (ditampilkan jelas).
   - **Penyesuaian Deadline** (`Tanggal Lama → Tanggal Baru`).
4. **Tombol Preview / Unduh PDF Resmi** (`change-order.pdf`).
5. **Area Keputusan Klien:**
   - Input opsional: *Catatan untuk freelancer*.
   - Primary CTA: **Setuju dengan Tambahan Biaya & Deadline**.
   - Secondary CTA: **Minta Diskusi / Belum Setuju**.
6. **Confirmation State (Setelah Klien Klik):**
   - Tampilan tanda terima ringkas: *"Persetujuan tercatat pada [Tanggal & Jam WIB]"*, lengkap dengan tombol unduh ulang PDF. Status di Workspace Kolom 3 milik freelancer langsung ikut berubah menjadi `Disetujui Klien`.

**State Khusus:** Jika token tidak ditemukan/kedaluwarsa, tampilkan halaman 404 ramah dengan instruksi menghubungi freelancer.

---

### Halaman 6: Pengaturan Proyek, Kalender & WhatsApp (`/projects/[id]/settings` atau Drawer)
Bisa dibuat sebagai **Drawer/Modal** dari tombol pengaturan di Header Workspace agar alur tidak keluar dari konteks:
- **Edit Scope & Rate Card Proyek:** Ubah aturan bobot (*Ringan/Sedang/Berat*), nilai kontrak, atau kuota revisi jika ada penyesuaian khusus di tengah proyek.
- **Kalender Beban Kerja (`read_calendar`):**
  - Toggle/status koneksi **Google Calendar** (atau daftar slot jadwal sibuk sintetis untuk simulasi demo agar juri bisa melihat alasan kenapa agen menggeser deadline).
- **Kanal WhatsApp:**
  - Pengisian nomor WhatsApp klien untuk tombol `wa.me`.
  - Status **Mode Co-Pilot (Aktif)** dan informasi konfigurasi **Meta Cloud API Webhook** *(Stretch)*.

---

## 4. Checklist Review untuk Tim UI/UX (Raffi & Tim)

Mohon dicek & disepakati sebelum mulai membuat *high-fidelity mockup* di Figma:
1. **Navigasi Mobile Workspace:** Apakah pola **Bottom Tab Bar 3 Tab** (`Chat` | `Agent Trace` | `Approval Gate`) di layar HP sudah paling nyaman dan tidak membuat pengguna bingung?
2. **Penonjolan Visual Approval Gate:** Bagaimana desain kartu *Approval Gate* agar terasa jelas bedanya antara **"AI baru mengusulkan"** vs **"Sudah resmi disetujui & siap dikirim ke klien"**?
3. **Drawer Notifikasi & Halaman Rate Card:** Apakah panel notifikasi (Bell Icon) dan halaman `/rate-cards` sudah terasa ringkas, intuitif, dan bebas kesan ERP yang berat?
4. **Komponen Nada Pesan:** Apakah 3 pilihan nada (*Sopan & Hangat*, *Profesional Netral*, *Tegas*) dibuat bentuk *segmented control / pills* di atas textarea draf pesan?
5. **Identitas Visual, Palet Warna & Poster:** Penentuan penuh palet warna produk (brand, surface, status badge) oleh tim UI/UX, tipografi yang terbaca rapi di nominal rupiah (`tabular-nums`), dan desain halaman `/` supaya tampil meyakinkan saat QR Poster `1080×1350` di-scan juri.
6. **Microcopy Indonesia:** Memastikan seluruh label tombol, status *badge*, dan pesan contoh terasa natural untuk freelancer Indonesia (bukan terjemahan kaku bahasa Inggris).
