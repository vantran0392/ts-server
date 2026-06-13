package database

import (
	"database/sql"
	"fmt"
)

// MemberGetData retrieves account data from the database.
// Equivalent to Data.MemberGetData (which reads from Member.ini).
func MemberGetData(db *sql.DB, id int, passType string) (string, error) {
	query := fmt.Sprintf("SELECT %s FROM Account WHERE Id = ?", passType)
	row := db.QueryRow(query, id)
	var value string
	err := row.Scan(&value)
	if err != nil {
		return "", fmt.Errorf("member: get data: %w", err)
	}
	return value, nil
}

// MemberGetIDExists checks if an account ID exists.
// Equivalent to Data.MemberGetIdExits.
func MemberGetIDExists(db *sql.DB, id int) (bool, error) {
	query := "SELECT 1 FROM Account WHERE Id = ?"
	row := db.QueryRow(query, id)
	var exists int
	err := row.Scan(&exists)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("member: id exists: %w", err)
	}
	return true, nil
}

// MemberChangedPass updates the passwords for an account.
// Equivalent to Data.MemberChangedPass.
func MemberChangedPass(db *sql.DB, id int, pass1 string, pass2 string) error {
	query := "UPDATE Account SET pass1 = ?, Pass2 = ? WHERE Id = ?"
	_, err := db.Exec(query, pass1, pass2, id)
	if err != nil {
		return fmt.Errorf("member: change pass: %w", err)
	}
	return nil
}
