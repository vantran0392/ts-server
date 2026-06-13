package database

import (
	"database/sql"
	"fmt"
)

// PlayerGetDataSkillID retrieves a single column from the MySkill table.
// Equivalent to Data.PlayerGetDataSkillId.
func PlayerGetDataSkillID(db *sql.DB, id int, col string) (int, error) {
	query := fmt.Sprintf("SELECT %s FROM Skill WHERE Id = ?", col)
	row := db.QueryRow(query, id)
	var value int
	err := row.Scan(&value)
	if err != nil {
		return 0, fmt.Errorf("skill: get data: %w", err)
	}
	return value, nil
}

// PlayerGetDataSkillExists checks if a skill exists for the given ID.
// Equivalent to Data.PlayerGetDataSkillExits.
func PlayerGetDataSkillExists(db *sql.DB, id int) (bool, error) {
	query := "SELECT 1 FROM Skill WHERE Id = ?"
	row := db.QueryRow(query, id)
	var exists int
	err := row.Scan(&exists)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("skill: exists: %w", err)
	}
	return true, nil
}
