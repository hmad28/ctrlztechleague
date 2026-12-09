# Product Requirements Document (PRD) — Revisi-Kasir

- **Tim:** `ctrlz` (Rey, Evelyn, Hammad, Raffi)
- **Kompetisi:** Tech League 2026 (GDGoC IPB) — Cabang *Software Development*
- **Tema:** *Agentic Era: Human-AI Collaboration in the Digital Economy*
- **Target Rilis MVP:** Sebelum 6 Januari 2027 (23.59 WIB)
- **Dokumen Terkait:** [brief.md](brief.md) · [scope.md](scope.md) · [research.md](research.md) · [architecture.md](architecture.md) · [ui-pages.md](ui-pages.md)

---

## 1. Ringkasan Eksekutif & Tujuan Produk

**Revisi-Kasir** *(nama kerja)* adalah asisten agen AI berbasis web responsif (+ PWA) bagi **freelancer digital perorangan** di Indonesia yang bertransaksi lewat chat (WhatsApp/DM) tanpa kontrak formal.

Agen AI membaca brief awal proyek, memantau permintaan revisi klien, mendeteksi permintaan di luar kesepakatan (*scope creep*), menghitung estimasi biaya dan pergeseran deadline berdasarkan beban kalender, lalu menyusun draf *change order* PDF dan pesan sopan. **Seluruh aksi ke luar wajib melewati *Human Approval Gate* terlebih dahulu.**

### Tujuan Terukur (MVP Lomba)
1. Menghilangkan hambatan *"sungkan menagih"* lewat perhitungan berbasis **Rate Card jasa** (*Ringan / Sedang / Berat* + estimasi lama pengerjaan) yang objektif dan draf komunikasi sopan.
2. Mengubah kesepakatan chat informal menjadi jejak tertulis ringan (*Change Order PDF* + tautan persetujuan klien `/approve/:token` tanpa login).
3. Menampilkan proses berpikir & pemanggilan **7 tools agen** secara transparan di UI (*Agent Trace*).

---

## 2. Persona Pengguna

| Persona | Konteks | Kebutuhan Utama |
|---|---|---|
| **Freelancer Digital (Pengguna Utama)** | Video editor, desainer grafis, web developer yang deal lewat chat WA/DM | Menjaga relasi baik dengan klien tanpa terus-menerus menggratiskan revisi tambahan di luar scope. |
| **Klien Freelancer (Pengguna Publik)** | Pemilik UMKM, brand, atau PIC proyek yang mengirim revisi lewat WhatsApp | Penjelasan transparan soal batas revisi, tambahan biaya, dan deadline baru; bisa menyetujui dalam 1 klik dari HP tanpa daftar akun. |
| **Juri & Pengunjung Demo** | Menilai aspek *Agentic Tool-Calling*, *Human-in-the-Loop*, dan kemudahan akses | Bisa mencoba skenario lengkap dalam 1 klik dari landing page atau QR Poster **tanpa login**. |

---

## 3. Alur Produk End-to-End

```mermaid
flowchart TD
    START(["Freelancer / Juri Buka App"]) --> MODE{"Pilih Jalur"}
    MODE -->|"1-Klik Demo Sintetis"| WS["Workspace 3 Kolom (/projects/id)"]
    MODE -->|"Proyek Baru"| RATE["Pilih atau Setup Rate Card Jasa"]
    RATE --> INPUT["Input Brief Awal + Nilai Kontrak + Kuota Revisi"]
    INPUT -->|"Tool: extract_scope"| CONFIRM["Review & Konfirmasi Scope oleh Freelancer"]
    CONFIRM --> WS

    WS -->|"Kirim / Tempel Chat Klien"| CLASSIFY["Tool: classify_request"]
    CLASSIFY -->|"IN_SCOPE"| INSCOPE["Catat Log & Kurangi Kuota Revisi"]
    CLASSIFY -->|"GRAY_AREA atau OUT_OF_SCOPE"| VAL["Tool: estimate_cost + read_calendar"]

    VAL --> GATE{"Approval Gate (Human-in-the-Loop)"}
    GATE -->|"Approve and Bill + Pilih Nada"| EXEC["Tool: create_approval_link + schedule_reminder"]
    GATE -->|"Waive / Gratis Demi Relasi"| GOODWILL["Catat Bonus Goodwill + Draf Pesan Sopan"]
    GATE -->|"Minta Klarifikasi"| CLARIFY["Siapkan Draf Pertanyaan Balik"]

    EXEC -->|"Render On-Demand PDF (maroto)"| SEND["Kirim Link /approve/token via wa.me atau WA Adapter"]
    SEND --> CLIENT["Klien Buka /approve/token (Tanpa Login)"]
    CLIENT -->|"Klik Setuju"| ACCEPTED["Status Tercatat + Timestamp + Pengingat Aktif"]
    CLIENT -->|"Minta Diskusi"| DECLINED["Status Diskusi Ulang di Dashboard"]
```

---

## 4. Kebutuhan Fungsional & Kriteria Penerimaan

### FR-01: Setup Rate Card per Jasa & Ekstraksi Scope (`extract_scope`)
- **Deskripsi:** Freelancer dapat menyiapkan standar biaya (*Rate Card*) untuk tiap jenis jasa yang ia tawarkan (berdasarkan bobot pekerjaan *Ringan / Sedang / Berat* dalam persentase nilai kontrak, nominal tetap, atau tarif lama pengerjaan, lengkap dengan *smart default*). Saat membuka proyek baru, sistem mengekstrak struktur scope dari brief/chat awal dan mengaitkannya ke Rate Card tersebut.
- **Acceptance Criteria:**
  - Tersedia halaman `/rate-cards` untuk menambah/mengubah standar biaya per jasa tanpa memaksa konfigurasi rumit di awal demo.
  - Hasil ekstraksi scope tampil untuk diedit/dikonfirmasi manusia sebelum proyek aktif.
  - Proyek tersimpan ke PostgreSQL (`projects`) dan bisa langsung dibuka di Workspace 3 kolom.

### FR-02: Chat Monitor & Klasifikasi *Scope Creep* (`classify_request`)
- **Deskripsi:** Freelancer dapat mengirim pesan simulasi demo, menempelkan (*paste*) chat WA (`wa_paste`), atau menerima webhook WA Cloud API (*stretch*).
- **Acceptance Criteria:**
  - Setiap pesan klien dilabeli tepat satu kelas: `IN_SCOPE`, `GRAY_AREA`, atau `OUT_OF_SCOPE`.
  - Agen wajib menyertakan alasan (*clause traceability*) yang merujuk ke kesepakatan di `projects`.
  - Jika `IN_SCOPE` dan kuota masih ada, `revisions_used` bertambah tanpa membuka *change order* berbayar.

### FR-03: Estimasi Biaya Berbasis Rate Card & Cek Jadwal Kalender (`estimate_cost` + `read_calendar`)
- **Deskripsi:** Untuk `OUT_OF_SCOPE` / `GRAY_AREA`, agen memetakan **bobot kompleksitas** (*Ringan / Sedang / Berat*) serta **estimasi lama pengerjaan** (jam/hari kerja), lalu mengecek beban jadwal agar deadline baru realistis.
- **Acceptance Criteria:**
  - LLM menilai bobot perubahan (`minor` / `moderate` / `major`), komponen tugas, dan estimasi durasi kerja; **perhitungan nominal rupiah dijalankan secara deterministik di backend Go** berdasarkan Rate Card proyek (`contract_value * % tier`, nominal tetap, atau tarif durasi) untuk mencegah halusinasi angka.
  - `read_calendar` mendukung **Google Calendar API v3** dengan *fallback* jadwal sintetis di DB saat mode demo tanpa login berdasarkan estimasi lama pengerjaan.
  - Seluruh langkah eksekusi tercatat di tabel `agent_traces` dan langsung tampil pada Kolom 2 (*Agent Trace*).

### FR-04: Human Approval Gate (*Human-in-the-Loop*)
- **Deskripsi:** Titik kontrol mutlak sebelum dokumen atau pesan dikirim ke klien.
- **Acceptance Criteria:**
  - Tidak ada tautan publik, PDF resmi, atau panggilan keluar WA yang dibuat sebelum freelancer memilih keputusan di `POST /api/change-orders/:id/decision`.
  - Freelancer dapat memilih 1 dari 3 keputusan: `approved_to_bill`, `waived_goodwill`, atau `clarify`.
  - Freelancer dapat memilih nada pesan (`warm`, `neutral`, `firm`) serta mengedit nominal biaya, tanggal deadline, dan teks draf pesan.

### FR-05: PDF On-Demand, Link Publik Klien & Kirim WhatsApp
- **Deskripsi:** Menerbitkan dokumen *Change Order* dan bukti persetujuan klien.
- **Acceptance Criteria:**
  - `generate_change_order_pdf` merender PDF **on-demand** menggunakan `maroto` v2 di Go (tidak menulis file PDF statis ke disk).
  - `create_approval_link` menghasilkan `approval_token` acak unik untuk halaman publik `/approve/:token` tanpa login.
  - UI menyediakan tombol **Kirim via WhatsApp (`wa.me` deep link)** dengan draf pesan + link sudah terisi otomatis; adapter Meta Cloud API tersedia sebagai *stretch*.

### FR-06: Penjadwalan Pengingat Bertahap (`schedule_reminder`)
- **Deskripsi:** Menyiapkan jadwal pengingat tindak lanjut invoice (H+1, H+3, H+7) setelah *change order* disetujui.
- **Acceptance Criteria:**
  - Daftar jadwal dan draf pesan tersimpan di tabel `reminders` (`scheduled` / `sent_approved` / `cancelled`).
  - Pengiriman pesan pengingat tetap menunggu persetujuan freelancer (atau template resmi Meta jika memakai adapter WA).

### FR-07: Mode Demo 1-Klik Tanpa Login (Khusus Penjurian & QR Poster)
- **Deskripsi:** Landing page (`/`) menyediakan akses instan ke minimal 3 proyek demo sintetis (*Video Editor*, *Web Developer*, *Desainer Grafis*).
- **Acceptance Criteria:**
  - Juri dapat langsung menguji seluruh alur dari Kolom 1 → Kolom 2 → Kolom 3 → `/approve/:token` tanpa registrasi akun maupun menyentuh data asli siapa pun.

---

## 5. Sequence Diagram: Orkestrasi Agen & Approval Gate

```mermaid
sequenceDiagram
    actor F as Freelancer (SvelteKit UI)
    participant API as Backend Go (Fiber v3)
    participant AI as Gemini Agent (genai)
    participant DB as PostgreSQL (pgx)
    actor K as Klien (Browser HP)

    F->>API: POST /api/projects/:id/messages (pesan klien)
    API->>DB: Simpan client_messages
    API->>AI: Jalankan classify_request + konteks scope
    AI-->>API: OUT_OF_SCOPE + alasan pasal
    API->>DB: Catat agent_traces (step 1)

    API->>AI: Jalankan estimate_cost + read_calendar
    AI-->>API: Bobot (Sedang) + estimasi durasi + slot kalender
    API->>API: Hitung biaya deterministik dari Rate Card proyek
    API->>DB: Simpan change_orders (gate_decision = pending) + agent_traces
    API-->>F: Tampilkan Trace + Panel Approval Gate (MENUNGGU USER)

    Note over F,API: Tidak ada pesan keluar sebelum freelancer klik keputusan
    F->>API: POST /api/change-orders/:id/decision (approved_to_bill, tone)
    API->>API: create_approval_link (token unik) + schedule_reminder
    API->>DB: Update change_orders + insert reminders
    API-->>F: Kembalikan link /approve/:token, tombol PDF, tombol wa.me

    F->>K: Kirim link via WhatsApp (wa.me / Cloud API)
    K->>API: GET /api/public/approve/:token + Unduh PDF (maroto on-demand)
    K->>API: POST /api/public/approve/:token (accepted)
    API->>DB: Update client_status = accepted + client_responded_at
    API-->>K: Tampilkan bukti persetujuan tercatat
```

---

## 6. State Diagram: Siklus *Change Order*

```mermaid
stateDiagram-v2
    [*] --> pending: Deteksi OUT_OF_SCOPE atau GRAY_AREA
    pending --> waived_goodwill: Freelancer pilih Gratis Demi Relasi
    pending --> clarify: Freelancer pilih Minta Klarifikasi
    pending --> approved_to_bill: Freelancer Approve & Buat Tagihan

    waived_goodwill --> [*]: Tercatat sebagai Goodwill
    clarify --> pending: Klien memberi jawaban lanjutan

    approved_to_bill --> waiting_client: Link /approve/:token terbit
    waiting_client --> client_accepted: Klien klik Setuju
    waiting_client --> client_declined: Klien minta diskusi ulang

    client_accepted --> [*]: Reminder H+1/H+3/H+7 aktif
    client_declined --> pending: Freelancer revisi estimasi / negosiasi
```

---

## 7. Entity Relationship Diagram (Baseline `001_init.sql` + Rencana `002_rate_cards.sql`)

*(Catatan sinkronisasi repo: `001_init.sql` yang sudah di-scaffold memiliki 5 tabel inti dengan kolom `hourly_rate` pada `projects`. Untuk mendukung fitur **Rate Card per Jasa** di atas secara penuh, disiapkan migrasi `002_rate_cards.sql` untuk menambah entitas `rate_cards`, kolom `pricing_mode` & `rate_rules_json` pada `projects`, serta `complexity_tier` pada `change_orders`.)*

```mermaid
erDiagram
    rate_cards ||--o{ projects : "menjadi_acuan"
    projects ||--o{ client_messages : "memiliki"
    projects ||--o{ change_orders : "menghasilkan"
    projects ||--o{ agent_traces : "mencatat"
    client_messages ||--o{ change_orders : "memicu"
    client_messages ||--o{ agent_traces : "ditelusuri"
    change_orders ||--o{ reminders : "menjadwalkan"

    rate_cards {
        bigserial id PK
        text service_name
        text pricing_mode
        jsonb rules_json
        boolean is_default
    }

    projects {
        bigserial id PK
        bigint rate_card_id FK
        text title
        text client_name
        text client_whatsapp
        text category
        text raw_brief
        jsonb deliverables_json
        int revision_quota
        int revisions_used
        text pricing_mode
        jsonb rate_rules_json
        bigint hourly_rate
        date initial_deadline
        bigint contract_value
        text status
    }

    client_messages {
        bigserial id PK
        bigint project_id FK
        text sender
        text channel
        text content
        text classification
        text reasoning
        text external_msg_id UK
    }

    change_orders {
        bigserial id PK
        bigint project_id FK
        bigint source_message_id FK
        text document_number UK
        text summary
        text complexity_tier
        numeric estimated_hours
        bigint additional_fee
        date proposed_deadline
        text tone
        text gate_decision
        text approval_token UK
        text client_status
        timestamptz client_responded_at
    }

    agent_traces {
        bigserial id PK
        bigint project_id FK
        bigint message_id FK
        int step_order
        text tool_name
        jsonb input_json
        jsonb output_json
        text status
        int duration_ms
    }

    reminders {
        bigserial id PK
        bigint change_order_id FK
        timestamptz scheduled_for
        text draft_message
        text status
    }
```

---

## 8. Kebutuhan Non-Fungsional & Batasan Teknis

1. **Stack Terkunci:** Frontend **SvelteKit (TypeScript) + Tailwind CSS**; Backend **Go + Fiber v3 + `pgx`**; LLM **Google Gemini API (`google.golang.org/genai`)**; PDF **`maroto` v2 (on-demand)**.
2. **Privasi & Data Demo:** Seluruh data preset/demo pada repo dan aplikasi ter-*deploy* **wajib fiktif/sintetis** (dilarang mencantumkan nomor WA, email, atau isi brief klien nyata).
3. **Keamanan Token Publik:** Endpoint `/api/public/approve/:token` hanya mengembalikan ringkasan *change order* terkait token tersebut dan tidak pernah membocorkan riwayat chat atau proyek lain.
4. **Resiliensi Demo:** Apabila `DATABASE_URL` atau OAuth Google Calendar belum terhubung pada lingkungan uji tertentu, aplikasi harus memberi status yang jelas dan menyediakan skenario demo anti-gagal.
