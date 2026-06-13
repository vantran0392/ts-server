package database

import (
	"database/sql"
	"log"
)

// SeedDefaultData creates default test data if it doesn't exist.
// This matches the game client expectation that an account + player record exist.
func SeedDefaultData(db *sql.DB) {
	if db == nil {
		return
	}

	// Default test account: ID=1, pass=123456
	_, err := db.Exec("INSERT OR IGNORE INTO Account (Id, pass1, Pass2) VALUES (1, '123456', '123456')")
	if err != nil {
		log.Printf("seed: account: %v", err)
	}

	// Default test player for account 1
	exists, err := PlayerGetIDExists(db, 1)
	if err == nil && !exists {
		_, err = db.Exec(`INSERT INTO Player (
			Id, Name, Lv, Hp, Hpmax, Sp, Spmax, Point, SkillPoint,
			Int, Atk, Def, Hpx, Spx, Agi,
			Int2, Atk2, Def2, Hpx2, Spx2, Agi2,
			TExp, MapId, MapX, MapY, Reborn, Job,
			Sex, Hair, Thuoctinh, Ghost, God, Color,
			Gold, Tiengtam, Gocnhin, SttPetXuatChien, Pk, ThamChien
		) VALUES (
			1, 'TestPlayer', 1, 500, 500, 500, 500, 0, 0,
			10, 10, 10, 10, 10, 10,
			0, 0, 0, 0, 0, 0,
			0, 12001, 500, 500, 0, 1,
			1, 1, 1, 0, 0, 'FFFFF0F0',
			1000, 0, 0, 0, 0, 0
		)`)
		if err != nil {
			log.Printf("seed: player: %v", err)
		} else {
			log.Println("Seed: created default player (ID=1, Name=TestPlayer)")
		}
	}

	// Init TienTrang
	TienTrangInit(db)

	log.Println("Seed: default test data ready")
}
