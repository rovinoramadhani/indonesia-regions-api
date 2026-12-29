# Indonesia Regions API

🌐 **Bahasa:** Indonesia · [中文](README.zh-CN.md) · [English](README.en.md)

REST/JSON API ringan untuk data wilayah Indonesia: provinsi, kabupaten/kota, kecamatan, dan kode pos. Dilengkapi endpoint **get**, **list**, dan **validate**. Bisa dipakai dari bahasa apa pun (Laravel, Node, Python, Go, atau curl).

📘 **Dokumentasi API:** jalankan service lalu buka `http://localhost:8080/docs`, atau baca langsung [`docs/openapi.yaml`](docs/openapi.yaml) (format OpenAPI 3.0, mudah dibaca manusia maupun AI).

## Sumber data

Data utama berasal dari **[rovinoramadhani/indonesia-regions-postal-code](https://github.com/rovinoramadhani/indonesia-regions-postal-code)** (folder `json/`): `province.json`, `regency.json`, `district.json`, `postal_code.json`.

Repository tersebut mengekspor data asli milik **cahya dsn** ([github.com/cahyadsn](https://github.com/cahyadsn)), yang mengacu pada Kepmendagri No. 300.2.2-2138 Tahun 2025. Terima kasih kepada penyusun asli.

> **Catatan lisensi:** repository sumber belum mencantumkan lisensi yang terdeteksi otomatis. Periksa ketentuan penggunaan data sebelum dipakai secara komersial.

Data disalin ke `internal/data/json/` dan di-embed ke binary dengan `go:embed`, sehingga service tidak membutuhkan database saat berjalan.

## Endpoint

| Method | Path | Keterangan |
|---|---|---|
| GET | `/healthz` | Cek status service |
| GET | `/v1/provinces` | Semua provinsi |
| GET | `/v1/provinces/{code}` | Detail provinsi |
| GET | `/v1/provinces/{code}/regencies` | Kabupaten/kota dalam provinsi |
| GET | `/v1/regencies?province_code=` | Daftar kabupaten/kota (filter opsional) |
| GET | `/v1/regencies/{code}` | Detail kabupaten/kota |
| GET | `/v1/regencies/{code}/districts` | Kecamatan dalam kabupaten/kota |
| GET | `/v1/districts/{code}` | Detail kecamatan |
| GET | `/v1/postal-codes/{postal_code}` | Lokasi untuk satu kode pos |
| POST | `/v1/validate/region` | Validasi hierarki provinsi → kabupaten → kecamatan |
| POST | `/v1/validate/postal-code` | Validasi kode pos, opsional dengan filter wilayah |
| GET | `/docs` | Dokumentasi interaktif |
| GET | `/openapi.yaml` | Spesifikasi OpenAPI |

### Format respons

- Sukses: `{"data": ...}`
- Gagal: `{"error": {"code": "not_found", "message": "..."}}` dengan status `404`, `400`, atau `500`
- Endpoint `validate/*` selalu `200`. Hasil "tidak valid" ada di field `valid` dan `errors`.

### Contoh

```bash
# Kode pos -> lokasi
curl http://localhost:8080/v1/postal-codes/10110

# Validasi hierarki wilayah
curl -X POST http://localhost:8080/v1/validate/region \
  -H 'Content-Type: application/json' \
  -d '{"province_code":"11","regency_code":"11.01","district_code":"11.01.01"}'

# Validasi kode pos dengan filter provinsi
curl -X POST http://localhost:8080/v1/validate/postal-code \
  -H 'Content-Type: application/json' \
  -d '{"postal_code":"10110","province_code":"31"}'
```

## Struktur project

```
main.go                  # titik masuk: config, data, HTTP server, graceful shutdown
docs/
  openapi.yaml           # spesifikasi OpenAPI (sumber dokumentasi)
  index.html             # halaman Redoc untuk /docs
  docs.go                # embed dokumentasi ke binary
internal/
  config/                # konfigurasi dari environment
  data/                  # data JSON ter-embed + index in-memory
  service/               # logika pencarian dan validasi
  httpapi/               # router, handler, dan test HTTP
Dockerfile
docker-compose.yml
Makefile
```

## Cara menjalankan

### Prasyarat

- Go 1.27+
- Docker & Docker Compose (untuk deploy container)

### 1. Jalankan langsung dengan Go

```bash
make run              # default port 8080
PORT=9000 make run    # ganti port
```

### 2. Build binary

```bash
make build            # hasil di bin/indonesia-regions-api
./bin/indonesia-regions-api
```

### 3. Deploy sebagai service (Docker)

```bash
make deploy           # build image dan jalankan di background
make status           # cek status
make logs             # lihat log
make undeploy         # hentikan
```

Container otomatis hidup lagi setelah crash dan setelah reboot (selama Docker berjalan). Batas resource di `docker-compose.yml`: **RAM 500 MB** dan **1 CPU**.

Ganti port host dengan `HOST_PORT`:

```bash
HOST_PORT=6000 make deploy
```

### 4. Test

```bash
make test
```

## Konfigurasi

| Variabel | Default | Keterangan |
|---|---|---|
| `PORT` | `8080` | Port HTTP di dalam container/host |
| `HOST_PORT` | `8080` | Port yang diekspos ke host (compose) |
| `GOMEMLIMIT` | `400MiB` | Batas memori Go di compose |

## Lisensi

Kode project ini: tentukan lisensinya sendiri. Data wilayah mengikuti ketentuan repository sumber dan data asli.
