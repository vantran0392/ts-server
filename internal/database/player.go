package database

import (
	"database/sql"
	"fmt"
	"math/rand"
	"sync"
	"time"

	"tsonline-server/internal/types"
)

var (
	rng   *rand.Rand
	rngMu sync.Mutex
)

func init() {
	rng = rand.New(rand.NewSource(time.Now().UnixNano()))
}

func RandInt() int {
	rngMu.Lock()
	defer rngMu.Unlock()
	return rng.Int()
}

func RandIntN(n int) int {
	rngMu.Lock()
	defer rngMu.Unlock()
	return rng.Intn(n)
}

func PlayerGetIDExists(db *sql.DB, id int) (bool, error) {
	row := db.QueryRow("SELECT 1 FROM Player WHERE Id = ?", id)
	var exists int
	err := row.Scan(&exists)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("player: get id exists: %w", err)
	}
	return true, nil
}

func PlayerGetDataByID(db *sql.DB, id int, col string) (string, error) {
	query := fmt.Sprintf("SELECT %s FROM Player WHERE Id = ?", col)
	row := db.QueryRow(query, id)
	var value string
	err := row.Scan(&value)
	if err != nil {
		return "", fmt.Errorf("player: get data: %w", err)
	}
	return value, nil
}

func PlayerGetDataByIDInt(db *sql.DB, id int, col string) (int, error) {
	query := fmt.Sprintf("SELECT %s FROM Player WHERE Id = ?", col)
	row := db.QueryRow(query, id)
	var value int
	err := row.Scan(&value)
	if err != nil {
		return 0, fmt.Errorf("player: get data int: %w", err)
	}
	return value, nil
}

func PlayerGetGodStatus(db *sql.DB, id int) (int, error) {
	val, err := PlayerGetDataByID(db, id, types.TypePlayerGod)
	if err != nil {
		return 0, err
	}
	var god int
	fmt.Sscanf(val, "%d", &god)
	return god, nil
}

// PlayerUpdateDataID updates DB and syncs to client. C# equivalent sends status packets to client.
// The `clientSets` callback allows the caller to update in-memory Client fields + send packets.
func PlayerUpdateDataID(db *sql.DB, id int, col string, value int) error {
	query := fmt.Sprintf("UPDATE Player SET [%s] = ? WHERE Id = ?", col)
	_, err := db.Exec(query, value, id)
	if err != nil {
		return fmt.Errorf("player: update: %w", err)
	}
	return nil
}

func PlayerUpdateDataIDString(db *sql.DB, id int, col string, value string) error {
	query := fmt.Sprintf("UPDATE Player SET [%s] = ? WHERE Id = ?", col)
	_, err := db.Exec(query, value, id)
	if err != nil {
		return fmt.Errorf("player: update string: %w", err)
	}
	return nil
}

// PlayerLoadByID reads a full player row into a PlayerData struct.
func PlayerLoadByID(db *sql.DB, id int) (*types.PlayerData, error) {
	row := db.QueryRow(`SELECT * FROM Player WHERE Id = ?`, id)
	p := &types.PlayerData{}
	err := row.Scan(
		&p.ID, &p.Name, &p.Lv, &p.Hp, &p.HpMax, &p.Sp, &p.SpMax,
		&p.Point, &p.SkillPoint, &p.Int, &p.Atk, &p.Def, &p.Hpx, &p.Spx, &p.Agi,
		&p.Int2, &p.Atk2, &p.Def2, &p.Hpx2, &p.Spx2, &p.Agi2,
		&p.TExp, &p.MapId, &p.MapX, &p.MapY, &p.Reborn, &p.Job,
		&p.Sex, &p.Hair, &p.Thuoctinh, &p.Ghost, &p.God, &p.Color,
		&p.Gold, &p.Tiengtam, &p.Gocnhin, &p.SttPetXuatChien, &p.Pk, &p.ThamChien,
	)
	if err != nil {
		return nil, fmt.Errorf("player: load: %w", err)
	}
	return p, nil
}

func TienTrangGetDataMoney(db *sql.DB) (int, error) {
	row := db.QueryRow("SELECT Money FROM TienTrang WHERE Id = 1")
	var money int
	err := row.Scan(&money)
	if err != nil {
		return 0, fmt.Errorf("tiengtrang: get money: %w", err)
	}
	return money, nil
}

func TienTrangUpdateMoney(db *sql.DB, value int) error {
	_, err := db.Exec("UPDATE TienTrang SET Money = ? WHERE Id = 1", value)
	if err != nil {
		return fmt.Errorf("tiengtrang: update money: %w", err)
	}
	return nil
}

func TienTrangInit(db *sql.DB) error {
	_, err := db.Exec("INSERT OR IGNORE INTO TienTrang (Id, Money) VALUES (1, 0)")
	if err != nil {
		return fmt.Errorf("tiengtrang: init: %w", err)
	}
	return nil
}

// Skill CRUD

func SkillGetAll(db *sql.DB) ([]types.SkillEntry, error) {
	rows, err := db.Query("SELECT Id, Lv, Sp, Save FROM Skill")
	if err != nil {
		return nil, fmt.Errorf("skill: get all: %w", err)
	}
	defer rows.Close()

	var skills []types.SkillEntry
	for rows.Next() {
		var s types.SkillEntry
		if err := rows.Scan(&s.Id, &s.Lv, &s.Sp, &s.Save); err != nil {
			return nil, fmt.Errorf("skill: scan: %w", err)
		}
		skills = append(skills, s)
	}
	return skills, nil
}

// QuestGetStep reads the current quest step for (playerId, mapId, npcId). Returns 0 if none.
func QuestGetStep(db *sql.DB, playerId, mapId, npcId int) int {
	row := db.QueryRow("SELECT Step FROM Quest WHERE PlayerId = ? AND MapId = ? AND NpcId = ?", playerId, mapId, npcId)
	var step int
	if err := row.Scan(&step); err != nil {
		return 0
	}
	return step
}

// QuestSetStep inserts or updates the quest step for (playerId, mapId, npcId).
func QuestSetStep(db *sql.DB, playerId, mapId, npcId, step int) error {
	var count int
	db.QueryRow("SELECT COUNT(*) FROM Quest WHERE PlayerId = ? AND MapId = ? AND NpcId = ?", playerId, mapId, npcId).Scan(&count)
	if count > 0 {
		_, err := db.Exec("UPDATE Quest SET Step = ? WHERE PlayerId = ? AND MapId = ? AND NpcId = ?", step, playerId, mapId, npcId)
		return err
	}
	_, err := db.Exec("INSERT INTO Quest (PlayerId, MapId, NpcId, WarpId, Step) VALUES (?, ?, ?, 0, ?)", playerId, mapId, npcId, step)
	return err
}

// SkillUpsert inserts a skill row, or updates Lv if it already exists.
func SkillUpsert(db *sql.DB, skillId, lv int) error {
	_, err := db.Exec(`INSERT INTO Skill (Id, Lv, Sp, Save) VALUES (?, ?, 0, 0)
		ON CONFLICT(Id) DO UPDATE SET Lv = ?`, skillId, lv, lv)
	if err != nil {
		return fmt.Errorf("skill: upsert: %w", err)
	}
	return nil
}

// SkillGetLevel returns the current Lv of a learned skill (0 = not learned).
func SkillGetLevel(db *sql.DB, skillId int) int {
	row := db.QueryRow("SELECT Lv FROM Skill WHERE Id = ?", skillId)
	var lv int
	if err := row.Scan(&lv); err != nil {
		return 0
	}
	return lv
}

func SkillSaveGetAll(db *sql.DB) ([]types.SkillSaveEntry, error) {
	rows, err := db.Query("SELECT Id, IdSkill FROM SkillSave ORDER BY Id")
	if err != nil {
		return nil, fmt.Errorf("skill save: get all: %w", err)
	}
	defer rows.Close()

	var entries []types.SkillSaveEntry
	for rows.Next() {
		var e types.SkillSaveEntry
		if err := rows.Scan(&e.Id, &e.IdSkill); err != nil {
			return nil, fmt.Errorf("skill save: scan: %w", err)
		}
		entries = append(entries, e)
	}
	return entries, nil
}



