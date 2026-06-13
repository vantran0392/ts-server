package game

import (
	"tsonline-server/internal/database"
	"tsonline-server/internal/types"
)

// PetRandomStat picks a weighted-random stat from an NPC's stat distribution.
func PetRandomStat(npcID int) string {
	stats := map[string]int{
		"Int": database.GetDataNpc(npcID, types.TypeNpcInt),
		"Atk": database.GetDataNpc(npcID, types.TypeNpcAtk),
		"Def": database.GetDataNpc(npcID, types.TypeNpcDef),
		"Hpx": database.GetDataNpc(npcID, types.TypeNpcHpx),
		"Spx": database.GetDataNpc(npcID, types.TypeNpcSpx),
		"Agi": database.GetDataNpc(npcID, types.TypeNpcAgi),
	}

	total := 0
	for _, v := range stats {
		total += v
	}
	if total == 0 {
		return "Atk"
	}

	roll := (database.RandInt() % 1000) + 1
	cumulative := 0
	for stat, weight := range stats {
		cumulative += weight * 1000 / total
		if roll <= cumulative {
			return stat
		}
	}
	return "Atk"
}
