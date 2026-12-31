# Panduan QA & Prompt Playwright — Takar.in

Dokumen ini disusun berdasarkan struktur rute, label UI, dan endpoint aktual **Takar.in** untuk dipakai tim QA sebagai referensi pengujian serta bahan prompt bagi coding agent untuk membuat script **Playwright**.

> **Catatan Code Freeze:** Jalankan project Playwright di **folder terpisah** di luar repo `ctrlztechleague` (misalnya `mkdir takarin-playwright && cd takarin-playwright && npm init playwright@latest`), lalu arahkan pengujian ke URL live atau server preview lokal agar source code aplikasi tetap bersih.

---

## 1. Environment & Akun Demo

- **Frontend Live:** `https://takarin.reycannavaro.dev`
- **Backend API Live:** `https://takarin-api.reycannavaro.dev`
  - Health check: `GET /api/health`
  - Status & rate limit check: `GET /api/status`
- **Login Demo:**
  - Di halaman `/login`, klik tombol **`Masuk sebagai Akun Demo (1-Klik)`** (`POST /api/auth/demo`)
  - Atau login manual dengan akun demo: `demo@takarin.app` / `demo`

> **Penting saat menembak Live Production (`takarin.reycannavaro.dev`):**
> 1. Database live dipakai bersama untuk penilaian juri. Untuk skenario yang membuat atau mengubah data (`POST /api/projects`, kirim pesan chat, `Reset Standar` rate card, atau `Setuju Biaya & Deadline` di `/approve/[token]`), jalankan seperlunya atau arahkan ke server lokal bila ingin uji coba berulang-ulang.
> 2. Endpoint AI (`/api/projects/extract-scope`, `/api/projects/extract-brief-file`, `/api/projects/:id/messages`) dilindungi **rate limiter**. Gunakan `workers: 1` di konfigurasi Playwright agar test tidak berjalan paralel dan terkena `429 Too Many Requests`.

---

## 2. Daftar Skenario Uji (Referensi Fitur & Selector Aktual)

### TC-01 — Landing Page (`/`)
- **Tujuan:** Memastikan seluruh informasi produk, navigasi section, dan footer tampil bersih tanpa error console.
- **Langkah & Ekspektasi:**
  1. Buka `/`. Pastikan `<title>` memuat `Takar.in — Berhenti Revisi Gratis, Tanpa Merusak Relasi Klien`.
  2. Pastikan menu navigasi memiliki link: `Beranda`, `Alur Kerja`, `7 Tools Agen`, `Proyek Demo`, `Masuk`, dan `Coba Demo Gratis`.
  3. Klik langkah pada alur kerja (`1. Kunci Batas Proyek`, `2. Deteksi & Takar Otomatis`, `3. ACC di Approval Gate`).
  4. Cek bagian skenario demo (`Video Editor`, `Web Developer`, `Desainer Grafis`) bisa diklik menuju workspace masing-masing (`demo-video-editor`, `demo-web-developer`, `demo-desainer-grafis`).
  5. Scroll ke footer: pastikan teks footer menampilkan `Tech League 2026 · Seluruh data demo sintetis` dan **tidak** mengandung nama tim (`Tim ctrlz`).

### TC-02 — Halaman Error / 404 (`+error.svelte` & `/projects/[id]`)
- **Tujuan:** Memastikan route ngawur maupun slug proyek tidak valid menampilkan halaman 404 sesuai desain.
- **Langkah & Ekspektasi:**
  1. Buka `/halaman-yang-tidak-ada`. Pastikan muncul kode `404`, judul `Halaman ini tidak ditemukan`, serta tombol `Buka Daftar Proyek` dan `Ke Beranda`.
  2. Buka `/projects/slug-proyek-tidak-ada-999`. Pastikan muncul kode `404`, judul `Proyek ini tidak ditemukan`, serta tombol `Kembali ke Daftar Proyek` dan `+ Proyek Baru`.

### TC-03 — Autentikasi Login & Register (`/login`)
- **Tujuan:** Memastikan form login, toggle password, tab register, dan login demo berfungsi.
- **Langkah & Ekspektasi:**
  1. Buka `/login`. Pastikan footer bawah menampilkan `Tech League 2026 · Takar.in Scope Guard` (tanpa `Tim ctrlz`).
  2. Uji tab switcher `Masuk` ↔ `Daftar Akun`: saat mode `Daftar Akun`, field `#fullName` (`Nama Lengkap / Studio`) dan checkbox syarat ketentuan muncul.
  3. Uji tombol `Lihat` / `Tutup` pada input `#password` mengubah `type` antara `password` dan `text`.
  4. Kembali ke tab `Masuk`, centang `Ingat saya`, lalu klik **`Masuk sebagai Akun Demo (1-Klik)`**.
  5. Pastikan redirect ke `/projects` dan halaman tetap login saat dilakukan `page.reload()`.

### TC-04 — Dashboard Daftar Proyek (`/projects`)
- **Tujuan:** Memastikan ringkasan dashboard, pencarian, dan filter proyek berjalan baik di desktop dan mobile.
- **Langkah & Ekspektasi:**
  1. Pastikan heading `Proyek Aktif & Batas Scope` dan 3 metrik atas (`Proyek Aktif`, `Out-of-Scope Terdeteksi`, `Revenue Protected (Disetujui)`) tampil tanpa error.
  2. Uji pencarian di input placeholder `"Cari proyek atau klien..."` (juga cek shortcut keyboard `Control+K` / `Meta+K` memfokuskan input).
  3. Uji tombol filter: `Semua`, `Menunggu Approval`, `Scope Terkunci`.
  4. Jika hasil pencarian kosong, pastikan muncul pesan `Tidak ada proyek yang cocok` dan tombol `+ Proyek Baru`.
  5. Pada daftar proyek, klik tombol `Buka Workspace` pada salah satu kartu → masuk ke `/projects/[slug]`.
  6. Di bagian bawah (`Permintaan & Approval Terbaru`), pastikan pada viewport desktop (`1280x800`) muncul `<table>`, sedangkan pada viewport mobile (`390x844`) muncul list ringkas.

### TC-05 — Buat Proyek Baru & Ekstraksi Scope (`/projects/new`)
- **Tujuan:** Memastikan ekstraksi brief teks/PDF dan pembuatan proyek baru berjalan mulus.
- **Langkah & Ekspektasi:**
  1. Buka `/projects/new`, pastikan tampil `LANGKAH 1` (`Input Kesepakatan Awal`) dan `LANGKAH 2` (`Verifikasi Scope AI`).
  2. Klik tombol `✦ Isi Contoh Teks Cepat` untuk mengisi nilai default.
  3. *(Opsional)* Unggah file `.txt` (isi textarea `#rawBrief` langsung diperbarui dengan badge `✓ Teks brief dimuat`) atau `.pdf` ≤ 5 MB (memanggil `POST /api/projects/extract-brief-file`, muncul badge `✓ Teks PDF diekstrak`).
  4. Klik **`Ekstrak Scope dengan Agen AI`** → tunggu badge `extract_scope` selesai mempopulasikan chip `Daftar Deliverables (Dalam Deal)` dan `Di Luar Kesepakatan (Exclusions)`.
  5. Uji tombol `+` / `-` pada `Kuota Revisi Maksimal` serta `+ Tambah` deliverable/exclusion.
  6. Klik **`Simpan & Mulai Pantau Chat`** → pastikan redirect ke `/projects/[slug-baru]`.

### TC-06 — Workspace Proyek, Scope Guard & Approval Gate (`/projects/[id]`)
- **Tujuan:** Menguji alur utama 3 panel: deteksi chat klien, trace agen AI, Approval Gate, pembuatan PDF Change Order, dan lampiran Cloudflare R2.
- **Langkah & Ekspektasi:**
  1. Buka `/projects/demo-video-editor` (atau proyek yang baru dibuat di TC-05).
  2. **Panel `Scope & Chat`:**
     - Klik `Simulasi Chat Klien` untuk membuka preset, atau ketik pesan di input `"Tempel chat WA klien..."` lalu klik `Analisis`.
     - Pastikan bubble chat muncul dengan badge klasifikasi (`In Scope`, `Gray Area`, atau `Out of Scope`).
  3. **Panel `Agent Trace`:**
     - Pastikan langkah agen muncul (misal `classify_request`, `estimate_cost`, `read_calendar`, `approval_gate`).
     - Klik salah satu baris trace untuk memeriksa detail JSON `Input` dan `Output` muncul.
     - Uji tombol `Jalankan Ulang Trace`.
  4. **Panel `Approval Gate` (bila ada Change Order berstatus `pending`):**
     - Ubah nominal `#gateFee`, deadline `#gateDeadline`, atau pilih nada pesan (`Sopan & Hangat`, `Profesional`, `Tegas`) dan pastikan textarea draf pesan berubah sesuai nada.
     - Klik **`Setujui & Buat Change Order`** (atau uji opsi `Gratiskan Demi Relasi` / `Minta Klarifikasi` di proyek test).
  5. **Kartu Output (`Change order terbit`):**
     - Pastikan muncul tautan `/approve/[token]`, tombol `Salin`, tombol `Unduh PDF` (`GET /api/change-orders/:id/pdf` mengembalikan `application/pdf` status 200), dan `Kirim WhatsApp`.
     - Pastikan 3 kartu pengingat (`H+1`, `H+3`, `H+7`) bisa di-toggle statusnya (`Terjadwal` ↔ `Opsional`).
  6. **Lampiran R2 & Pengaturan Proyek:**
     - Klik tombol `Lampiran R2 (...)` untuk membuka panel `Lampiran Brief & Chat (Cloudflare R2)` dan uji upload file kecil (`≤ 5 MB`).
     - Klik `Pengaturan Proyek`, ubah salah satu field di drawer, lalu klik `Simpan Perubahan`.
  7. **Viewport Mobile (`390x844`):** Pastikan bottom navigation 3 tab (`Chat`, `Trace`, `Approval`) tampil dan menggulir ke panel yang sesuai.

### TC-07 — Halaman Persetujuan Klien Tanpa Login (`/approve/[token]`)
- **Tujuan:** Memastikan klien dapat membuka link persetujuan tanpa sesi login (browser context bersih/incognito).
- **Langkah & Ekspektasi:**
  1. Buka `/approve/tk_8f92a4c1d7e3` (atau token Change Order dari TC-06) di browser context baru tanpa cookie/localStorage.
  2. Pastikan badge `Tanpa Login · Dokumen Resmi` tampil.
  3. Pastikan link `Unduh PDF` (`/api/public/approve/[token]/pdf`) mengembalikan status `200` dengan `content-type: application/pdf`.
  4. *(Hanya pada Change Order test)* Isi input `"Catatan untuk freelancer (opsional)..."`, klik `Setuju Biaya & Deadline` → pastikan muncul kartu `Tanda Terima` dengan status `Confirmed` dan label `Disetujui`.
  5. Uji token ngawur (`/approve/token-tidak-ada`) → muncul pesan `Tautan persetujuan tidak ditemukan`.

### TC-08 — Setup Rate Card (`/rate-cards`)
- **Tujuan:** Memastikan manajemen rate card dan slot jadwal berfungsi.
- **Langkah & Ekspektasi:**
  1. Buka `/rate-cards`. Pastikan heading `Setup Rate Card & Identitas Studio` tampil.
  2. Pilih salah satu jasa, ubah nilai tarif, dan cek indikator `✓ Tersimpan otomatis`.
  3. Cek tombol `+ Tambah Jasa` dan modal jadwal kalender berfungsi (hindari klik `Reset Standar` di production jika tidak ingin mereset data demo tim).

### TC-09 — Notifikasi (`/notifications`)
- **Tujuan:** Memastikan filter tab notifikasi dan fitur baca berfungsi.
- **Langkah & Ekspektasi:**
  1. Buka `/notifications`.
  2. Uji tab `Semua`, `Belum Dibaca`, `Peringatan`.
  3. Cek tombol `Tandai semua dibaca` berfungsi tanpa error.

### TC-10 — Pengaturan Studio & Upload Media R2 (`/settings`)
- **Tujuan:** Memastikan update profil/workspace dan upload foto ke Cloudflare R2 berjalan.
- **Langkah & Ekspektasi:**
  1. Buka `/settings`.
  2. Klik `Edit` pada `Pengaturan Akun & Kontak`, ubah teks lalu klik `Simpan` → pastikan badge `✓ Perubahan tersimpan` muncul.
  3. *(Opsional)* Uji `Upload Foto Profil` / `Upload Logo Studio` dengan gambar PNG/JPG `< 3 MB` → cek status `✓ Foto profil tersimpan di Cloudflare R2`.

---

## 3. Prompt Siap Copy untuk Tim QA (Sesuai Alur Kak Evelyn)

### Prompt 1 — Minta Agent Buatkan Script Playwright
Copy prompt berikut dan arahkan agent QA untuk membaca `docs/qa-playwright-guide.md`:

```text
Buatkan saya script menggunakan Playwright (`@playwright/test` TypeScript) untuk testing aplikasi web Takar.in (`https://takarin.reycannavaro.dev`), disesuaikan dengan referensi di `docs/qa-playwright-guide.md`.

Aturan pembuatan script:
1. Buat di folder terpisah di luar source repo aplikasi (karena aplikasi sedang code freeze).
2. Konfigurasikan `playwright.config.ts` dengan `workers: 1` (menghindari rate limit endpoint AI), `trace: 'on-first-retry'`, `screenshot: 'only-on-failure'`, `video: 'retain-on-failure'`, dan HTML reporter.
3. Pisahkan test menjadi file modular per alur (`landing-and-404.spec.ts`, `auth.spec.ts`, `dashboard.spec.ts`, `workspace-and-approval.spec.ts`, `public-approve.spec.ts`, `rate-cards-notifications-settings.spec.ts`).
4. Gunakan locator berbasis role, label, teks UI, dan ID yang ada di referensi (`getByRole`, `getByLabel`, `getByPlaceholder`, `getByText`).
5. Untuk skenario yang memodifikasi data atau memicu AI/Reset Standar, pisahkan atau jaga agar tidak merusak data demo utama saat `BASE_URL` mengarah ke production.
6. Sertakan assertion untuk: tidak ada console error / uncaught pageerror, tidak ada request `/api/*` yang mengembalikan status 5xx, dan pengecekan responsif desktop (`1280x800`) + mobile (`390x844`).
7. Sertakan perintah terminal lengkap untuk install, run test, dan membuka report HTML.
```

### Prompt 2 — Analisis Error Report (Bug Script vs Bug Website)
Setelah menjalankan test dan mendapat error di report Playwright, kirim prompt ini ke agent QA:

```text
Berikut hasil error dari run Playwright test Takar.in:

[TEMPEL LOG ERROR / SCREENSHOT / TRACE DI SINI]

Tolong analisis setiap item yang gagal dan jelaskan dengan tegas:
1. Apakah kegagalan ini terjadi karena **kesalahan script Playwright yang dibuat** (misal selector kurang tepat, timeout terlalu singkat untuk AI, strict mode violation, atau asumsi data berubah) ATAU **murni dari bug website Takar.in** (frontend/backend)?
2. Tunjukkan akar masalahnya secara spesifik.
3. Jika kesalahan script, berikan revisi script Playwright yang benar; jika murni bug website, tuliskan langkah reproduksi dan bagian halaman/API mana yang bermasalah.
```
