package database

import (
	"database/sql"
	"fmt"
	"log"

	_ "modernc.org/sqlite"
)

// Global database connections
var (
	// ConnAccount is the global account database connection
	ConnAccount *sql.DB
)

// Open opens a SQLite database at the given path and returns the connection.
// Uses EXCLUSIVE locking mode + MEMORY journal to minimize file I/O,
// working around missing POSIX file locking on Docker Desktop Windows.
func Open(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("database: failed to open %s: %w", path, err)
	}

	// Set pragmas after open to work around DSN parsing issues.
	// EXCLUSIVE locking mode avoids POSIX file locking (not supported on Docker Desktop).
	// MEMORY journal avoids WAL journal file creation.
	// These are best-effort; failing is non-fatal.
	pragmas := []string{
		"PRAGMA journal_mode=MEMORY",
		"PRAGMA locking_mode=EXCLUSIVE",
		"PRAGMA busy_timeout=5000",
	}
	for _, p := range pragmas {
		if _, err := db.Exec(p); err != nil {
			// Non-fatal: PRAGMAs may fail on Docker Desktop Windows bind mounts.
			// The database will still work, just with default settings.
			break
		}
	}

	return db, nil
}

// OpenAccountDB opens the account database and stores the connection globally.
func OpenAccountDB(path string) error {
	db, err := Open(path)
	if err != nil {
		return fmt.Errorf("database: failed to open account db: %w", err)
	}
	ConnAccount = db
	return nil
}

// CloseAll closes all open database connections.
func CloseAll() {
	if ConnAccount != nil {
		ConnAccount.Close()
	}
}

// InitTables creates the necessary tables if they don't exist.
func InitTables(db *sql.DB) error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS Player (
			Id INTEGER PRIMARY KEY,
			Name TEXT,
			Lv INTEGER DEFAULT 1,
			Hp INTEGER DEFAULT 100,
			Hpmax INTEGER DEFAULT 100,
			Sp INTEGER DEFAULT 100,
			Spmax INTEGER DEFAULT 100,
			Point INTEGER DEFAULT 0,
			SkillPoint INTEGER DEFAULT 0,
			Int INTEGER DEFAULT 0,
			Atk INTEGER DEFAULT 0,
			Def INTEGER DEFAULT 0,
			Hpx INTEGER DEFAULT 0,
			Spx INTEGER DEFAULT 0,
			Agi INTEGER DEFAULT 0,
			Int2 INTEGER DEFAULT 0,
			Atk2 INTEGER DEFAULT 0,
			Def2 INTEGER DEFAULT 0,
			Hpx2 INTEGER DEFAULT 0,
			Spx2 INTEGER DEFAULT 0,
			Agi2 INTEGER DEFAULT 0,
			TExp INTEGER DEFAULT 0,
			MapId INTEGER DEFAULT 0,
			MapX INTEGER DEFAULT 0,
			MapY INTEGER DEFAULT 0,
			Reborn INTEGER DEFAULT 0,
			Job INTEGER DEFAULT 0,
			Sex INTEGER DEFAULT 0,
			Hair INTEGER DEFAULT 0,
			Thuoctinh INTEGER DEFAULT 0,
			Ghost INTEGER DEFAULT 0,
			God INTEGER DEFAULT 0,
			Color TEXT DEFAULT '',
			Gold INTEGER DEFAULT 0,
			Tiengtam INTEGER DEFAULT 0,
			Gocnhin INTEGER DEFAULT 0,
			SttPetXuatChien INTEGER DEFAULT 0,
			Pk INTEGER DEFAULT 0,
			ThamChien INTEGER DEFAULT 0
		)`,
		`CREATE TABLE IF NOT EXISTS Pet (
			Stt INTEGER,
			Id INTEGER,
			Lv INTEGER DEFAULT 1,
			Name TEXT DEFAULT '',
			Thuoctinh INTEGER DEFAULT 0,
			Reborn INTEGER DEFAULT 0,
			Hp INTEGER DEFAULT 100,
			Hpmax INTEGER DEFAULT 100,
			Sp INTEGER DEFAULT 100,
			Spmax INTEGER DEFAULT 100,
			Int INTEGER DEFAULT 0,
			Atk INTEGER DEFAULT 0,
			Def INTEGER DEFAULT 0,
			Hpx INTEGER DEFAULT 0,
			Spx INTEGER DEFAULT 0,
			Agi INTEGER DEFAULT 0,
			Fai INTEGER DEFAULT 0,
			Texp INTEGER DEFAULT 0,
			Int2 INTEGER DEFAULT 0,
			Atk2 INTEGER DEFAULT 0,
			Def2 INTEGER DEFAULT 0,
			Hpx2 INTEGER DEFAULT 0,
			Spx2 INTEGER DEFAULT 0,
			Agi2 INTEGER DEFAULT 0,
			Thd INTEGER DEFAULT 0,
			SkillPoint INTEGER DEFAULT 0,
			Quest INTEGER DEFAULT 0,
			IdSkill1 INTEGER DEFAULT 0,
			LvSkill1 INTEGER DEFAULT 0,
			IdSkill2 INTEGER DEFAULT 0,
			LvSkill2 INTEGER DEFAULT 0,
			IdSkill3 INTEGER DEFAULT 0,
			LvSkill3 INTEGER DEFAULT 0,
			IdSkill4 INTEGER DEFAULT 0,
			LvSkill4 INTEGER DEFAULT 0
		)`,
		`CREATE TABLE IF NOT EXISTS Skill (
			Id INTEGER PRIMARY KEY,
			Lv INTEGER DEFAULT 1,
			Sp INTEGER DEFAULT 0,
			Save INTEGER DEFAULT 0
		)`,
		`CREATE TABLE IF NOT EXISTS Trangbi (
			Slot INTEGER PRIMARY KEY,
			Id INTEGER DEFAULT 0,
			Count INTEGER DEFAULT 0,
			Lv INTEGER DEFAULT 0,
			Doben INTEGER DEFAULT 0,
			Int1 INTEGER DEFAULT 0,
			Atk1 INTEGER DEFAULT 0,
			Def1 INTEGER DEFAULT 0,
			Hpx1 INTEGER DEFAULT 0,
			Spx1 INTEGER DEFAULT 0,
			Agi1 INTEGER DEFAULT 0,
			Fai1 INTEGER DEFAULT 0,
			Int2 INTEGER DEFAULT 0,
			Atk2 INTEGER DEFAULT 0,
			Def2 INTEGER DEFAULT 0,
			Hpx2 INTEGER DEFAULT 0,
			Spx2 INTEGER DEFAULT 0,
			Agi2 INTEGER DEFAULT 0,
			Fai2 INTEGER DEFAULT 0,
			Hp INTEGER DEFAULT 0,
			Sp INTEGER DEFAULT 0,
			Long INTEGER DEFAULT 0,
			GiatriLong INTEGER DEFAULT 0,
			Khang INTEGER DEFAULT 0,
			Thuoctinh INTEGER DEFAULT 0,
			GiatriThuoctinh INTEGER DEFAULT 0,
			Loai INTEGER DEFAULT 0,
			TExp INTEGER DEFAULT 0
		)`,
		`CREATE TABLE IF NOT EXISTS Account (
			Id INTEGER PRIMARY KEY,
			pass1 TEXT DEFAULT '',
			Pass2 TEXT DEFAULT ''
		)`,
		`CREATE TABLE IF NOT EXISTS Homdo (
			Slot INTEGER PRIMARY KEY,
			Id INTEGER DEFAULT 0,
			Count INTEGER DEFAULT 0,
			Doben INTEGER DEFAULT 0,
			Thuoctinh INTEGER DEFAULT 0,
			GiatriThuoctinh INTEGER DEFAULT 0,
			Long INTEGER DEFAULT 0,
			GiatriLong INTEGER DEFAULT 0,
			Khang INTEGER DEFAULT 0,
			TExp INTEGER DEFAULT 0
		)`,
		`CREATE TABLE IF NOT EXISTS Tuideo (
			Slot INTEGER PRIMARY KEY,
			Id INTEGER DEFAULT 0,
			Count INTEGER DEFAULT 0,
			Doben INTEGER DEFAULT 0,
			Thuoctinh INTEGER DEFAULT 0,
			GiatriThuoctinh INTEGER DEFAULT 0,
			Long INTEGER DEFAULT 0,
			GiatriLong INTEGER DEFAULT 0,
			Khang INTEGER DEFAULT 0,
			TExp INTEGER DEFAULT 0
		)`,
		`CREATE TABLE IF NOT EXISTS Luulang (
			Slot INTEGER PRIMARY KEY,
			Id INTEGER DEFAULT 0,
			Count INTEGER DEFAULT 0,
			Doben INTEGER DEFAULT 0,
			Thuoctinh INTEGER DEFAULT 0,
			GiatriThuoctinh INTEGER DEFAULT 0,
			Long INTEGER DEFAULT 0,
			GiatriLong INTEGER DEFAULT 0,
			Khang INTEGER DEFAULT 0,
			TExp INTEGER DEFAULT 0
		)`,
		`CREATE TABLE IF NOT EXISTS Quest (
			PlayerId INTEGER DEFAULT 0,
			MapId INTEGER,
			NpcId INTEGER,
			WarpId INTEGER DEFAULT 0,
			Step INTEGER DEFAULT 0,
			UNIQUE(PlayerId, MapId, NpcId)
		)`,
		`CREATE TABLE IF NOT EXISTS SkillSave (
			Id INTEGER PRIMARY KEY,
			IdSkill INTEGER DEFAULT 0
		)`,
		`CREATE TABLE IF NOT EXISTS TienTrang (
			Id INTEGER PRIMARY KEY DEFAULT 1,
			Money INTEGER DEFAULT 0
		)`,
	}

	for _, q := range queries {
		if _, err := db.Exec(q); err != nil {
			return fmt.Errorf("database: failed to init table: %w\nQuery: %s", err, q)
		}
	}

	// ─── Schema migrations for existing databases ───
	// Quest table: add PlayerId column + new UNIQUE(PlayerId,MapId,NpcId).
	// For fresh DBs, the CREATE TABLE above already has the correct schema.
	// For existing DBs with UNIQUE(MapId,NpcId), SQLite cannot DROP a UNIQUE
	// auto-index, so we must rename-recreate-copy-drop the table.
	if _, err := db.Exec("SELECT PlayerId FROM Quest LIMIT 1"); err != nil {
		// PlayerId column doesn't exist → old schema. Full migration needed.
		log.Println("database: migrating Quest table (adding PlayerId + new UNIQUE)...")
		db.Exec("ALTER TABLE Quest RENAME TO Quest_old")
		db.Exec(`CREATE TABLE Quest (
			PlayerId INTEGER DEFAULT 0,
			MapId INTEGER,
			NpcId INTEGER,
			WarpId INTEGER DEFAULT 0,
			Step INTEGER DEFAULT 0,
			UNIQUE(PlayerId, MapId, NpcId)
		)`)
		db.Exec("INSERT INTO Quest (PlayerId,MapId,NpcId,WarpId,Step) SELECT 0,MapId,NpcId,WarpId,Step FROM Quest_old")
		db.Exec("DROP TABLE Quest_old")
		log.Println("database: Quest migration complete")
	}

	return nil
}
