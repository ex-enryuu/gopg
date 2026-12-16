# go project generator

tool CLI sederhana untuk membuat kerangka project backend Go

## Instalasi

Clone repository, lalu install program nya :
```bash
git clone https://github.com/ex-enryuu/go-project-generator.git
cd go-project-generator
go install
```

`go install` menaruh program di folder bin milik Go (biasanya di `%USSERPROFILE%\go\bin` di Windows), pastikan `PATH` folder nya sudah ada di Environment Variables

## Cara Pakai
Pindah ke `PATH` tempat project ingin dibuat, lalu jalankan : 
```bash
crud-generator init <nama-project>
```
Contoh :
```bash
crud-generator init be-example
```

## Project yang dihasilkan

```
be-example/
├── api/
├── config/
├── constants/
├── helper/
├── sql/
├── .env
├── .env.example
├── .gitignore
├── go.mod
└── main.go
```

Project hasil generate bisa langsung di jalankan juga :
```
cd <nama-project>
go run .
```

## Tambahan
Folder yang masih kosong berisi `.gitkeep` supaya folder itu tetap ikut tersimpan saat di push ke repository Git. Boleh dihapus setelah folder tersebut berisi file lain
