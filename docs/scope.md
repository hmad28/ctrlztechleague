# Penentuan Scope Proyek — Revisi-Kasir

Dokumen ini mengunci batas lingkup proyek (*project scope*) tim **ctrlz** untuk **Tech League 2026 (GDGoC IPB — Software Development)** dengan tema *Agentic Era: Human-AI Collaboration in the Digital Economy*, agar produk selesai tepat waktu sebelum deadline **6 Januari 2027**, mudah didemokan, dan kuat di aspek *agentic tool-calling* + *human-in-the-loop*.

---

## 1. Visi Produk & Fokus Pengguna
- **Pengguna utama:** Freelancer digital perorangan di Indonesia (video editor, desainer grafis, web/app developer, social media/content creator) yang bertransaksi langsung lewat chat (WhatsApp/DM) tanpa kontrak formal atau platform *escrow*.
- **Masalah yang diselesaikan:** Bukan sekadar "klien nakal", melainkan **sungkan menagih** karena tidak ada dokumentasi kesepakatan awal di awal proyek dan negosiasi terjadi di chat santai.
- **Pernyataan nilai inti:** Agen AI yang memantau permintaan klien, mengklasifikasikan apakah permintaan masuk scope atau *scope creep*, menghitung dampak biaya dan deadline secara objektif, lalu menyiapkan draf *change order* PDF + link persetujuan klien—**tetapi tidak pernah mengirim apa pun ke klien tanpa persetujuan freelancer (*Approval Gate*)**.

---

## 2. Batas Scope: In-Scope (MVP Wajib) vs Stretch vs Out-of-Scope

Agar tim tidak terjebak membangun fitur yang terlalu luas (*over-engineering*) sebelum **6 Januari 2027**, scope dibagi menjadi tiga lapisan ketat:

### A. In-Scope — MVP Wajib (Harus Jadi & Teruji untuk Demo & Preliminary)
Semua fitur di bawah ini membentuk alur *end-to-end* yang wajib berjalan mulus dengan data sintetis/fiktif saat penjurian:

1. **Setup Rate Card per Jasa & Ekstraksi Scope (`extract_scope`)**
   - Freelancer dapat mengatur **Rate Card** sesuai jasa yang dibuka (mis. *Video Editing*, *Web Development*, *Desain Grafis*) dengan pilihan aturan biaya berdasarkan **bobot pekerjaan** (*Ringan*, *Sedang*, *Berat* — persentase dari nilai kontrak atau nominal tetap) dan/atau **lama pengerjaan** (harian/per jam), lengkap dengan *preset* default agar langsung siap pakai saat demo.
   - Input teks brief / kesepakatan chat awal proyek (atau upload PDF/teks brief sederhana), memilih Rate Card jasa terkait, nilai kontrak awal, serta kuota revisi awal.
   - Agen mengekstrak struktur scope (daftar *deliverable*, format output, kuota revisi tersisa, deadline awal, nilai kontrak) dan menyimpannya ke database.
   - Freelancer dapat mengedit/mengonfirmasi hasil ekstraksi scope sebelum monitoring dimulai.

2. **Simulasi / Input Chat Klien & Deteksi Scope Creep (`classify_request`)**
   - Antarmuka *Chat Monitor* mendukung mode **Co-Pilot**: menempelkan/meneruskan isi chat WhatsApp klien atau menjalankan pesan simulasi di web chat agar demo selalu reliabel tanpa bergantung pada API eksternal.
   - Agen membaca histori scope + kuota revisi tersisa, lalu mengklasifikasikan setiap pesan permintaan baru ke dalam 3 status:
     - `IN_SCOPE` (masih sesuai kesepakatan & kuota revisi masih ada)
     - `GRAY_AREA` (ambigu, butuh konfirmasi freelancer apakah ditagih atau dianggap termasuk)
     - `OUT_OF_SCOPE` (*scope creep* / revisi melebihi kuota / deliverable baru)
   - Menyertakan alasan singkat merujuk ke poin kesepakatan awal (*traceability*).

3. **Estimasi Biaya Berbasis Rate Card & Pergeseran Deadline (`estimate_cost` + `read_calendar`)**
   - Untuk permintaan `OUT_OF_SCOPE` atau `GRAY_AREA`, agen menilai **bobot kompleksitas** (*Ringan / Sedang / Berat*) dan **estimasi lama pengerjaan** (jam/hari kerja).
   - Backend menghitung nominal biaya secara deterministik sesuai **Rate Card proyek** (persentase nilai kontrak per bobot, nominal tetap per bobot, atau tarif lama pengerjaan).
   - Agen mengecek jadwal beban kerja (*calendar slots* — integrasi Google Calendar API dengan *fallback* kalender jadwal sintetis di DB jika token/OAuth belum terhubung saat demo juri) berdasarkan estimasi lama pengerjaan untuk menghitung usulan pergeseran tanggal selesai yang realistis.

4. **Approval Gate — Human-in-the-Loop (Fitur Pembeda Utama)**
   - **Aturan mutlak:** Agen **dilarang keras** mengirim tagihan atau pesan penolakan/addendum ke klien secara otomatis.
   - Dashboard menampilkan **Agent Trace** (langkah tool call apa saja yang dijalankan agen secara transparan) + panel **Approval Gate** bagi freelancer untuk memilih salah satu keputusan:
     1. **Setujui & Tagih (*Approve & Bill*):** Pilih nada pesan (*Sopan & Hangat*, *Profesional Netral*, atau *Tegas*), tinjau/edit draf pesan + nominal + deadline baru, lalu eksekusi pembuatan PDF & link persetujuan.
     2. **Gratis Demi Relasi (*Waive / Goodwill*):** Tandai sebagai *complimentary* (gratis sebagai bonus menjaga relasi klien), tetap catat di log proyek agar klien tahu itu pengecualian, dan tidak menerbitkan tagihan.
     3. **Minta Klarifikasi (*Ask Clarification*):** Siapkan draf pertanyaan balik untuk item `GRAY_AREA` sebelum memutuskan biaya.

5. **Pembuatan Change Order PDF, Link Persetujuan & Kirim via WhatsApp (`generate_change_order_pdf` + `create_approval_link`)**
   - Setelah freelancer menekan **Approve**, agen menghasilkan dokumen PDF *Change Order / Addendum* berisi ringkasan kesepakatan awal, detail permintaan tambahan, biaya tambahan, dan estimasi deadline baru.
   - Menghasilkan **tautan publik unik tanpa login** (`/approve/:token`) agar klien bisa membuka ringkasan, mengunduh PDF, dan menekan tombol **"Setuju dengan Tambahan Biaya & Deadline"** (atau *"Tolak / Diskusikan Ulang"*). Status persetujuan klien tercatat dengan *timestamp* sebagai jejak tertulis.
   - Menyediakan tombol **Kirim via WhatsApp (`wa.me` deep link)** yang langsung membuka chat WA klien dari HP/Web pribadi freelancer dengan draf pesan sopan + link `/approve/:token` sudah terisi otomatis (tanpa melanggar ToS atau memaksa klien pindah nomor).

6. **Penjadwalan Pengingat Bertahap (`schedule_reminder`)**
   - Jika *change order* yang sudah disetujui klien belum ditandai lunas, agen menjadwalkan pengingat tindak lanjut (H+1, H+3, H+7) dalam antrean/log reminder (draf pesan tetap tampil untuk disetujui sebelum dikirim).

---

### B. Stretch Goals — Nilai Tambah (Dikerjakan HANYA Jika MVP Sudah Stabil)
1. **Adapter Meta WhatsApp Business Cloud API (Resmi):**
   - **Inbound:** Webhook `POST /api/webhooks/whatsapp` menerima pesan klien masuk ke nomor WA Business API / Meta Test Number dan langsung memasukkannya ke *Chat Monitor* + memicu analisis agen.
   - **Outbound (Tetap lewat Approval Gate):** Setelah freelancer klik Approve, backend mengirim pesan + PDF/link `/approve/:token` via Cloud API (mematuhi aturan **24-hour customer service window**; untuk `schedule_reminder` di luar 24 jam menggunakan *Message Template* yang disetujui Meta, serta memperhatikan batas Sandbox *Test Number* maks. 5 nomor penerima terverifikasi).
2. **Integrasi Google Calendar OAuth Nyata:** Membaca slot sibuk dari Google Calendar akun demo secara langsung.
3. **Export Ringkasan Riwayat Proyek:** Rekap total pendapatan yang "diselamatkan" dari *scope creep* (*Revenue Protected*) dan persentase revisi gratis vs berbayar.

---

### C. Out-of-Scope — Dilarang Dikerjakan di Fase Lomba
Untuk menjaga fokus dan menghindari bug saat demo:
1. **Bukan Payment Gateway / Escrow Penuh:** Tidak membangun integrasi transfer bank otomatis, VA/QRIS real-money (Midtrans/Xendit webhook produksi), atau dompet digital. Status pembayaran cukup dicatat sebagai *Pending / Paid (Manual Confirm)* atau simulasi tombol bayar.
2. **Bukan Chatbot WA Unofficial:** Tidak menggunakan Baileys / whatsapp-web.js / scraping WhatsApp Web yang berisiko banned dan melanggar Terms of Service.
3. **Bukan Manajemen Proyek Kompleks:** Tidak membuat Kanban board penuh, Gantt chart, time-tracker desktop, atau fitur HR/tim agensi multi-divisi. Fokus tetap pada **freelancer perorangan × klien**.
4. **Bukan Pengiriman Pesan Otomatis Tanpa Approval:** Tidak ada mode "autopilot 100%" yang langsung menagih klien tanpa klik persetujuan manusia, karena ini bertentangan dengan tema *Human-AI Collaboration*.

---

## 3. Scope & Klasifikasi Tools AI yang Diunggulkan

Bagian ini mengunci **tools agen mana saja yang menjadi inovasi unggulan produk** (dan membuktikan Revisi-Kasir adalah *Agentic AI* yang terukur, bukan sekadar *chatbot wrapper* biasa) beserta batasan teknis MVP-nya agar bisa dikerjakan sampai 6 Januari 2027.

### A. 7 Tools Inti Unggulan (Wajib di MVP & Tampil di *Agent Trace*)

| Pilar Inovasi | Tool Unggulan | Nilai Jual / Keunggulan Agentic | Batas Scope MVP (Wajib Jalan) |
|---|---|---|---|
| **1. Scope & Creep Intelligence** | `extract_scope` | Mengubah negosiasi chat/brief berantakan menjadi kontrak terstruktur (*deliverables*, kuota revisi, pengecualian) di DB. | Input teks brief / tempel chat awal (+ upload PDF teks sederhana); hasil bisa dikoreksi freelancer. *(Tanpa OCR dokumen scan kompleks).* |
| **1. Scope & Creep Intelligence** | `classify_request` | Deteksi 3 label (`IN_SCOPE`, `GRAY_AREA`, `OUT_OF_SCOPE`) dengan **clause traceability** (menunjuk poin kesepakatan mana yang terlewati) + update sisa kuota revisi. | Analisis kontekstual LLM terhadap scope DB & riwayat chat di *Chat Monitor*. |
| **2. Objective Valuation & Scheduling** | `estimate_cost` | Mengatasi rasa **sungkan menagih** dengan menilai seberapa berat perubahan (*Ringan / Sedang / Berat*) + lama pengerjaannya sesuai **Rate Card jasa** milik freelancer. | LLM memetakan bobot kompleksitas, komponen kerja, & estimasi durasi; **nominal rupiah dihitung deterministik oleh backend** dari Rate Card proyek agar angka tidak pernah halusinasi. |
| **2. Objective Valuation & Scheduling** | `read_calendar` | Agen **sadar beban kerja nyata** sebelum mengusulkan pergeseran deadline agar jadwal tidak bentrok dengan proyek lain. | Mode **Hybrid**: membaca jadwal sintetis di DB saat demo 1-klik juri (anti-gagal tanpa login), dan siap disambung ke Google Calendar API OAuth. |
| **3. Human-Gated Execution** | `generate_change_order_pdf` | Mengubah kesepakatan chat informal menjadi dokumen *Change Order / Addendum* PDF yang rapi dan profesional dalam hitungan detik. | **Terkunci Approval Gate:** hanya boleh dieksekusi backend setelah freelancer klik *Approve & Bill*. Generate PDF di server (tanpa editor layout bebas). |
| **3. Human-Gated Execution** | `create_approval_link` | Menciptakan jejak tertulis (*audit trail*) ringan: klien cukup klik **Setuju** lewat link `/approve/:token` tanpa perlu buat akun, plus tombol **Kirim via WA (`wa.me`)**. | Token acak unik + pencatatan keputusan & *timestamp* di DB. *(Tanpa tanda tangan digital tersertifikasi/e-meterai).* |
| **3. Human-Gated Execution** | `schedule_reminder` | Menjaga *cashflow* freelancer tanpa perlu canggung menagih berulang kali lewat jadwal tindak lanjut bertahap (H+1, H+3, H+7). | Mencatat antrean jadwal & draf pesan pengingat di DB/UI yang tetap butuh persetujuan kirim dari freelancer. *(Tanpa cron WA/email blast otomatis penuh).* |

### B. Tools Tambahan / Stretch (Opsional Jika MVP Sudah Stabil)
- `whatsapp_cloud_adapter`: Menerima webhook masuk dari nomor **Meta WhatsApp Business Cloud API** (*Test Number*) dan mengirim pesan setelah *Approval Gate* (patuh *24-hour window* & aturan *Message Template*).
- `analytics_revenue_protected`: Menghitung total nilai revisi yang berhasil diselamatkan (*billed*) vs digratiskan demi relasi (*goodwill*) per freelancer.

### C. Tools yang Sengaja Dilarang (*Out-of-Scope*)
- `auto_reply_or_auto_bill`: Mengirim tagihan atau menolak permintaan klien secara otomatis tanpa klik *Approval Gate* manusia.
- `payment_gateway_settlement`: Menarik dana, verifikasi mutasi bank otomatis, atau menahan dana *escrow*.
- `unofficial_wa_scraper`: Integrasi library *unofficial* (`Baileys` / `whatsapp-web.js`) yang melanggar ToS Meta.

---

## 4. Definisi Selesai (Definition of Done) untuk Submission 6 Januari 2027
Proyek dinyatakan siap kumpul jika seluruh skenario demo berikut berjalan lancar tanpa error di URL produksi:
- [ ] Juri/pengunjung dapat mencoba **1-klik Demo Workspace** tanpa harus daftar rumit (tersedia akun demo + data sintetis video editor / web dev / desainer).
- [ ] Alur 3 kolom utama terlihat jelas di UI: **Chat & Brief Monitor** ↔ **Agent Trace (Tool Calls Transparan)** ↔ **Approval Gate & Output Change Order**.
- [ ] Terlihat jelas pemanggilan **minimal 5–7 tools agen** pada log UI saat skenario berjalan.
- [ ] Link persetujuan klien (`/approve/:token`) dapat dibuka dari QR Poster atau browser lain **tanpa login**, menampilkan PDF/ringkasan *change order*, dan mengubah status di dashboard saat klien klik Setuju.
- [ ] README 9 poin lengkap, repo publik rapi, tidak ada API key bocor, dan seluruh data demo bersifat fiktif/sintetis.

---

## 5. Usulan Pembagian Peran Tim `ctrlz`
*(Untuk didiskusikan & dikunci bersama seluruh anggota)*

| Anggota | Peran Utama | Tanggung Jawab Inti |
|---|---|---|
| **Rey** | **Frontend Lead & Integrator** | UI workspace 3-kolom, halaman approval publik klien (`/approve/:token`), koneksi API frontend–backend, dokumentasi repo. |
| **Evelyn** | **AI Pipeline, Backend & Proposal Lead** | Desain prompt & *tool calling* agen (`extract_scope` s.d. `schedule_reminder`), API backend/database, penulisan proposal teknis & olah data riset. |
| **Hammad** | **Fullstack, Automation & QA/Security** | Pembuatan PDF change order, integrasi Google Calendar / WA Cloud API (jika masuk), validasi keamanan endpoint/token, pengujian alur *end-to-end*. |
| **Raffi** | **UI/UX Design & Visual Deliverables** | Wireframe & desain UI di Figma, user flow, desain Poster `1080×1350` (4:5) + QR preview, aset visual proposal & video demo. |
