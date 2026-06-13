package config

import (
	"flag"
	"fmt"
	"os"
	"strconv"
)

// Config holds all server configuration.
// All paths support environment variable overrides for containerized deployments.
type Config struct {
	ServerPort    int
	DBPath        string
	AccountDBPath string
	DataDir       string
	MemberDBPath  string
}

// Load parses configuration from flags and environment variables.
// Environment variables take precedence when set.
func Load() *Config {
	cfg := &Config{}

	flag.IntVar(&cfg.ServerPort, "port", envInt("TS_PORT", 6414), "TCP server port (C# gốc dùng 6414)")
	flag.StringVar(&cfg.DBPath, "db", envStr("TS_DB", "./data/server.db"), "server SQLite database path")
	flag.StringVar(&cfg.AccountDBPath, "account-db", envStr("TS_ACCOUNT_DB", "./member/vn10000.db"), "account SQLite database path")
	flag.StringVar(&cfg.DataDir, "data", envStr("TS_DATA_DIR", "./data"), "game data directory (Npcs.txt, Items.txt, ...)")
	flag.StringVar(&cfg.MemberDBPath, "member-db", envStr("TS_MEMBER_DB", "./data/member.db"), "member SQLite database path")
	flag.Parse()

	return cfg
}

// ListenAddr returns the full TCP listen address.
func (c *Config) ListenAddr() string {
	return fmt.Sprintf("0.0.0.0:%d", c.ServerPort)
}

func envStr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}
