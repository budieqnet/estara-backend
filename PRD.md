# PRODUCT REQUIREMENTS DOCUMENT (PRD)

# AI-Powered Integrated Palm Oil Plantation Management Information System

| Item | Isi |
|---|---|
| Versi | 0.1 (DRAFT) |
| Status | Draft awal sebelum Discovery selesai |
| Fase terkait | Phase 2 — Requirement Engineering (draft dibuat lebih awal sebagai kerangka) |
| Pemilik produk | [diisi] |
| Tech stack | Go (backend) + JavaScript (frontend SPA) + Tailwind CSS + relational database |
| Dokumen terkait | Master Prompt (`prompt-go-js.md`), Project Charter, BRD, SRS, ADR |

---

## 0. Cara Membaca Dokumen Ini

Phase 0 (Discovery) dan Phase 1 (Business Analysis) belum selesai. Karena itu dokumen ini **bukan** deskripsi final perusahaan. Dokumen ini menetapkan kerangka produk dari Master Prompt, lalu setiap bagian divalidasi dan dilengkapi seiring Phase 0–2.

Penanda yang dipakai:

| Penanda | Arti |
|---|---|
| ⚑ | Bergantung pada fakta perusahaan atau SOP yang belum dikonfirmasi. Wajib divalidasi di Phase 0–1. |
| [TBD] | Nilai belum diketahui. Diisi dari Discovery. Tidak boleh ditebak. |
| [Usulan] | Usulan teknis dari sisi engineering, boleh disesuaikan. |
| Must / Should / Could / Won't | Prioritas MoSCoW. |
| R0–R5 | Rilis yang direncanakan (Bagian 14). |

Aturan penting:

- Tidak ada angka benchmark agronomi, standar pabrik, atau regulasi yang dikarang di dokumen ini. Semua target operasional berasal dari perusahaan atau sumber yang dikutip.
- Seluruh requirement berstatus DRAFT sampai disetujui pada Gate G2.
- Perubahan scope dicatat di Change Log (Bagian 21).

---

## 1. Ringkasan Eksekutif

Perusahaan perkebunan kelapa sawit mengelola proses panjang dari lahan, pembibitan, penanaman, pemeliharaan, panen, angkutan, pengolahan di pabrik, hingga penjualan. Data proses ini umumnya tersebar di berbagai formulir, spreadsheet, dan aplikasi terpisah ⚑.

Produk ini adalah sistem informasi terintegrasi yang:

1. Mendigitalkan proses inti dari hulu ke hilir secara bertahap.
2. Menyatukan data operasional dalam satu sumber kebenaran dengan hierarki **company → estate → afdeling → blok**.
3. Menyediakan KPI, dashboard, dan laporan yang akurat dan tepat waktu.
4. Menambahkan **AI Plantation Helper**: monitoring proaktif, deteksi anomali, asisten kontekstual, dan asisten pengetahuan berbasis RAG. AI berperan sebagai decision support dengan manusia tetap memegang keputusan.

Pendekatan: dibangun bertahap sebagai **modular monolith** (backend Go, frontend SPA JavaScript), diawali fondasi dan MVP, sedangkan AI dibangun setelah kualitas data dan KPI engine memadai.

---

## 2. Latar Belakang & Problem Statement

### 2.1 Hipotesis Masalah (untuk divalidasi di Phase 0–1)

| ID | Hipotesis masalah | Dampak yang diduga | Cara validasi |
|---|---|---|---|
| PH-01 | Pencatatan panen, angkutan, dan penerimaan di pabrik dilakukan manual atau terpisah ⚑ | Keterlambatan laporan, selisih data, duplikasi input | Wawancara dan inventaris dokumen |
| PH-02 | Data antardepartemen tidak terintegrasi ⚑ | Sulit membandingkan kebun vs pabrik, biaya vs produksi | Inventaris sistem dan data |
| PH-03 | Kualitas data tidak konsisten (kode blok, satuan, format) ⚑ | KPI tidak dapat dipercaya, AI tidak berguna | Profiling data contoh |
| PH-04 | Penyimpangan (restan, losses, biaya, stok) terdeteksi terlambat ⚑ | Kerugian operasional | Review kasus nyata |
| PH-05 | Pengetahuan SOP tersebar dan sulit ditemukan ⚑ | Praktik tidak seragam | Inventaris dokumen SOP |
| PH-06 | Manajemen tidak memiliki pandangan satu layar per estate ⚑ | Keputusan lambat | Wawancara manajemen |

### 2.2 Problem Statement (draft)

> Manajemen dan pelaksana operasional membutuhkan data perkebunan yang terintegrasi, akurat, dan tepat waktu agar dapat memantau kinerja, mendeteksi penyimpangan lebih awal, dan mengambil keputusan berbasis data. Kondisi saat ini ⚑ belum memenuhi kebutuhan tersebut.

Pernyataan ini diganti dengan Problem Statement hasil Phase 0 (task T0.4.1).

---

## 3. Visi, Tujuan, dan Non-Goals

### 3.1 Visi Produk

Menjadi satu sistem kerja harian yang dipercaya oleh seluruh lini perkebunan, dari mandor hingga manajemen, dengan asisten AI yang membantu menjelaskan *apa yang terjadi, kemungkinan penyebabnya, dan tindakan yang disarankan* berdasarkan data dan sumber yang dapat ditelusuri.

### 3.2 Tujuan Produk

| ID | Tujuan |
|---|---|
| G-01 | Digitalisasi proses bisnis inti secara bertahap, dimulai dari alur panen sampai penerimaan di pabrik ⚑ |
| G-02 | Satu sumber data terintegrasi dengan integritas referensial dan jejak audit |
| G-03 | Mengurangi pencatatan manual dan duplikasi data |
| G-04 | Laporan dan dashboard real-time atau near-real-time berdasarkan KPI yang disepakati |
| G-05 | Deteksi proaktif anomali dan penyimpangan |
| G-06 | Rekomendasi AI yang grounded, dapat ditelusuri, dan disetujui manusia |
| G-07 | Sistem yang aman, maintainable, testable, dan terdokumentasi |

### 3.3 Non-Goals (rilis awal)

- Membangun seluruh ERP sekaligus.
- Menggantikan sistem akuntansi yang sudah ada, kecuali diputuskan lain pada Phase 1 ⚑.
- Aplikasi mobile native. Antarmuka lapangan dilayani SPA responsif.
- AI mengambil keputusan atau menjalankan transaksi berisiko tinggi secara otomatis.
- Rekomendasi agronomi spesifik tanpa data, kondisi lapangan, dan sumber yang memadai.
- Microservices.

### 3.4 Prinsip Produk

1. Business first dan process first.
2. Data quality first. AI mengikuti, bukan mendahului.
3. Security by design.
4. Human in the loop.
5. Incremental: satu modul pada satu waktu.
6. Hindari overengineering.

---

## 4. Pengguna & Persona

Berikut peran umum di perkebunan sawit. Nama jabatan, wewenang, dan jumlah pengguna aktual ditentukan di Phase 1 ⚑.

| Peran | Kebutuhan utama | Konteks/perangkat | Scope data |
|---|---|---|---|
| Krani/pencatat panen | Input cepat hasil panen dan data harian tanpa kesalahan | Ponsel atau PC kantor afdeling; konektivitas bisa terbatas ⚑ | Afdeling |
| Mandor | Penugasan kerja, verifikasi pekerjaan, rekap harian | Ponsel | Afdeling/blok |
| Asisten Afdeling | Monitoring produksi, restan, pekerjaan, dan tenaga kerja afdeling | PC/ponsel | Afdeling |
| Manajer/Asisten Kepala Estate | Kinerja estate, biaya, kendala, approval | PC | Estate |
| Staf agronomi | Perencanaan dan realisasi pemupukan, inspeksi, pemantauan | PC/ponsel | Estate/region |
| Operator timbangan | Pencatatan tiket timbang akurat | PC di jembatan timbang ⚑ | Pabrik |
| Kepala pabrik | Throughput, rendemen, downtime, kualitas ⚑ | PC | Pabrik |
| Admin gudang | Penerimaan, pengeluaran, stok, opname | PC | Gudang |
| Staf pengadaan | PR/PO, vendor, penerimaan barang | PC | Perusahaan/estate |
| Staf SDM | Data karyawan, penugasan, kehadiran | PC | Perusahaan/estate |
| Staf keuangan | Biaya, anggaran, analisis biaya per hektare dan per kg | PC | Perusahaan |
| Manajemen puncak (GM/Direksi) | Dashboard lintas estate, tren, risiko | PC/tablet/ponsel | Perusahaan |
| Compliance/audit | Jejak audit, dokumen legal dan sertifikasi, traceability ⚑ | PC | Perusahaan |
| Admin sistem | Pengguna, role, konfigurasi, master data | PC | Seluruh sistem |

Persona mendalam (tujuan, frustrasi, alur kerja) disusun di T2.1.2 dan T4.1.1.

---

## 5. Ruang Lingkup Produk

### 5.1 Cakupan Domain

Domain mengikuti Bab 6 Master Prompt: A. Corporate & Master Data, B. Land, C. Nursery, D. Planting & Replanting, E. Agronomy, F. Harvest, G. Transport & Logistics, H. Mill ⚑, I. Inventory, J. Procurement, K. HR, L. Finance, M. Sales, N. Governance & Compliance, O. BI & Reporting, serta AI Plantation Helper.

Tidak semua domain dibangun pada rilis awal.

### 5.2 Alur Nilai Utama (kandidat MVP) ⚑

```
Panen blok ─► Catat hasil panen ─► TPH ─► Angkut (trip) ─► Timbang di pabrik ─► Penerimaan & grading
                                                                                      │
        Dashboard & KPI ◄── Rekonsiliasi kebun vs pabrik ◄───────────────────────────┘
              │
              └─► Alert rule-based ─► AI Insight (setelah data dan KPI matang)
```

Alur ini adalah kandidat karena umumnya paling dekat dengan nilai bisnis dan ketersediaan data. Keputusan MVP final diambil di M6.0 berdasarkan skoring.

### 5.3 Arsitektur Tingkat Tinggi

```
┌────────────────────────┐        REST/JSON (OpenAPI)        ┌───────────────────────────────┐
│  Frontend SPA          │ ────────────────────────────────► │  Backend Go (modular monolith) │
│  JavaScript + Tailwind │ ◄──────────── SSE (AI) ────────── │  ├─ api (HTTP)                 │
└────────────────────────┘                                    │  └─ worker (job, scheduler)    │
                                                              └──────┬──────────┬──────────────┘
                                                                     │          │
                                                          ┌──────────▼───┐  ┌───▼──────────────┐
                                                          │ Relational DB │  │ File/Object      │
                                                          │ (+GIS/vector) │  │ Storage          │
                                                          └──────────────┘  └──────────────────┘
                                                                     │
                                                          ┌──────────▼──────────┐
                                                          │ LLM/Embedding provider│ (data keluar dibatasi)
                                                          └─────────────────────┘
```

Detail ditetapkan di Phase 3 melalui ADR.

### 5.4 Di Luar Cakupan (awal)

- Payroll penuh, kecuali ditetapkan lain di Phase 1 ⚑. Pilihan awal: integrasi atau export ke sistem payroll yang ada.
- General ledger dan akuntansi penuh. Pilihan awal: cost accounting view dan integrasi dengan sistem akuntansi ⚑.
- Perangkat IoT, drone, dan citra satelit.
- Integrasi pihak luar yang tidak ada di Bagian 11 sampai ada kebutuhan resmi.

---

## 6. User Stories Contoh dengan Acceptance Criteria

Contoh berikut menunjukkan format target. Aturan yang ditandai ⚑ diganti dengan business rule final (`BR-xxx`) dari Phase 1.

### US-HRV-001 — Mencatat hasil panen harian

*Sebagai krani panen, saya ingin mencatat hasil panen per blok dan tanggal agar data produksi harian akurat dan langsung tersedia untuk laporan.*

```gherkin
Scenario: Krani berhasil mencatat hasil panen valid
  Given saya login sebagai krani dengan scope Afdeling A
  And blok B-01 berada di Afdeling A dan berstatus aktif
  When saya menyimpan catatan panen untuk B-01 pada tanggal hari ini dengan jumlah janjang 120
  Then catatan tersimpan dengan status "Submitted"
  And audit trail mencatat pengguna, waktu, dan nilai yang disimpan

Scenario: Blok di luar scope ditolak
  Given saya login sebagai krani dengan scope Afdeling A
  When saya mencoba menyimpan catatan panen untuk blok di Afdeling C
  Then sistem menolak dengan pesan akses tidak diizinkan
  And tidak ada data yang tersimpan

Scenario: Data tidak valid ditolak
  When saya menyimpan catatan dengan tanggal di masa depan atau jumlah janjang negatif
  Then sistem menampilkan pesan validasi per field
  And tidak ada data yang tersimpan

Scenario: Koreksi data memerlukan alasan ⚑
  Given catatan panen berstatus "Submitted"
  When saya mengubah jumlah janjang tanpa mengisi alasan koreksi
  Then perubahan ditolak
```

### US-PLT-004 — Pembatasan data berdasarkan scope

*Sebagai Asisten Afdeling A, saya hanya boleh melihat data Afdeling A agar kerahasiaan dan akuntabilitas data terjaga.*

```gherkin
Scenario: Daftar data dibatasi scope
  Given saya login sebagai Asisten Afdeling A
  When saya meminta daftar catatan panen untuk seluruh estate
  Then sistem hanya mengembalikan data Afdeling A
  And permintaan langsung ke data Afdeling C mengembalikan penolakan akses
```

### US-AI-001 — Insight AI berbasis evidence

*Sebagai manajer estate, saya ingin penjelasan AI atas penurunan produksi yang menyertakan evidence dan tingkat keyakinan agar saya dapat menilai apakah rekomendasinya layak ditindaklanjuti.*

```gherkin
Scenario: Insight menyertakan evidence dan batas pengetahuan
  Given KPI produksi Afdeling A turun melewati threshold yang dikonfigurasi
  When AI membuat insight
  Then insight memuat masalah, evidence, sumber data, penyimpangan, kemungkinan penyebab, rekomendasi, prioritas, confidence, dan informasi yang belum tersedia
  And fakta terkonfirmasi dibedakan dari kemungkinan penyebab
  And tidak ada benchmark atau SOP yang disebut tanpa sumber yang dapat ditelusuri

Scenario: AI tidak menembus hak akses
  Given saya tidak berhak melihat data Estate X
  When saya meminta AI menganalisis Estate X
  Then AI menolak dan tidak mengungkap data Estate X
```

---

## 7. Functional Requirements

Format ID: `FR-<KODE>-<nnn>`. Kolom **Rilis** adalah rencana awal (Bagian 14). Rincian user story, use case, dan acceptance criteria per requirement dikerjakan pada M2.2 untuk modul yang masuk scope rilis awal.

### 7.1 Platform & Keamanan (FR-PLT)

| ID | Requirement | Prioritas | Rilis |
|---|---|---|---|
| FR-PLT-001 | Login dan logout dengan session yang aman, session expiry, dan proteksi brute force | Must | R0 |
| FR-PLT-002 | Manajemen pengguna: buat, ubah, nonaktifkan, reset dan ganti password | Must | R0 |
| FR-PLT-003 | Role-based dan permission-based access control dengan permission granular | Must | R0 |
| FR-PLT-004 | Pembatasan data berdasarkan scope: company, estate, afdeling, lokasi, department, jabatan | Must | R0 |
| FR-PLT-005 | Audit trail perubahan data (siapa, kapan, apa, nilai sebelum/sesudah) yang tidak dapat diubah pengguna biasa | Must | R0 |
| FR-PLT-006 | Import dan export CSV/XLSX dengan dry-run dan laporan validasi per baris | Must | R0 |
| FR-PLT-007 | Lokalisasi Bahasa Indonesia, format tanggal/angka `id-ID`, satuan konsisten | Must | R0 |
| FR-PLT-008 | Approval workflow generik: pengaju, penyetuju, status, riwayat ⚑ | Should | R1 |
| FR-PLT-009 | Penguncian periode data setelah periode ditutup ⚑ | Should | R1 |
| FR-PLT-010 | Lampiran file (foto, dokumen) dengan batas tipe dan ukuran | Should | R1 |
| FR-PLT-011 | Konfigurasi aturan dan threshold tanpa deploy ulang | Should | R2 |
| FR-PLT-012 | Notifikasi in-app; kanal eksternal sesuai kebutuhan | Should / Could | R2 |
| FR-PLT-013 | Single Sign-On (OIDC) bila perusahaan sudah memiliki identity provider ⚑ | Could | R3 |

### 7.2 Master Data & Organisasi (FR-MD)

| ID | Requirement | Prioritas | Rilis |
|---|---|---|---|
| FR-MD-001 | Hierarki Company → Business Unit → Estate → Afdeling → Blok (sub-blok bila diperlukan ⚑) | Must | R0 |
| FR-MD-002 | Atribut blok: luas, tahun tanam, varietas, populasi, jenis tanah, status tanaman ⚑ | Must | R0 |
| FR-MD-003 | Kode unik dan aturan penamaan yang konsisten | Must | R0 |
| FR-MD-004 | Master data yang sudah dipakai transaksi dinonaktifkan, tidak dihapus | Must | R0 |
| FR-MD-005 | Master data pendukung: karyawan, jabatan, vendor, customer, material, equipment, kendaraan, gudang, cost center (subset sesuai kebutuhan rilis) | Must | R1 |
| FR-MD-006 | Riwayat perubahan atribut penting dengan tanggal efektif | Should | R1 |
| FR-MD-007 | Tata kelola data: pemilik data dan proses permintaan perubahan ⚑ | Should | R1 |
| FR-MD-008 | Import batas blok (GeoJSON/Shapefile) dan tampilan peta ⚑ | Should | R2 |

### 7.3 Panen (FR-HRV)

| ID | Requirement | Prioritas | Rilis |
|---|---|---|---|
| FR-HRV-001 | Pencatatan hasil panen per tanggal, blok, dan pemanen/kelompok ⚑ | Must | R1 |
| FR-HRV-002 | Validasi: blok valid dan dalam scope, tanggal tidak di masa depan, nilai tidak negatif, pencegahan duplikasi sesuai aturan ⚑ | Must | R1 |
| FR-HRV-003 | Koreksi data dengan alasan, jejak audit, dan approval sesuai business rule ⚑ | Must | R1 |
| FR-HRV-004 | Rekap harian, mingguan, bulanan per blok, afdeling, estate | Must | R1 |
| FR-HRV-005 | Pencatatan restan ⚑ | Should | R1 |
| FR-HRV-006 | Penugasan dan rotasi panen ⚑ | Should | R2 |
| FR-HRV-007 | Target panen vs realisasi | Should | R2 |
| FR-HRV-008 | Pencatatan kualitas panen dan losses ⚑ | Could | R2 |
| FR-HRV-009 | Premi panen ⚑ | Could | R3 |

### 7.4 Transport & Logistik (FR-TRP)

| ID | Requirement | Prioritas | Rilis |
|---|---|---|---|
| FR-TRP-001 | Pencatatan trip: asal (TPH), kendaraan, driver, waktu, tujuan, estimasi tonase | Must | R1 |
| FR-TRP-002 | Status trip (direncanakan, berangkat, tiba, selesai, dibatalkan) | Must | R1 |
| FR-TRP-003 | Keterkaitan trip dengan data panen dan tiket timbang | Must | R1 |
| FR-TRP-004 | Perencanaan angkutan dan penjadwalan kendaraan | Should | R1 |
| FR-TRP-005 | Pencatatan BBM dan biaya angkut (internal atau vendor ⚑) | Should | R2 |
| FR-TRP-006 | Utilisasi kendaraan dan waktu tempuh | Should | R2 |

### 7.5 Pabrik & Timbangan (FR-MIL) ⚑

Seluruh bagian ini hanya berlaku jika perusahaan memiliki pabrik atau menerima data timbangan.

| ID | Requirement | Prioritas | Rilis |
|---|---|---|---|
| FR-MIL-001 | Tiket timbang masuk/keluar (gross, tare, net); perubahan hanya dengan jejak audit dan approval | Must | R1 |
| FR-MIL-002 | Integrasi timbangan atau input manual terkontrol | Must | R1 |
| FR-MIL-003 | Grading/sortasi TBS dan potongan ⚑ | Should | R1 |
| FR-MIL-004 | Rekonsiliasi berat kebun vs penerimaan pabrik | Must | R1 |
| FR-MIL-005 | Produksi CPO dan kernel, stok tangki/silo | Should | R4 |
| FR-MIL-006 | Rendemen, losses, throughput | Should | R4 |
| FR-MIL-007 | Downtime, maintenance, laboratorium, QC, limbah | Could | R4 |

### 7.6 Agronomi & Pemeliharaan (FR-AGR)

| ID | Requirement | Prioritas | Rilis |
|---|---|---|---|
| FR-AGR-001 | Rencana dan realisasi pemupukan per blok (jenis, dosis, tanggal, tenaga). Dosis berasal dari rencana staf agronomi, bukan ditentukan sistem ⚑ | Must | R2 |
| FR-AGR-002 | Pekerjaan pemeliharaan (gulma, hama, penyakit, pruning, drainase) dengan perencanaan, eksekusi, dan verifikasi | Should | R2 |
| FR-AGR-003 | Inspeksi lapangan dengan foto dan lokasi | Should | R2 |
| FR-AGR-004 | Pemantauan hama dan penyakit | Should | R2 |
| FR-AGR-005 | Keterkaitan pemakaian material dengan inventory | Should | R2 |

### 7.7 Inventory & Gudang (FR-INV)

| ID | Requirement | Prioritas | Rilis |
|---|---|---|---|
| FR-INV-001 | Gudang dan item (pupuk, pestisida, suku cadang, BBM, alat) | Must | R2 |
| FR-INV-002 | Mutasi stok: penerimaan, pengeluaran, transfer, penyesuaian dengan jejak audit | Must | R2 |
| FR-INV-003 | Stok opname dan selisih | Should | R2 |
| FR-INV-004 | Minimum, maksimum, safety stock dan peringatan | Should | R2 |
| FR-INV-005 | Dead stock dan slow-moving | Could | R3 |
| FR-INV-006 | Valuasi stok (metode ditetapkan keuangan ⚑) | Could | R3 |

### 7.8 Procurement (FR-PRC)

| ID | Requirement | Prioritas | Rilis |
|---|---|---|---|
| FR-PRC-001 | Purchase requisition dengan approval | Should | R2 |
| FR-PRC-002 | Purchase order dan data vendor | Should | R2 |
| FR-PRC-003 | Penerimaan barang terhubung ke inventory | Should | R2 |
| FR-PRC-004 | Invoice matching dan evaluasi supplier ⚑ | Could | R3 |

### 7.9 SDM, Keuangan, Penjualan, Compliance, dan Upstream

Bagian ini berisi epic tingkat tinggi. Rincian dikerjakan pada Phase 2 setelah prioritas ditetapkan.

| ID | Epic | Prioritas | Rilis |
|---|---|---|---|
| FR-HR-001 | Penugasan kerja, kehadiran, produktivitas tenaga kerja ⚑ | Should | R3 |
| FR-HR-002 | Cuti, lembur, pelatihan, K3 ⚑ | Could | R5 |
| FR-HR-003 | Payroll penuh. Awal: integrasi atau export ke sistem yang ada ⚑ | Won't (awal) | — |
| FR-FIN-001 | Anggaran dan cost center | Should | R3 |
| FR-FIN-002 | Biaya operasional, biaya per hektare, per kg TBS, per kg CPO ⚑ | Should | R3 |
| FR-FIN-003 | Akuntansi penuh (GL, AP, AR). Awal: integrasi ⚑ | Won't (awal) | — |
| FR-SAL-001 | Kontrak, sales order, pengiriman, invoice, piutang ⚑ | Could | R4–R5 |
| FR-CMP-001 | Dokumen legal, ISPO/RSPO bila relevan ⚑, traceability TBS ke blok | Could | R5 |
| FR-CMP-002 | Manajemen risiko dan jejak audit lanjutan | Could | R5 |
| FR-LND-001 | Legalitas lahan, pemetaan, riwayat lahan | Could | R5 |
| FR-NUR-001 | Pembibitan: stok bibit, mortalitas, distribusi | Could | R5 |
| FR-PLN-001 | Perencanaan tanam dan replanting, monitoring TBM | Could | R5 |

### 7.10 BI & Pelaporan (FR-BI)

| ID | Requirement | Prioritas | Rilis |
|---|---|---|---|
| FR-BI-001 | Dashboard operasional per estate dan afdeling | Must | R1 |
| FR-BI-002 | KPI sesuai KPI Catalog dengan definisi yang terversi | Must | R1 |
| FR-BI-003 | Drill-down company → estate → afdeling → blok | Must | R1 |
| FR-BI-004 | Export laporan ke CSV/XLSX/PDF | Should | R1 |
| FR-BI-005 | Analisis tren dan perbandingan historis | Should | R2 |
| FR-BI-006 | Laporan terjadwal | Could | R3 |
| FR-BI-007 | Forecasting (setelah data historis memadai) | Could | R5 |

---

## 8. AI Requirements

AI adalah decision support. Pendekatan hybrid: perhitungan, validasi, dan threshold dilakukan secara deterministik; LLM digunakan untuk interpretasi, penjelasan, dan rekomendasi.

| ID | Requirement | Prioritas | Rilis |
|---|---|---|---|
| FR-AI-001 | Skor dan indikator kualitas data per estate dan modul | Must | R2 |
| FR-AI-002 | Rule-based alert dengan threshold yang dapat dikonfigurasi dan siklus hidup alert (open, acknowledged, resolved, dismissed) | Must | R2 |
| FR-AI-003 | Deteksi anomali statistik (tren, perbandingan periode, deviasi) untuk KPI utama | Should | R3 |
| FR-AI-004 | Asisten kontekstual berdasarkan halaman (estate, afdeling, blok, periode) dengan respons streaming | Should | R3 |
| FR-AI-005 | Format AI Insight (Master Prompt Bab 7.2) dengan pembedaan fakta, observasi, penyebab mungkin, dan informasi yang tidak diketahui | Must | R3 |
| FR-AI-006 | Asisten pengetahuan berbasis RAG dengan citation, versioning dokumen, dan access control | Should | R4 |
| FR-AI-007 | Human-in-the-loop: insight ditinjau manusia; tidak ada tindakan berisiko tinggi otomatis | Must | R3 |
| FR-AI-008 | Umpan balik pengguna atas insight dan audit trail AI (input, konteks, output, versi prompt/model) | Must | R3 |
| FR-AI-009 | AI hanya mengakses data sesuai hak akses pengguna yang bertanya | Must | R3 |
| FR-AI-010 | AI tidak mengarang SOP, benchmark, atau regulasi; menyatakan informasi yang kurang | Must | R3 |
| FR-AI-011 | Evaluasi berkala dengan golden set (groundedness, hallucination, akurasi citation, false positive/negative, kalibrasi confidence) | Must | R4 |
| FR-AI-012 | Analitik prediktif, bersyarat pada kecukupan data historis | Could | R5 |
| FR-AI-013 | AI agent, bersyarat pada guardrails yang matang | Won't (awal) | — |

Persyaratan AI tambahan:

- **Privasi data:** kebijakan data apa yang boleh dikirim ke provider LLM/embedding eksternal ditetapkan di ADR-009 sebelum fitur AI dibangun ⚑.
- **Biaya dan latensi:** anggaran biaya per insight dan batas latensi ditetapkan setelah prototipe [TBD].
- **Metrik kualitas AI:** target groundedness, false positive rate, dan acceptance rate ditetapkan setelah golden set pertama tersedia [TBD].
- **Keamanan AI:** pertahanan terhadap prompt injection, RAG poisoning, kebocoran data, dan penyalahgunaan tool.

---

## 9. Non-Functional Requirements

Format ID: `NFR-<KATEGORI>-<nnn>`. Angka bertanda [Usulan] adalah titik awal engineering dan disepakati dengan bisnis di M2.3.

| ID | Kategori | Requirement |
|---|---|---|
| NFR-PERF-001 | Performa | Respons API baca standar p95 ≤ 500 ms pada volume data uji terukur [Usulan] |
| NFR-PERF-002 | Performa | Dashboard utama tampil ≤ 3 detik pada volume data realistis [Usulan] |
| NFR-PERF-003 | Performa | Daftar data memakai pagination dan filter di sisi server |
| NFR-CAP-001 | Kapasitas | Jumlah pengguna, transaksi per hari, dan pertumbuhan data diisi dari Discovery [TBD] |
| NFR-AVL-001 | Ketersediaan | Target ketersediaan dan jendela pemeliharaan ditetapkan bersama bisnis [TBD] |
| NFR-AVL-002 | Pemulihan | RPO dan RTO ditetapkan bersama bisnis [TBD]; backup otomatis dan uji restore berkala |
| NFR-SEC-001 | Keamanan | Mengikuti kontrol keamanan Bab 14 Master Prompt (authn, authz, input validation, CSRF, CORS, security headers, rate limiting, secrets) |
| NFR-SEC-002 | Keamanan | Password disimpan dengan hashing modern (argon2id atau bcrypt); tidak ada token sensitif di `localStorage` |
| NFR-SEC-003 | Keamanan | Pemindaian kerentanan dependency (`govulncheck`, `npm audit`) pada setiap build |
| NFR-AUD-001 | Audit | Perubahan data penting dan event keamanan tercatat dan dapat ditelusuri |
| NFR-USE-001 | Usabilitas | Antarmuka Bahasa Indonesia; alur input lapangan nyaman di ponsel |
| NFR-USE-002 | Kompatibilitas | Mendukung dua versi mayor terbaru Chrome, Edge, Firefox, Safari, dan Chrome Android [Usulan] |
| NFR-USE-003 | Aksesibilitas | Navigasi keyboard, kontras, dan label form dasar |
| NFR-OFF-001 | Offline | Kemampuan offline untuk input lapangan hanya dibangun jika Discovery menunjukkan kebutuhan ⚑ |
| NFR-MNT-001 | Maintainability | Kode lolos linter dan type check di CI; test otomatis pada domain dan service layer dengan target coverage [Usulan: ≥ 80%] |
| NFR-MNT-002 | Maintainability | Dokumentasi (OpenAPI, ERD, dictionary, ADR) sesuai implementasi |
| NFR-OBS-001 | Observability | Structured log, metrics, health/readiness endpoint, request ID |
| NFR-DAT-001 | Data | Retensi data dan kebijakan arsip ditetapkan bersama bisnis dan regulasi yang berlaku [TBD] |
| NFR-DAT-002 | Data | Waktu disimpan UTC; ditampilkan sesuai zona waktu estate |
| NFR-DAT-003 | Data | Uang, berat, dan kuantitas stok tidak memakai floating point |

---

## 10. Data Requirements

### 10.1 Entitas Inti (konseptual)

Company, Business Unit, Estate, Afdeling, Block, Planting Year/Variety, Employee, Position, Vendor, Customer, Material, Equipment, Vehicle, Warehouse, Cost Center, User, Role, Permission, Harvest Record, Trip, Weighbridge Ticket, Stock Movement, Fertilization Record, Alert, AI Insight, Knowledge Document. Model data final disusun di Phase 3.

### 10.2 Aturan Data

- Integritas referensial dan constraint di database.
- Dimensi kualitas data: kelengkapan, konsistensi, validitas, ketepatan waktu, keunikan.
- Setiap tabel memiliki dokumentasi: tujuan, field, tipe, kunci, constraint, index, validasi, pemilik data.
- Schema dikelola dengan SQL migrations sebagai source of truth.
- Pemilik data (data owner) ditetapkan per domain ⚑.

### 10.3 Migrasi dan Data Awal

- Sumber data historis dan formatnya ditentukan di Phase 0 (T0.3.2) ⚑.
- Strategi migrasi, rekonsiliasi, dan rehearsal dikerjakan pada M8.3 dan M10.4.
- Data historis yang buruk tidak dimigrasi apa adanya; ditandai, dibersihkan, atau dikecualikan dengan persetujuan pemilik data.

---

## 11. Integration Requirements

| ID | Integrasi | Tujuan | Status |
|---|---|---|---|
| INT-001 | Timbangan (weighbridge) | Menerima data tiket timbang | ⚑ bergantung PKS/perangkat |
| INT-002 | Sistem akuntansi/ERP | Export biaya dan transaksi | ⚑ bergantung sistem yang ada |
| INT-003 | Import GIS | Batas blok dan peta | ⚑ opsional awal |
| INT-004 | Email/WhatsApp | Notifikasi dan laporan | Opsional |
| INT-005 | Identity provider (OIDC) | SSO | ⚑ bila tersedia |
| INT-006 | Provider LLM dan embedding | Fitur AI | Sesuai ADR-009 dan kebijakan data |
| INT-007 | Excel/CSV | Import dan export massal | Wajib sejak R0 |

---

## 12. Batasan Teknis & Keputusan Arsitektur

Stack ditetapkan di Master Prompt Bab 5. Ringkasan:

| Lapisan | Keputusan |
|---|---|
| Backend | Go, modular monolith, REST JSON, kontrak OpenAPI |
| Frontend | JavaScript (TypeScript direkomendasikan), SPA, Tailwind CSS; framework dipilih via ADR-005 |
| Database | Relational (MySQL atau PostgreSQL via ADR-001) |
| Deployment | Linux Server; binary `api` dan `worker`; reverse proxy dan aset statis frontend |
| AI | Orkestrasi di Go; LLM, embedding, dan vector store via ADR-009 |

Keputusan yang masih terbuka dicatat sebagai ADR-001 sampai ADR-010 dan diputuskan di Phase 3 setelah spike. Versi teknologi diverifikasi di awal Phase 5 dan dicatat di `docs/architecture/technology-stack.md`.

---

## 13. Metrik Keberhasilan

Baseline dan target diisi dari Discovery dan KPI Catalog. Jangan menetapkan angka tanpa baseline.

### 13.1 Metrik Produk dan Adopsi

| ID | Metrik | Definisi | Baseline | Target |
|---|---|---|---|---|
| SM-01 | Adopsi pengguna | Persentase pengguna terdaftar yang aktif mingguan | [TBD] | [TBD] |
| SM-02 | Ketepatan waktu data | Persentase data panen yang diinput dalam batas waktu yang disepakati dari kejadian | [TBD] | [TBD] |
| SM-03 | Kelengkapan data | Persentase field wajib terisi dan valid pada modul aktif | [TBD] | [TBD] |
| SM-04 | Waktu penyusunan laporan | Waktu dari akhir hari kerja sampai laporan produksi harian tersedia | [TBD] | [TBD] |
| SM-05 | Pengurangan input ganda | Jumlah dokumen/spreadsheet manual yang digantikan | [TBD] | [TBD] |
| SM-06 | Selisih rekonsiliasi | Selisih berat kebun vs penerimaan pabrik yang terlihat dan ditindaklanjuti ⚑ | [TBD] | [TBD] |

### 13.2 Metrik AI

| ID | Metrik | Definisi | Target |
|---|---|---|---|
| SM-AI-01 | Groundedness | Proporsi klaim insight yang didukung evidence atau sumber | [TBD setelah golden set] |
| SM-AI-02 | False positive rate alert/anomali | Alert yang dinilai tidak relevan oleh pengguna | [TBD] |
| SM-AI-03 | Acceptance rate insight | Insight yang dinilai berguna dan ditindaklanjuti | [TBD] |
| SM-AI-04 | Akurasi citation | Citation yang benar mengarah ke dasar klaim | [TBD] |
| SM-AI-05 | Biaya dan latensi per insight | Biaya dan waktu respons rata-rata | [TBD setelah prototipe] |

### 13.3 Metrik Bisnis

Metrik bisnis (misalnya produktivitas, biaya per hektare, biaya per kg) mengikuti KPI Catalog dari T1.5.1. Target ditetapkan oleh perusahaan, bukan oleh dokumen ini.

---

## 14. Rencana Rilis (Hipotesis)

Rencana ini adalah hipotesis awal. Isi MVP final ditetapkan pada M6.0, dan jadwal kalender dibuat setelah Project Charter disetujui.

| Rilis | Tema | Isi utama | Kriteria keluar (ringkas) |
|---|---|---|---|
| R0 | Foundation | Auth, RBAC, data scope, audit trail, hierarki master data, import, CI | Walking skeleton lolos (G5) |
| R1 | MVP (kandidat) | Master data pendukung, panen, transport, timbangan/penerimaan ⚑, KPI dan dashboard dasar | MVP disetujui pengguna (G6) |
| R2 | Operasional lanjutan | Agronomi, inventory, procurement dasar, kualitas data, rule-based alert | Modul lolos Definition of Done |
| R3 | Pendukung & AI awal | SDM operasional, biaya dasar, deteksi anomali, asisten kontekstual | Evaluasi AI awal lolos |
| R4 | Pabrik lanjutan & pengetahuan | Rendemen dan losses ⚑, penjualan ⚑, RAG, insight lengkap | Evaluasi RAG dan guardrails lolos (G7) |
| R5 | Ekspansi | Land, nursery, planting, compliance ⚑, prediktif bersyarat | Ditentukan kemudian |

Aturan rilis:

- Satu modul dikerjakan pada satu waktu mengikuti Module Delivery Workflow (Master Prompt Bab 9, Phase 6).
- Rilis tidak dimulai sebelum rilis sebelumnya lolos review dan, bila diperlukan, disetujui.
- AI tidak dimulai sebelum data, business rules, dan KPI engine tersedia.

---

## 15. Asumsi, Dependensi, dan Batasan

### 15.1 Asumsi

| ID | Asumsi | Dampak bila salah |
|---|---|---|
| A-01 | Perusahaan memiliki beberapa estate dengan hierarki estate → afdeling → blok ⚑ | Model data dan scope berubah |
| A-02 | Pengguna bersedia memindahkan pencatatan dari kertas/spreadsheet ke sistem | Adopsi rendah |
| A-03 | Konektivitas memadai di titik input utama ⚑ | Perlu PWA/offline atau input via kantor afdeling |
| A-04 | SOP dan target operasional tersedia dari perusahaan | AI tidak dapat memberi rekomendasi berbasis standar |
| A-05 | Waktu pengerjaan harian developer belum diketahui; jadwal memakai asumsi sementara [TBD] | Estimasi jadwal bergeser |
| A-06 | Satu perusahaan sebagai pengguna (single-tenant). Jika multi-perusahaan/produk, arsitektur perlu ditinjau ⚑ | Perubahan desain data dan keamanan |

### 15.2 Dependensi

- Akses ke narasumber kunci (manajemen, asisten, agronomi, pabrik, gudang, keuangan).
- Contoh data dan dokumen (formulir, laporan, spreadsheet, SOP).
- Keputusan perusahaan tentang kebijakan data untuk layanan AI eksternal.
- Perangkat dan jaringan di titik input.

### 15.3 Batasan

- Stack: Go + JavaScript + Tailwind + relational database + Linux (Master Prompt Bab 5).
- Pendekatan bertahap dan Daily Execution (Master Prompt Bab 10–11).
- Sumber daya pengembangan terbatas [TBD]; kapasitas dan kurva belajar Go dan JavaScript diperhitungkan di estimasi.

---

## 16. Risiko

| ID | Risiko | Dampak | Kemungkinan | Mitigasi |
|---|---|---|---|---|
| RK-01 | Data historis tidak lengkap atau tidak konsisten | Tinggi | Tinggi ⚑ | Data quality framework sejak awal; AI ditunda sampai data memadai |
| RK-02 | Adopsi pengguna rendah | Tinggi | Sedang | Libatkan pengguna di Phase 4; UI sederhana; pelatihan; UAT per peran |
| RK-03 | Scope creep menjadi ERP penuh | Tinggi | Tinggi | MVP berbasis skoring; Change Log; satu modul per waktu |
| RK-04 | Business rule tidak terdokumentasi (pengetahuan tacit) | Tinggi | Tinggi ⚑ | Katalog `BR-xxx` dan validasi dengan pemilik proses |
| RK-05 | Konektivitas lapangan buruk | Sedang | Sedang ⚑ | Validasi di Discovery; evaluasi PWA/offline hanya bila terbukti perlu |
| RK-06 | Kurva belajar Go dan JavaScript/framework baru | Sedang | Sedang | Learning track per milestone; spike time-boxed; tetap pada library minimal |
| RK-07 | Terlalu banyak keputusan teknologi sekaligus | Sedang | Sedang | ADR terjadwal di Phase 3; kandidat dibatasi |
| RK-08 | Halusinasi atau rekomendasi AI yang salah | Tinggi | Sedang | Hybrid architecture, guardrails, citation, human-in-the-loop, evaluasi berkala |
| RK-09 | Kebocoran data ke provider AI eksternal | Tinggi | Sedang | Minimisasi konteks, kebijakan data (ADR-009), penegakan authorization sebelum retrieval |
| RK-10 | Integrasi timbangan tidak standar | Sedang | Sedang ⚑ | Spike awal; fallback input manual terkontrol |
| RK-11 | Perubahan stack di tengah proyek menyebabkan pekerjaan ulang | Sedang | Sedang | Tinjau keputusan tercatat; catat di Decision Log dan Change Log; jangan menggunakan artefak spesifik stack lama |
| RK-12 | Ketergantungan pada satu orang (bus factor) dan dokumentasi tertinggal | Sedang | Sedang | Dokumentasi sebagai deliverable; `PROJECT_CONTEXT.md` |
| RK-13 | Kerentanan dependency atau supply chain | Sedang | Sedang | `govulncheck`, `npm audit`, lockfile, review dependency baru |

---

## 17. Pertanyaan Terbuka

| ID | Pertanyaan | Mempengaruhi | Dijawab di |
|---|---|---|---|
| OQ-01 | Profil perusahaan, jumlah estate, luas lahan, afdeling, blok, karyawan | Skala, scope, kapasitas | T0.2.1–T0.2.2 |
| OQ-02 | Apakah perusahaan memiliki pabrik sendiri? | Scope modul Mill dan timbangan | T0.2.3 |
| OQ-03 | Bagaimana data dicatat saat ini (Excel, aplikasi, kertas)? | Migrasi, integrasi | T0.3.1–T0.3.2 |
| OQ-04 | Masalah utama yang paling mahal bagi bisnis | Prioritas MVP | T0.4.1 |
| OQ-05 | Budget, tim, dan jam kerja realistis per hari | Jadwal | T0.1.3, T0.4.4 |
| OQ-06 | Kondisi konektivitas dan perangkat di lapangan | PWA/offline, desain UI | T0.2.4, T0.3.3 |
| OQ-07 | Apakah sistem untuk satu perusahaan atau beberapa perusahaan/produk komersial? | Multi-tenancy, keamanan | T0.4.3 |
| OQ-08 | Kebijakan data untuk layanan AI eksternal (boleh/tidak, data apa) | Arsitektur AI | M3.7 |
| OQ-09 | Apakah ada identity provider (SSO) yang harus dipakai? | Authentication | M3.2 |
| OQ-10 | Sistem akuntansi dan payroll yang ada, dan batas integrasinya | Scope keuangan dan SDM | M1.3 |
| OQ-11 | Preferensi TypeScript atau JavaScript murni, dan kandidat framework frontend | ADR-005 | M3.2 |
| OQ-12 | SOP, target, dan standar resmi mana yang menjadi acuan perusahaan | Business rules, KPI, RAG | M1.4–M1.5 |

---

## 18. Ketertelusuran (Traceability)

```
Problem/Goal (G-xx) → Business Requirement (BRD) → Business Rule (BR-xxx)
        → Functional Requirement (FR-xxx) → User Story / Acceptance Criteria
        → Design (ADR, ERD, OpenAPI) → Test Case → Release
```

Matriks ketertelusuran dibuat pada T2.4.3 dan diperbarui setiap perubahan scope.

---

## 19. Kriteria Persetujuan PRD (Gate G2)

PRD v1.0 dapat disetujui bila:

1. Setiap tanda ⚑ dan [TBD] pada scope rilis awal telah diselesaikan atau dinyatakan sebagai risiko yang diterima.
2. Persona dan peran sudah divalidasi dengan pengguna nyata.
3. Setiap FR rilis awal memiliki acceptance criteria dan terhubung ke business rule dan KPI.
4. NFR memiliki angka yang disepakati dengan bisnis.
5. Rencana rilis, prioritas, dan MVP disetujui.
6. Risiko dan asumsi diperbarui.

---

## 20. Glosarium

| Istilah | Penjelasan |
|---|---|
| Estate | Unit kebun di bawah perusahaan, terdiri dari beberapa afdeling |
| Afdeling | Subdivisi estate yang dikelola seorang asisten, terdiri dari beberapa blok |
| Blok | Unit area tanam terkecil yang umum dipakai untuk pencatatan |
| TBS / FFB | Tandan Buah Segar / Fresh Fruit Bunches |
| Janjang | Satuan tandan buah |
| Brondolan | Buah sawit yang lepas dari tandan |
| TPH | Tempat Pengumpulan Hasil, titik penampungan hasil panen sebelum diangkut |
| Restan | Buah matang yang sudah dipanen atau siap panen tetapi belum terangkut ke pabrik |
| TBM / TM | Tanaman Belum Menghasilkan / Tanaman Menghasilkan |
| PKS | Pabrik Kelapa Sawit |
| Rendemen / OER | Perbandingan hasil minyak terhadap TBS yang diolah ⚑ (definisi resmi mengikuti perusahaan) |
| CPO | Crude Palm Oil |
| Kernel | Inti sawit hasil pengolahan |
| Jembatan timbang | Timbangan kendaraan untuk menentukan berat bruto, tara, dan netto |
| Premi panen | Insentif untuk pemanen ⚑ |
| ISPO / RSPO | Skema sertifikasi keberlanjutan sawit |
| RAG | Retrieval-Augmented Generation: jawaban LLM yang berbasis dokumen yang diambil |
| ADR | Architecture Decision Record |
| SPA | Single Page Application |
| MoSCoW | Must / Should / Could / Won't |

---

## 21. Riwayat Dokumen dan Persetujuan

### Riwayat Versi

| Versi | Tanggal | Perubahan | Penulis |
|---|---|---|---|
| 0.1 | [diisi] | Draft awal dari Master Prompt v2 (Go + JavaScript) | [diisi] |

### Change Log Scope

| Tanggal | Perubahan | Dampak | Disetujui oleh |
|---|---|---|---|
| — | — | — | — |

### Persetujuan

| Peran | Nama | Tanggal | Status |
|---|---|---|---|
| Product Owner | [diisi] | | Menunggu |
| Sponsor/Manajemen | [diisi] | | Menunggu |
| Perwakilan pengguna | [diisi] | | Menunggu |
