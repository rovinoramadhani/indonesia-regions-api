# Indonesia Regions API (gRPC)

🌐 **Bahasa:** Indonesia · [中文](README.zh-CN.md) · [English](README.en.md)

Layanan gRPC ringan untuk data wilayah Indonesia: provinsi, kabupaten/kota, kecamatan, dan kode pos. Dilengkapi endpoint **get**, **list**, dan **validate** (cek hierarki wilayah serta kode pos).

## Sumber data

Data utama berasal dari repository **[rovinoramadhani/indonesia-regions-postal-code](https://github.com/rovinoramadhani/indonesia-regions-postal-code)** (folder `json/`):

- `province.json`
- `regency.json`
- `district.json`
- `postal_code.json`

Repository tersebut mengekspor data dari sumber asli milik **cahya dsn** ([github.com/cahyadsn](https://github.com/cahyadsn)), yang mengacu pada Kepmendagri No. 300.2.2-2138 Tahun 2025. Terima kasih kepada penyusun asli.

> **Catatan lisensi:** repository sumber belum mencantumkan lisensi yang terdeteksi otomatis. Periksa ketentuan penggunaan data di repository sumber sebelum memakai data ini untuk keperluan komersial.

File JSON disalin ke `internal/data/json/` dan di-embed ke dalam binary dengan `go:embed`, jadi service tidak membutuhkan database maupun file eksternal saat berjalan.

## Fitur

| Kategori | RPC | Keterangan |
|---|---|---|
| Get | `GetProvince`, `GetRegency`, `GetDistrict` | Ambil satu wilayah berdasarkan kode |
| Get | `GetPostalCode` | Semua lokasi (kecamatan) untuk satu kode pos |
| List | `ListProvinces` | Semua provinsi |
| List | `ListRegencies`, `ListDistricts` | Anak dari provinsi / kabupaten (kosong = semua) |
| Validate | `ValidateRegion` | Cek provinsi → kabupaten → kecamatan sesuai hierarki |
| Validate | `ValidatePostalCode` | Cek format 5 digit, keberadaan, dan kecocokan dengan filter wilayah |

Aturan error: endpoint **Get** mengembalikan status gRPC (`NotFound`, `InvalidArgument`). Endpoint **Validate** selalu `OK` dengan field `valid` dan daftar `errors`.

## Struktur project

```
main.go                       # titik masuk: config, data, gRPC server, graceful shutdown
proto/region/v1/region.proto  # kontrak gRPC
internal/
  pb/region/v1/               # hasil generate protoc (jangan diedit manual)
  config/                     # konfigurasi dari environment
  data/                       # embed JSON + index in-memory
  service/                    # implementasi RPC + test
  server/                     # gRPC server + reflection
Dockerfile
docker-compose.yml
Makefile
```

## Cara menjalankan

### Prasyarat

- Go 1.27+
- `protoc` beserta plugin `protoc-gen-go` dan `protoc-gen-go-grpc` (hanya jika mengubah `.proto`)
- Docker & Docker Compose (untuk deploy container)
- [`grpcurl`](https://github.com/fullstorydev/grpcurl) (opsional, untuk mencoba endpoint)

### 1. Jalankan langsung dengan Go

```bash
make run              # default port 50051
PORT=50055 make run   # ganti port
```

### 2. Build binary

```bash
make build            # hasil di bin/indonesia-regions-api
./bin/indonesia-regions-api
```

### 3. Deploy sebagai service (Docker)

```bash
make deploy           # build image & jalankan di background
make status           # cek status
make logs             # lihat log
make undeploy         # hentikan
```

Container otomatis hidup lagi setelah crash dan setelah reboot (selama Docker berjalan). Batas resource di `docker-compose.yml`: **RAM 500 MB** dan **1 CPU**.

Port host bisa diubah dengan variabel `HOST_PORT`:

```bash
HOST_PORT=6000 make deploy
```

### 4. Regenerasi kode gRPC

Jalankan hanya jika `proto/region/v1/region.proto` berubah:

```bash
make proto
```

### 5. Test

```bash
make test
```

### 6. Mencoba endpoint

```bash
# Kode pos -> lokasi
grpcurl -plaintext -d '{"postal_code":"10110"}' localhost:50051 region.v1.RegionService/GetPostalCode

# Validasi hierarki wilayah
grpcurl -plaintext -d '{"province_code":"11","regency_code":"11.01","district_code":"11.01.01"}' \
  localhost:50051 region.v1.RegionService/ValidateRegion

# Validasi kode pos dengan filter provinsi
grpcurl -plaintext -d '{"postal_code":"10110","province_code":"31"}' \
  localhost:50051 region.v1.RegionService/ValidatePostalCode
```

Karena reflection aktif, daftar service bisa dilihat dengan `grpcurl -plaintext localhost:50051 list`.

## Konfigurasi

| Variabel | Default | Keterangan |
|---|---|---|
| `PORT` | `50051` | Port gRPC server di dalam container/host |
| `HOST_PORT` | `50051` | Port yang diekspos ke host (compose) |
| `GOMEMLIMIT` | `400MiB` | Batas memori Go di compose |

## Lisensi

Kode project ini: tentukan lisensinya sendiri. Data wilayah mengikuti ketentuan repository sumber dan data asli.
