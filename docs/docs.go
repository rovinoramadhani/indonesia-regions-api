// Package docs menyimpan spesifikasi OpenAPI dan halaman dokumentasi HTML.
// Keduanya di-embed agar binary tetap mandiri.
package docs

import _ "embed"

//go:embed openapi.yaml
var OpenAPI []byte

// DocsPage memuat Redoc dari CDN untuk merender openapi.yaml secara interaktif.
//
//go:embed index.html
var DocsPage []byte
