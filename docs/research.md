# Riset Masalah, Data Pendukung & Panduan Validasi — Revisi-Kasir

Dokumen ini menjadi bank data resmi untuk **Bab Latar Belakang** dan **Analisis Solusi** pada proposal Tech League 2026 (GDGoC IPB). Seluruh data sekunder di sini menggunakan angka terverifikasi dan dipisahkan secara jujur antara **konteks makro**, **data sektor kreatif/pekerja digital**, dan **riset primer tim** (`TODO` wawancara).

---

## 1. Data Makro & Ekonomi Kreatif Indonesia (Terverifikasi)

### A. Konteks Ketenagakerjaan Informal Nasional (BPS Sakernas Agustus 2025)
- **Total penduduk bekerja:** sekitar **146,54 juta orang**.
- **Pekerja sektor informal:** **57,80%** dari total penduduk yang bekerja (vs **42,20%** sektor formal).
- **Catatan metodologi (wajib jaga akurasi di proposal):** Angka `57,80%` adalah **konteks makro ketenagakerjaan informal** secara keseluruhan (termasuk pekerja bebas pertanian, konstruksi, transportasi, dan usaha mandiri). **Jangan diklaim** sebagai "57,80% pekerja Indonesia adalah freelancer digital". Gunakan angka ini untuk menjelaskan bahwa mayoritas angkatan kerja Indonesia masih berada di luar skema hubungan kerja formal yang memiliki perlindungan kontrak standar.

### B. Pertumbuhan Tenaga Kerja Ekonomi Kreatif & Pekerja Digital (BPS & Kemenekraf)
- **Jumlah tenaga kerja Ekonomi Kreatif (Ekraf):**
  - **2024:** **26,48 juta orang** (~18,30% dari total tenaga kerja nasional).
  - **2025:** meningkat menjadi **27,40 juta orang** (**18,70%** dari total tenaga kerja nasional).
- **Demografi:** sekitar **63%** tenaga kerja ekonomi kreatif berasal dari **Generasi Z dan Milenial**.
- **Sebaran terbesar:** Jawa Barat (6,24 juta jiwa), disusul Jawa Tengah dan Jawa Timur (ketiganya menyumbang >57% tenaga kerja ekraf nasional).
- **Pekerja bebas berbasis digital (*digital gig workers*):** Dalam catatan analisis BPS/GoodStats terkait pekerja bebas berbasis digital, sektor berbasis **jasa** (desainer grafis, pengembang web, penerjemah, pembuat konten) menyerap sekitar **40%** dari kelompok ini karena fleksibilitas waktu dan pergeseran ke ekonomi digital.

---

## 2. Akar Masalah: Mengapa *Scope Creep* Terjadi di Transaksi Freelancer Indonesia?

Berdasarkan dinamika industri kreatif dan hukum kontrak lepas di Indonesia (Sribu, Fastwork, Kontrak Hukum):
1. **Kesepakatan Informal Berbasis Chat:** Mayoritas freelancer digital perorangan menerima proyek melalui WhatsApp atau DM media sosial, bukan melalui sistem tiket atau *Statement of Work* (SOW) resmi. Batas revisi sering hanya disebut sekilas di awal chat.
2. **Sungkan Menagih (*Social Friction*):** Freelancer muda/perorangan sering ragu menghentikan revisi tambahan karena takut dianggap tidak ramah, merusak relasi dengan klien berulang (*repeat client*), atau memicu konflik.
3. **Asimetri Administratif:** Untuk proyek bernilai ratusan ribu hingga beberapa juta rupiah, membuat kontrak hukum formal atau *addendum* manual dianggap terlalu berat dan memakan waktu, sehingga akhirnya revisi ke-4, ke-5, dst. dikerjakan secara gratis (*unbilled labor*).
4. **Dampak Keterlambatan Berantai:** Penambahan revisi mendadak di luar estimasi awal menggeser jadwal pengerjaan proyek lain di kalender freelancer tanpa ada kompensasi biaya maupun penyesuaian tenggat waktu yang disepakati bersama.

---

## 3. Analisis Kompetitor & Celah Solusi (*Competitive Gap*)

| Kategori / Produk | Kekuatan | Celah / Keterbatasan untuk Freelancer Chat Indonesia | Posisi **Revisi-Kasir** |
|---|---|---|---|
| **Marketplace Lokal** (*Sribu, Fastwork*) | Ada rekening bersama (*escrow*), aturan revisi baku, dan tim penengah sengketa. | Hanya melindungi transaksi **di dalam platform** dan ada biaya komisi. Begitu klien pindah/order langsung lewat WhatsApp pribadi, perlindungan hilang. | Bekerja di transaksi langsung **lewat chat**, tanpa memaksa klien pindah ke marketplace berbayar/komisi. |
| **Global Freelance Suite** (*Bonsai, HoneyBook*) | Manajemen SOW, kontrak, time tracking, dan *change order* terstruktur. | Berbasis email/portal AS & payment Stripe, tidak memantau chat kasual Bahasa Indonesia/WhatsApp, kurang cocok dengan alur negosiasi cepat di chat lokal. | Dirancang **chat-first** berbahasa Indonesia dengan ekstraksi scope otomatis & draf negosiasi yang tetap hangat/sopan. |
| **LegalTech** (*Kontrak Hukum*) | Dokumen perjanjian legal formal berkekuatan hukum. | Terlalu formal dan berat untuk mikro-proyek atau revisi harian kecil di tengah proyek berjalan. | Menghasilkan **jejak tertulis ringan** (*Change Order PDF + Link Persetujuan 1-Klik*) dalam hitungan detik setelah di-approve freelancer. |
| **Chatbot Otomatis Generik** | Bisa membalas chat cepat 24 jam. | Tidak paham batasan kontrak proyek dan berbahaya jika mengirim tagihan otomatis tanpa izin manusia (risiko merusak relasi klien). | **Human-in-the-Loop (Approval Gate):** AI menghitung & menyusun draf, manusia memegang kendali penuh atas keputusan menagih vs memberi gratis dan nada pesan. |

---

## 4. Riset Primer: Panduan & Tracker Wawancara Validasi (`TODO`)

**Target:** **8–10 narasumber** freelancer digital nyata (campuran video editor, desainer grafis, web/mobile developer, UI/UX, content creator). Usahakan minimal setengahnya **bukan teman dekat** agar jawaban tidak bias.  
**Tujuan di Proposal:** Mengganti asumsi dengan angka empiris lokal (contoh format klaim valid: *"Dari 10 freelancer yang diwawancarai, 8 di antaranya pernah mengerjakan revisi di luar kesepakatan tanpa bayaran tambahan karena sungkan dan tidak adanya dokumen kesepakatan awal."*).

### Pertanyaan Wawancara Inti (Bisa via Chat WA / GForm Singkat / Call 5 Menit)
1. **Profil singkat:** Bidang freelance apa, dan biasanya dapat & komunikasi proyek lewat mana (WA/DM/Marketplace)?
2. **Pengalaman scope creep:** Kapan terakhir kali dapat permintaan revisi di luar kesepakatan awal? Kira-kira makan waktu berapa jam tambahan, dan akhirnya ditagih atau digratiskan?
3. **Akar alasan (jika tidak ditagih):** Kenapa waktu itu memilih tidak menagih biaya tambahan? (sungkan, lupa janji awal, tidak enak sama klien lama, atau tidak ada kontrak tertulis?)
4. **Validasi solusi (Human-in-the-Loop):** Jika ada asisten AI yang membaca chat klien, menandai revisi yang melewati batas, menghitung estimasi biaya/deadline, lalu menyiapkan PDF *change order* + pesan sopan **yang baru terkirim kalau kamu klik Setuju**, apakah kamu mau memakainya? Kenapa mau / ragu?

### Tabel Tracker Hasil Wawancara
*(Isi setiap baris setelah wawancara selesai; simpan bukti screenshot chat/rekaman dengan menyensor nama asli jika diperlukan)*

| No | Inisial | Bidang | Kanal Deal Utama | Pernah Kena Revisi Di Luar Scope? | Ditagih / Gratis? | Alasan Utama | Tertarik Pakai Agen dgn Approval Gate? | Kutipan Penting (`Quote`) |
|---|---|---|---|---|---|---|---|---|
| 1 | `TODO` | Video Editor | | | | | | |
| 2 | `TODO` | Desainer Grafis | | | | | | |
| 3 | `TODO` | Web Developer | | | | | | |
| 4 | `TODO` | UI/UX Designer | | | | | | |
| 5 | `TODO` | | | | | | | |
| 6 | `TODO` | | | | | | | |
| 7 | `TODO` | | | | | | | |
| 8 | `TODO` | | | | | | | |
| 9 | `TODO` | *(opsional)* | | | | | | |
| 10 | `TODO` | *(opsional)* | | | | | | |

### Ringkasan Metrik Hasil Wawancara (`TODO` — Diisi setelah 8–10 data masuk)
- **Jumlah responden dengan kesepakatan awal hanya via chat (tanpa kontrak PDF):** `.../10`
- **Jumlah responden yang pernah menggratiskan revisi di luar scope:** `.../10`
- **Alasan terbanyak tidak menagih:** `...`
- **Jumlah responden yang bersedia menggunakan agen dengan approval gate:** `.../10`
