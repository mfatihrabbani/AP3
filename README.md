# 📱 Habit Tracker

Aplikasi pelacak kebiasaan sederhana berbasis web menggunakan **Go**, **HTMX**, dan **Tailwind CSS**.

## ✨ Fitur Utama

- **Manajemen Kebiasaan (CRUD)**
  - Tambah kebiasaan baru dengan nama, frekuensi (harian/mingguan), dan prioritas
  - Edit kebiasaan yang sudah ada
  - Hapus kebiasaan

- **Pencatatan Aktivitas (Tracking)**
  - Check-in harian untuk menandai kebiasaan yang sudah dilakukan
  - Toggle check-in (bisa dibatalkan)
  - Validasi otomatis agar tidak duplikasi check-in per hari

- **Visualisasi Progres (Analytics)**
  - Perhitungan **Streak** (hari berturut-turut) otomatis
  - **Completion Rate** harian dan mingguan
  - Badge prioritas berwarna (Merah = High, Kuning = Medium, Hijau = Low)

- **Penyimpanan Data (Persistence)**
  - Data tersimpan di file `data.json`
  - Data tidak hilang saat aplikasi ditutup

---

## 🛠️ Teknologi yang Digunakan

| Komponen | Teknologi |
|----------|-----------|
| Backend | Go (Standard Library `net/http`) |
| Frontend | HTMX + Tailwind CSS |
| Template Engine | `html/template` (bawaan Go) |
| Penyimpanan | JSON File |
| Icons | Phosphor Icons |

---

## 📦 Struktur Proyek

```
AP3/
├── cmd/
│   └── server/
│       └── main.go          # Entry point aplikasi
├── views/
│   ├── layout.html          # Template dasar (head, body)
│   ├── index.html           # Halaman utama
│   ├── habit_item.html      # Komponen habit item
│   └── habit_edit.html      # Form edit habit
├── public/                  # File statis (CSS, JS, gambar)
├── data.json                # Penyimpanan data
├── go.mod
└── README.md
```

---

## 🚀 Cara Menjalankan

### 1. Prasyarat

- **Go** versi 1.22 atau lebih baru
- Terminal / Command Prompt

### 2. Clone / Download Proyek

```bash
# Jika menggunakan Git
git clone <repository-url>
cd AP3
```

### 3. Jalankan Aplikasi

```bash
go run cmd/server/main.go
```

### 4. Buka di Browser

Buka [http://localhost:8081](http://localhost:8081)

---

## 📖 Cara Penggunaan

### Menambah Kebiasaan Baru
1. Isi nama kebiasaan di kolom input
2. Pilih frekuensi (Daily/Weekly)
3. Pilih prioritas (Low/Medium/High)
4. Klik tombol **Add Habit**

### Check-in Kebiasaan
- Klik tombol bulat di sebelah kiri nama kebiasaan
- Kebiasaan yang sudah di-check akan berubah warna hijau
- Klik lagi untuk membatalkan check-in

### Edit Kebiasaan
1. Hover mouse di atas kebiasaan
2. Klik ikon pensil (✏️)
3. Ubah data yang diinginkan
4. Klik **Save**

### Hapus Kebiasaan
1. Hover mouse di atas kebiasaan
2. Klik ikon tempat sampah (🗑️)
3. Konfirmasi penghapusan

---

## 📊 Statistik

| Metrik | Deskripsi |
|--------|-----------|
| **Today** | Persentase kebiasaan yang sudah di-check hari ini |
| **This Week** | Persentase penyelesaian minggu ini |
| **Total Habits** | Jumlah total kebiasaan |
| **Streak** | Jumlah hari berturut-turut check-in (per kebiasaan) |

---

## 📁 Format Data (data.json)

```json
{
  "habits": [
    {
      "id": "20251230205251000000",
      "title": "Minum 2L Air",
      "frequency": "daily",
      "priority": "high",
      "created_at": "2025-12-30T20:52:51+07:00",
      "checkins": ["2025-12-30"]
    }
  ]
}
```

---

## 🔧 Pengembangan Lebih Lanjut

Beberapa ide untuk pengembangan:
- [ ] Tambah reminder/notifikasi
- [ ] Grafik visual untuk statistik
- [ ] Export data ke CSV
- [ ] Mode gelap (Dark Mode)
- [ ] Multi-user support

---

## 📝 Lisensi

Proyek ini dibuat untuk keperluan pembelajaran.
