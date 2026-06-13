package database

import (
	"database/sql"
	"fmt"

	"tsonline-server/internal/types"
)

// HomdoGetAll reads all items from Homdo table for a player DB.
func HomdoGetAll(db *sql.DB) ([]types.HomdoEntry, error) {
	return getTableAll(db, "Homdo")
}

// TuideoGetAll reads all items from Tuideo table.
func TuideoGetAll(db *sql.DB) ([]types.HomdoEntry, error) {
	return getTableAll(db, "Tuideo")
}

// LuulangGetAll reads all items from Luulang table.
func LuulangGetAll(db *sql.DB) ([]types.HomdoEntry, error) {
	return getTableAll(db, "Luulang")
}

func getTableAll(db *sql.DB, table string) ([]types.HomdoEntry, error) {
	query := fmt.Sprintf("SELECT Slot, Id, Count, Doben, Thuoctinh, GiatriThuoctinh, Long, GiatriLong, Khang, TExp FROM %s WHERE Id > 0 ORDER BY Slot", table)
	rows, err := db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("%s: get all: %w", table, err)
	}
	defer rows.Close()

	var items []types.HomdoEntry
	for rows.Next() {
		var item types.HomdoEntry
		if err := rows.Scan(&item.Slot, &item.Id, &item.Count, &item.Doben,
			&item.Thuoctinh, &item.GiatriThuoctinh,
			&item.Long, &item.GiatriLong,
			&item.Khang, &item.TExp); err != nil {
			return nil, fmt.Errorf("%s: scan: %w", table, err)
		}
		items = append(items, item)
	}
	return items, nil
}

// TrangbiGetDataItem retrieves a single column value from Trangbi table.
func TrangbiGetDataItem(db *sql.DB, slot int, col string) (int, error) {
	query := fmt.Sprintf("SELECT %s FROM Trangbi WHERE Slot = ?", col)
	row := db.QueryRow(query, slot)
	var value int
	err := row.Scan(&value)
	if err != nil {
		return 0, fmt.Errorf("trangbi: get data: %w", err)
	}
	return value, nil
}

// TrangbiGetAll reads all equipment slots (1-6).
func TrangbiGetAll(db *sql.DB) (map[int]types.HomdoInfo, error) {
	results := make(map[int]types.HomdoInfo)
	for slot := 1; slot <= 6; slot++ {
		info, err := TrangbiGetDataItemFull(db, slot)
		if err != nil {
			// Slot may not exist — that's OK
			continue
		}
		results[slot] = info
	}
	return results, nil
}

// TrangbiGetDataItemFull reads a full HomdoInfo from Trangbi.
func TrangbiGetDataItemFull(db *sql.DB, slot int) (types.HomdoInfo, error) {
	query := `SELECT Slot, Id, Count, Lv, Doben,
		Int1, Atk1, Def1, Hpx1, Spx1, Agi1, Fai1,
		Int2, Atk2, Def2, Hpx2, Spx2, Agi2, Fai2,
		Hp, Sp, Long, GiatriLong, Khang, Thuoctinh, GiatriThuoctinh, Loai, TExp
		FROM Trangbi WHERE Slot = ?`

	row := db.QueryRow(query, slot)
	var info types.HomdoInfo
	var slotID int
	err := row.Scan(
		&slotID, &info.ID, &info.Count, &info.Lv, &info.Doben,
		&info.Int1, &info.Atk1, &info.Def1, &info.Hpx1, &info.Spx1, &info.Agi1, &info.Fai1,
		&info.Int2, &info.Atk2, &info.Def2, &info.Hpx2, &info.Spx2, &info.Agi2, &info.Fai2,
		&info.Hp, &info.Sp, &info.Long, &info.GiatriLong, &info.Khang,
		&info.Thuoctinh, &info.GiatriThuoctinh, &info.Loai, &info.TExp,
	)
	if err != nil {
		return info, fmt.Errorf("trangbi: get full: %w", err)
	}
	return info, nil
}
