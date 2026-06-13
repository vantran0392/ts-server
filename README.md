# TS Online Game Server (Go)

Chuyển đổi từ C# WinForms sang Go CLI. Server MMORPG sử dụng TCP socket
với packet mã hóa XOR (0xAD) và database SQLite.

## Yêu cầu

- **Local build:** Go 1.20+
- **Docker:** Docker + Docker Compose (khuyến nghị)

## Build & Chạy nhanh

### 1. Chạy bằng Go (local)

```bash
# Build
go build -o tsonline-server .

# Chạy với database trống (tự động tạo bảng)
./tsonline-server --port 14445 --db ./data/server.db --account-db ./member/vn10000.db
```

### 2. Chạy bằng Docker (khuyến nghị)

```bash
# Build image và chạy container
docker-compose up -d --build

# Xem log
docker-compose logs -f

# Dừng
docker-compose down
```

## Cấu hình

| Flag | Biến môi trường | Mặc định | Mô tả |
|------|-----------------|----------|-------|
| `--port` | `TS_PORT` | `14445` | Cổng TCP |
| `--db` | `TS_DB` | `./data/server.db` | Database server |
| `--account-db` | `TS_ACCOUNT_DB` | `./member/vn10000.db` | Database tài khoản |
| `--data` | `TS_DATA_DIR` | `./data` | Thư mục chứa file game data |
| `--member-db` | `TS_MEMBER_DB` | `./data/member.db` | Database member |

## Cấu trúc file game data (đặt trong `TS_DATA_DIR`)

- `Npcs.txt` — Dữ liệu NPC
- `Items.txt` — Dữ liệu vật phẩm
- `Skills.txt` — Dữ liệu kỹ năng
- `Warps.txt` — Bản đồ warp
- `Quests.txt` — Hội thoại nhiệm vụ
- `TotalExp.txt` — Bảng kinh nghiệm
- `BattleGate.txt` — Cấu hình Battle Gate
- `HP.txt`, `HPCS.txt`, `SP.txt`, `SPCS.txt` — Công thức HP/SP

## Kiến trúc

```
tsonline-server/
├── main.go                    # Entry point
├── internal/
│   ├── config/                # CLI + env config
│   ├── types/                 # Data structures & constants
│   ├── packet/                # XOR crypto, hex encoding
│   ├── database/              # SQLite CRUD + in-memory data caches
│   ├── server/                # TCP server, client goroutines, packet routing
│   └── game/                  # Game logic (battle, party, pets)
├── Dockerfile                 # Multi-stage Docker build
├── docker-compose.yaml        # Docker Compose
└── go.mod / go.sum
```

## Liên hệ

Dự án chuyển đổi từ C# WinForms → Go.
