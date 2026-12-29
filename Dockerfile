# syntax=docker/dockerfile:1

# ---- build ----
FROM golang:1.27 AS build
WORKDIR /src

# Cache dependensi terpisah dari source code.
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" \
    -o /out/indonesia-regions-api .

# ---- runtime ----
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/indonesia-regions-api /app/indonesia-regions-api

ENV PORT=50051
EXPOSE 50051
USER nonroot:nonroot
ENTRYPOINT ["/app/indonesia-regions-api"]
