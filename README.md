# Revisi-Kasir (nama kerja)

> Agen AI yang memantau permintaan klien freelancer, mendeteksi revisi di luar *scope*, lalu menyiapkan *change order* dan tagihan, yang baru terkirim setelah freelancer menyetujuinya.

Karya tim **ctrlz** untuk Tech League 2026 (GDGoC IPB), cabang Software Development, tema *Agentic Era: Human-AI Collaboration in the Digital Economy*.

> **Status:** tahap awal. Bagian bertanda `TODO` diisi seiring pengerjaan. Struktur README ini mengikuti 9 poin wajib guidebook.

## 1. Project Header
- Live demo: `TODO`
- Video demo: `TODO`
- Proposal: `TODO`

## 2. Key Features
1. **Ekstraksi scope**: membaca brief/kesepakatan awal (jumlah revisi, *deliverable*, format).
2. **Deteksi scope creep**: melabeli tiap permintaan klien sebagai *dalam scope*, *di luar scope*, atau *abu-abu*.
3. **Estimasi biaya & deadline**: menghitung jam kerja tambahan dari tarif freelancer dan beban kerja di Google Calendar.
4. **Change order PDF + link persetujuan klien**: klien klik "Setuju" dan persetujuannya tercatat sebagai jejak tertulis.
5. **Approval gate (human-in-the-loop)**: tidak ada yang terkirim ke klien sebelum freelancer menyetujuinya.

## 3. Tech Stack
`TODO`: belum diputuskan (lihat [docs/brief.md](docs/brief.md)).

## 4. System Prerequisites
`TODO`

## 5. Environment Variables
Salin `.env.example` ke `.env`, lalu isi nilainya. Jangan pernah commit `.env`.

## 6. Getting Started
`TODO`

## 7. Usage Example
`TODO`

## 8. Demo Credentials
`TODO`. Seluruh data demo bersifat sintetis/fiktif.

## 9. License & Acknowledgments
`TODO`: tentukan lisensi (misalnya MIT). Cantumkan semua library, aset, dan alat bantu AI yang dipakai.

## Struktur Repo
```
.
├── docs/          # brief, catatan riset, proposal
├── frontend/      # antarmuka pengguna
├── backend/       # API, database, agen AI + tools
└── assets/        # screenshot untuk lampiran proposal, poster
```
