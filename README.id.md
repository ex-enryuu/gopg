# gopg (go project generator)

[English](README.md) | **Bahasa Indonesia**

tool CLI sederhana untuk membuat kerangka project backend Go

## Instalasi

Install langsung dari GitHub:
```bash
go install github.com/ex-enryuu/gopg@latest
```

Atau clone repository, lalu install program nya :
```bash
git clone https://github.com/ex-enryuu/gopg.git
cd gopg
go install
```

`go install` menaruh program di folder bin milik Go (biasanya di `%USERPROFILE%\go\bin` di Windows), pastikan `PATH` folder nya sudah ada di Environment Variables

## Cara Pakai

### Membuat project biasa
Pindah ke folder tempat project ingin dibuat, lalu jalankan : 
```bash
gopg init <nama-project>
```
Contoh :
```bash
gopg init be-example
```

### Membuat project dengan database
```bash
gopg init <nama-project> --db postgres
```
Jangan lupa untuk mengisi koneksi database di `.env` sebelum menjalankan project. Database yang tersedia saat ini : 
- postgres

### Menambahkan module 
Jalankan dari dalam folder project :
```bash
gopg add <module>
```
Contoh :
```bash
gopg add user
```

## Project yang dihasilkan
### Struktur project
```
be-example/
├── api/
|   └── user/        (hanya dengan `add`)
|       ├── controller/
|       ├── entity/
|       ├── interfaces/
|       ├── model/
|       ├── repository/
|       └── service/
├── config/
|   └── database.go   (hanya dengan `--db`)
├── constants/
├── helper/
├── sql/              (hanya dengan `--db`)
├── .env
├── .env.example
├── .gitignore
├── go.mod
└── main.go
```
### Fungsi folder

#### init <nama-project> || init <nama-project> --db postgres
| Folder | Fungsi |
| --- | --- |
| `api/` | tempat semua module, satu folder per fitur |
| `config/` | menyiapkan infrastruktur, misalnya koneksi database |
| `constants/` | nilai tetap yang dipakai di banyak tempat |
| `helper/` | fungsi bantu yang dipakai di mana-mana, misalnya membaca `.env` |
| `sql/` | skrip SQL seperti `CREATE TABLE` (hanya dengan `--db`) |

#### add <nama module>
| Folder | Fungsi |
|---|---|
| `controller/` | menerima request dan mengirim response |
| `service/` | logika bisnis |
| `repository/` | query ke database |
| `entity/` | struct yang mewakili tabel database |
| `model/` | struct untuk request dan response API |
| `interfaces/` | interface untuk service dan repository |

Setelah project dibuat, `go mod tidy` dan `go fmt` dijalankan otomatis. Project hasil generate bisa langsung di jalankan juga :
```
cd <nama-project>
go run .
```

## Tambahan
Folder yang masih kosong berisi `.gitkeep` supaya folder itu tetap ikut tersimpan saat di push ke repository Git. Boleh dihapus setelah folder tersebut berisi file lain
