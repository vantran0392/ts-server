package database

import (
	"database/sql"
	"fmt"
)

// PetGetData retrieves a single column value from the Pet table.
// Equivalent to Data.PetGetData.
func PetGetData(db *sql.DB, stt int, col string) (int, error) {
	query := fmt.Sprintf("SELECT %s FROM Pet WHERE Stt = ?", col)
	row := db.QueryRow(query, stt)
	var value int
	err := row.Scan(&value)
	if err != nil {
		return 0, fmt.Errorf("pet: get data: %w", err)
	}
	return value, nil
}

// PetGetDataName retrieves a string column from the Pet table.
// Equivalent to Data.PetGetDataName.
func PetGetDataName(db *sql.DB, stt int, col string) (string, error) {
	query := fmt.Sprintf("SELECT %s FROM Pet WHERE Stt = ?", col)
	row := db.QueryRow(query, stt)
	var value string
	err := row.Scan(&value)
	if err != nil {
		return "", fmt.Errorf("pet: get name: %w", err)
	}
	return value, nil
}

// PetUpdateData updates a pet's column value.
// Equivalent to Data.PetUpdateData.
func PetUpdateData(db *sql.DB, idPlayer int, stt int, col string, value int) error {
	query := fmt.Sprintf("UPDATE Pet SET [%s] = ? WHERE Stt = ?", col)
	_, err := db.Exec(query, value, stt)
	if err != nil {
		return fmt.Errorf("pet: update data: %w", err)
	}
	return nil
}

// CongThucHPPet calculates the HP formula for a pet.
// Equivalent to Data.CongthucHPPet.
func CongThucHPPet(reborn int, lv int, hpx int) int {
	// Formula: (reborn * 20 + lv) * hpx * 2 + 50
	return (reborn*20 + lv) * hpx * 2 + 50
}

// CongThucSPPet calculates the SP formula for a pet.
// Equivalent to Data.CongthucSPPet.
func CongThucSPPet(reborn int, lv int, spx int) int {
	// Formula: (reborn * 20 + lv) * spx * 2 + 20
	return (reborn*20 + lv) * spx * 2 + 20
}
