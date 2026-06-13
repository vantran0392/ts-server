# ─── Stage 1: Build ────────────────────────────────────────────
FROM golang:1.26-alpine AS builder

# modernc.org/sqlite là pure-Go SQLite driver, KHÔNG cần CGO
# Chỉ cần ca-certificates cho HTTPS và tzdata cho timezone
RUN apk add --no-cache ca-certificates tzdata

WORKDIR /build

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# CGO_ENABLED=0 cho phép build tĩnh (static binary) — pure Go, không cần CGO
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o tsonline-server .

# ─── Stage 2: Runtime ──────────────────────────────────────────
# Dùng alpine thay vì scratch vì cần shell để chạy RUN mkdir và debug
FROM alpine:3.21

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

COPY --from=builder /build/tsonline-server .

# Tạo các thư mục dữ liệu
# LƯU Ý: server.db và member.db là 2 database RIÊNG BIỆT
# - /app/data/server.db  → database chính (Player, Skill, Homdo, Trangbi, ...)
# - /app/member/vn10000.db → database tài khoản (Account table)
RUN mkdir -p /app/data /app/member

# Copy data files (txt, ini, accdb) vào image để Docker bind mount có sẵn
COPY data/*.txt data/*.ini data/*.accdb /app/data/
COPY data/Quests /app/data/Quests

# Copy member database vào image — dùng Docker volume, không dùng Windows bind mount,
# vì Docker Desktop Windows không hỗ trợ POSIX file locking cho SQLite.
COPY member/vn10000.db /app/member/vn10000.db

EXPOSE 6414

VOLUME ["/app/data", "/app/member"]

ENV TS_PORT=6414
ENV TS_DB=/app/data/server.db
ENV TS_ACCOUNT_DB=/app/member/vn10000.db
ENV TS_DATA_DIR=/app/data

ENTRYPOINT ["/app/tsonline-server"]
CMD ["--port", "6414"]
