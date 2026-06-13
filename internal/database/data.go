package database

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf16"

	"tsonline-server/internal/types"
)

// Global data caches — populated once at startup, read-only thereafter.
var (
	DataNpcs          map[int]types.Npc
	DataItems         map[int]types.Item
	DataSkills        map[int]types.Skill
	DataWarps         map[types.KeyWarp]types.Warp
	DataTalks         map[types.KeyTalk]types.Talk
	Texps             map[int]types.Texp
	DataBattleGates   map[types.BattleGatesKey]types.BattleGates
	DataBattleNpc     map[types.BattleGatesKey]types.BattleGates
	FormulaHP         map[int][]int
	FormulaHPCS       map[int][]int
	FormulaSP         map[int][]int
	FormulaSPCS       map[int][]int
	NpcOnMap          map[types.KeyNpcOnMap]types.NpcOnMap
	ItemOnMap         map[types.KeyItemOnMap]types.ItemOnMap
	ItemDropOnMap     map[types.KeyItemDropOnMap]types.ItemDropOnMap
	DataEVe           map[types.KeyEVe]types.EVe
	ListKeysNpcOnMap      []types.KeyNpcOnMap
	ListKeysItemOnMap     []types.KeyItemOnMap
	ListKeysItemDropOnMap []types.KeyItemDropOnMap
	ListKeysEVe           []types.KeyEVe
	LoadedData        bool
)

func initMaps() {
	DataNpcs = make(map[int]types.Npc)
	DataItems = make(map[int]types.Item)
	DataSkills = make(map[int]types.Skill)
	DataWarps = make(map[types.KeyWarp]types.Warp)
	DataTalks = make(map[types.KeyTalk]types.Talk)
	Texps = make(map[int]types.Texp)
	DataBattleGates = make(map[types.BattleGatesKey]types.BattleGates)
	DataBattleNpc = make(map[types.BattleGatesKey]types.BattleGates)
	FormulaHP = make(map[int][]int)
	FormulaHPCS = make(map[int][]int)
	FormulaSP = make(map[int][]int)
	FormulaSPCS = make(map[int][]int)
	NpcOnMap = make(map[types.KeyNpcOnMap]types.NpcOnMap)
	ItemOnMap = make(map[types.KeyItemOnMap]types.ItemOnMap)
	ItemDropOnMap = make(map[types.KeyItemDropOnMap]types.ItemDropOnMap)
	DataEVe = make(map[types.KeyEVe]types.EVe)
	ListKeysNpcOnMap = make([]types.KeyNpcOnMap, 0)
	ListKeysItemOnMap = make([]types.KeyItemOnMap, 0)
	ListKeysItemDropOnMap = make([]types.KeyItemDropOnMap, 0)
	ListKeysEVe = make([]types.KeyEVe, 0)
}

// LoadAllData loads all game data from the data directory.
func LoadAllData(dataDir string) {
	initMaps()
	LoadDataNpcs(dataDir)
	LoadDataItems(dataDir)
	LoadDataSkills(dataDir)
	LoadDataWarps(dataDir)
	LoadDataTalks(dataDir)
	LoadDataTexps(dataDir)
	LoadDataNpcOnMap(dataDir)
	LoadDataItemOnMap(dataDir)
	LoadDataEVe(dataDir)
	LoadDataBattleGates(dataDir)
	LoadDataFormulaHP(dataDir)
	LoadDataFormulaHPCS(dataDir)
	LoadDataFormulaSP(dataDir)
	LoadDataFormulaSPCS(dataDir)
}

// LoadDataNpcs loads NPC data from Npcs.txt (tab-separated, 24 fields).
func LoadDataNpcs(dataDir string) {
	lines, err := readLines(filepath.Join(dataDir, "Npcs.txt"))
	if err != nil {
		log.Printf("data: could not load Npcs.txt: %v", err)
		return
	}
	for _, line := range lines {
		if len(line) == 0 || strings.HasPrefix(line, "//") {
			continue
		}
		parts := strings.Split(line, "\t")
		if len(parts) < 24 {
			continue
		}
		DataNpcs[atoi(parts[0])] = types.Npc{
			ID: atoi(parts[0]), Name: parts[1],
			Lv: atoi(parts[2]), Thuoctinh: atoi(parts[3]),
			Hp: atoi(parts[4]), Sp: atoi(parts[5]),
			Hpx: atoi(parts[6]), Spx: atoi(parts[7]),
			Int: atoi(parts[8]), Atk: atoi(parts[9]),
			Def: atoi(parts[10]), Agi: atoi(parts[11]),
			Skill1: atoi(parts[12]), Skill2: atoi(parts[13]),
			Skill3: atoi(parts[14]), Skill4: atoi(parts[15]),
			Item1: atoi(parts[16]), Item2: atoi(parts[17]),
			Item3: atoi(parts[18]), Item4: atoi(parts[19]),
			Item5: atoi(parts[20]), Item6: atoi(parts[21]),
			Bat: atoi(parts[22]), Reborn: atoi(parts[23]),
		}
	}
	log.Printf("Loaded %d NPCs", len(DataNpcs))
}

// LoadDataItems loads item data from Items.txt (tab-separated, 22 fields).
func LoadDataItems(dataDir string) {
	lines, err := readLines(filepath.Join(dataDir, "Items.txt"))
	if err != nil {
		log.Printf("data: could not load Items.txt: %v", err)
		return
	}
	for _, line := range lines {
		if len(line) == 0 || strings.HasPrefix(line, "//") {
			continue
		}
		parts := strings.Split(line, "\t")
		if len(parts) < 22 {
			continue
		}
		DataItems[atoi(parts[0])] = types.Item{
			ID: atoi(parts[0]), Name: parts[1],
			Lv: atoi(parts[2]), Hp: atoi(parts[3]), Sp: atoi(parts[4]),
			Int1: atoi(parts[5]), Atk1: atoi(parts[6]), Def1: atoi(parts[7]),
			Hpx1: atoi(parts[8]), Spx1: atoi(parts[9]), Agi1: atoi(parts[10]), Fai1: atoi(parts[11]),
			Int2: atoi(parts[12]), Atk2: atoi(parts[13]), Def2: atoi(parts[14]),
			Hpx2: atoi(parts[15]), Spx2: atoi(parts[16]), Agi2: atoi(parts[17]), Fai2: atoi(parts[18]),
			Thuoctinh: atoi(parts[19]), GiatriThuoctinh: atoi(parts[20]), Loai: atoi(parts[21]),
		}
	}
	log.Printf("Loaded %d items", len(DataItems))
}

// LoadDataSkills loads skill data from Skills.txt (tab-separated, 19 fields, field[1] skipped).
func LoadDataSkills(dataDir string) {
	lines, err := readLines(filepath.Join(dataDir, "Skills.txt"))
	if err != nil {
		log.Printf("data: could not load Skills.txt: %v", err)
		return
	}
	for _, line := range lines {
		if len(line) == 0 || strings.HasPrefix(line, "//") {
			continue
		}
		parts := strings.Split(line, "\t")
		if len(parts) < 19 {
			continue
		}
		DataSkills[atoi(parts[0])] = types.Skill{
			ID: atoi(parts[0]), Sp: atoi(parts[2]), Point: atoi(parts[3]),
			Thuoctinh: atoi(parts[4]),
			IdDK1: atoi(parts[5]), IdDK2: atoi(parts[6]), IdDK3: atoi(parts[7]),
			IdDK4: atoi(parts[8]), IdDK5: atoi(parts[9]), IdDK6: atoi(parts[10]),
			LvMax: atoi(parts[11]), Type: atoi(parts[12]), DoManh: atoi(parts[13]),
			SLdanh: atoi(parts[14]), Reborn: atoi(parts[15]), Combo: atoi(parts[16]),
			Delay: atoi(parts[17]), TroiBuff: atoi(parts[18]),
		}
	}
	log.Printf("Loaded %d skills", len(DataSkills))
}

// LoadDataWarps loads warp data from Warps.txt (tab-separated, 5‑6 fields).
// Fields: MapId1, WarpId, MapId2, X, Y [, Battle]
// Battle column is optional (default 0).
func LoadDataWarps(dataDir string) {
	lines, err := readLines(filepath.Join(dataDir, "Warps.txt"))
	if err != nil {
		log.Printf("data: could not load Warps.txt: %v", err)
		return
	}
	for _, line := range lines {
		if len(line) < 5 || strings.HasPrefix(line, "//") {
			continue
		}
		parts := strings.Split(line, "\t")
		if len(parts) < 5 {
			continue
		}
		battle := 0
		if len(parts) >= 6 {
			battle = atoi(parts[5])
		}
		w := types.Warp{
			MapId1: atoi(parts[0]), WarpId: atoi(parts[1]), MapId2: atoi(parts[2]),
			X: atoi(parts[3]), Y: atoi(parts[4]), Battle: battle,
		}
		key := types.KeyWarp{MapId1: w.MapId1, WarpId: w.WarpId}
		if _, exists := DataWarps[key]; !exists {
			DataWarps[key] = w
		}
	}
	log.Printf("Loaded %d warps", len(DataWarps))
}

// LoadDataTalks loads quest dialog data from all .ini files in the Quests/ directory.
// Supports both UTF-8 and UTF-16LE encoded files.
func LoadDataTalks(dataDir string) {
	questDir := filepath.Join(dataDir, "Quests")
	entries, err := os.ReadDir(questDir)
	if err != nil {
		log.Printf("data: could not read Quests directory: %v", err)
		return
	}
	count := 0
	errorCount := 0
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".ini") {
			continue
		}
		p := filepath.Join(questDir, entry.Name())
		raw, err := os.ReadFile(p)
		if err != nil {
			log.Printf("data: LoadDataTalks: cannot read %s: %v", entry.Name(), err)
			errorCount++
			continue
		}
		// Detect and decode UTF-16LE BOM (matching readLines() behavior for .txt)
		content := string(raw)
		if len(raw) >= 2 && raw[0] == 0xFF && raw[1] == 0xFE {
			content = string(decodeUTF16LE(raw))
		}

		// Two-pass INI parser: collect all key=value per section first
		sectionKV := make(map[string]map[string]string)
		currentSection := ""
		for _, ln := range strings.Split(content, "\n") {
			ln = strings.TrimSpace(ln)
			if ln == "" || strings.HasPrefix(ln, ";") || strings.HasPrefix(ln, "//") {
				continue
			}
			if strings.HasPrefix(ln, "[") && strings.HasSuffix(ln, "]") {
				currentSection = ln[1 : len(ln)-1]
				sectionKV[currentSection] = make(map[string]string)
				continue
			}
			if currentSection == "" {
				continue
			}
			idx := strings.IndexByte(ln, '=')
			if idx < 0 {
				continue
			}
			sectionKV[currentSection][strings.TrimSpace(ln[:idx])] = strings.TrimSpace(ln[idx+1:])
		}
		// Process [BASE] section only
		base, ok := sectionKV["BASE"]
		if !ok {
			log.Printf("data: LoadDataTalks: %s has no [BASE] section, skipping", entry.Name())
			errorCount++
			continue
		}
		baseMapId := atoi(base["MapId"])
		baseType := base["Type"]
		if baseType == "" {
			baseType = "NPC"
		}
		baseId := atoi(base["Id"])
		baseStep := atoi(base["Step"])
		if baseMapId <= 0 {
			log.Printf("data: LoadDataTalks: %s has invalid MapId=%q, skipping", entry.Name(), base["MapId"])
			errorCount++
			continue
		}
		var dialogs []string
		if diaStr := base["Dialogs"]; diaStr != "" {
			for _, d := range strings.Split(diaStr, "\t") {
				if d != "" {
					dialogs = append(dialogs, d)
				}
			}
		} else {
			log.Printf("data: LoadDataTalks: %s has empty Dialogs field, skipping", entry.Name())
			errorCount++
			continue
		}
		// Check REQUIRES section for SelectMenu
		if req, ok := sectionKV["REQUIRES"]; ok {
			if sm := req["SelectMenu"]; sm != "" {
				sel := atoi(sm)
				if sel > 0 {
					dialogs = append(dialogs, fmt.Sprintf("F4440200140C%02X", sel))
				}
			}
		}
		// Parse [OnWin] and [OnLose] reward sections
		onWinDialogs := parseDialogs(sectionKV["OnWin"])
		onLoseDialogs := parseDialogs(sectionKV["OnLose"])
		rewards := parseRewards(sectionKV["OnWin"]["Rewards"])
		randomRewards := parseRewards(sectionKV["OnWin"]["RandomRewards"])
		addSkills := parseAddSkills(sectionKV["OnWin"]["AddSkill"])
		addPets := parseAddPets(sectionKV["OnWin"]["Addpet"])
		playerEnhance := parsePlayerEnhance(sectionKV["OnWin"]["PlayerEnhanceData"])
		saveLeader := strings.EqualFold(sectionKV["OnWin"]["SaveLeaderQuests"], "AUTO")
		warpTo := parseWarpTo(sectionKV["OnWin"]["WarpTo"])
		if warpTo == nil {
			warpTo = parseWarpTo(sectionKV["OnLose"]["WarpTo"])
		}
		useItems := parseUseItems(sectionKV["OnWin"]["UseItems"])

		if len(dialogs) > 0 {
			saveTalk(baseMapId, baseType, baseId, baseStep, dialogs)
			t := DataTalks[types.KeyTalk{MapId: baseMapId, Type: baseType, Id: baseId, Step: baseStep}]
			t.OnWinDialogs = onWinDialogs
			t.OnLoseDialogs = onLoseDialogs
			t.Rewards = rewards
			t.RandomRewards = randomRewards
			t.AddSkills = addSkills
			t.AddPets = addPets
			t.PlayerEnhance = playerEnhance
			t.SaveLeader = saveLeader
			t.WarpTo = warpTo
			t.UseItems = useItems
			DataTalks[types.KeyTalk{MapId: baseMapId, Type: baseType, Id: baseId, Step: baseStep}] = t
			count++
		}
	}
	log.Printf("Loaded %d quest dialog entries from %d .ini files (%d errors)", count, len(entries), errorCount)
}

// parseDialogs splits a tab/space-separated dialog string from a section.
func parseDialogs(section map[string]string) []string {
	if section == nil {
		return nil
	}
	diaStr, ok := section["Dialogs"]
	if !ok || diaStr == "" {
		return nil
	}
	// Also check for //Dialogs (commented-out dialogs)
	if _, commented := section["//Dialogs"]; commented {
		return nil
	}
	var result []string
	for _, d := range strings.Fields(diaStr) {
		if d != "" {
			result = append(result, d)
		}
	}
	return result
}

// parseRewards parses "itemId-count-level" format: "62701-1-0 62702-1-0"
func parseRewards(s string) []types.QuestReward {
	if s == "" {
		return nil
	}
	var result []types.QuestReward
	for _, token := range strings.Fields(s) {
		parts := strings.Split(token, "-")
		if len(parts) >= 2 {
			r := types.QuestReward{
				ItemID: atoi(parts[0]),
				Count:  atoi(parts[1]),
			}
			if len(parts) >= 3 {
				r.Level = atoi(parts[2])
			}
			if r.ItemID > 0 && r.Count > 0 {
				result = append(result, r)
			}
		}
	}
	return result
}

// parseAddSkills parses "skillId level" tab-separated: "14001	1"
func parseAddSkills(s string) []types.QuestAddSkill {
	if s == "" {
		return nil
	}
	var result []types.QuestAddSkill
	for _, token := range strings.Fields(s) {
		parts := strings.Split(token, "\t")
		if len(parts) == 2 {
			result = append(result, types.QuestAddSkill{
				SkillID: atoi(parts[0]),
				Level:   atoi(parts[1]),
			})
		}
	}
	// Also try space-separated
	if len(result) == 0 {
		parts := strings.Fields(s)
		if len(parts) == 2 {
			result = append(result, types.QuestAddSkill{
				SkillID: atoi(parts[0]),
				Level:   atoi(parts[1]),
			})
		}
	}
	return result
}

// parseAddPets parses pet IDs: "22036" or "14105"
func parseAddPets(s string) []int {
	if s == "" {
		return nil
	}
	var result []int
	for _, token := range strings.Fields(s) {
		if id := atoi(token); id > 0 {
			result = append(result, id)
		}
	}
	return result
}

// parsePlayerEnhance parses "Point-1 SkillPoint-1"
func parsePlayerEnhance(s string) []types.QuestPlayerEnhance {
	if s == "" {
		return nil
	}
	var result []types.QuestPlayerEnhance
	for _, token := range strings.Fields(s) {
		parts := strings.Split(token, "-")
		if len(parts) == 2 {
			result = append(result, types.QuestPlayerEnhance{
				Field: parts[0],
				Delta: atoi(parts[1]),
			})
		}
	}
	return result
}

// parseWarpTo parses "mapId x y": "11901	210	1230"
func parseWarpTo(s string) *types.QuestWarpTo {
	if s == "" {
		return nil
	}
	parts := strings.Fields(s)
	if len(parts) >= 3 {
		return &types.QuestWarpTo{
			MapID: atoi(parts[0]),
			X:     atoi(parts[1]),
			Y:     atoi(parts[2]),
		}
	}
	return nil
}

// parseUseItems parses "itemId-0": "19001-0"
func parseUseItems(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Fields(s)
}

func saveTalk(mapId int, typ string, id, step int, dialogs []string) {
	dlen := len(dialogs)
	if dlen > 10 {
		dlen = 10
	}
	var texts [10]string
	for i := 0; i < dlen; i++ {
		texts[i] = dialogs[i]
	}
	key := types.KeyTalk{MapId: mapId, Type: typ, Id: id, Step: step}
	DataTalks[key] = types.Talk{
		MapId: mapId, Type: typ, Id: id,
		Count: dlen, Step: step, Texts: texts,
	}
}

// LoadDataTexps loads experience table from TotalExp.txt (3 exp columns per level).
func LoadDataTexps(dataDir string) {
	lines, err := readLines(filepath.Join(dataDir, "TotalExp.txt"))
	if err != nil {
		log.Printf("data: could not load TotalExp.txt: %v", err)
		return
	}
	for _, line := range lines {
		if len(line) == 0 || strings.HasPrefix(line, "//") {
			continue
		}
		parts := strings.Split(line, "\t")
		if len(parts) < 4 {
			continue
		}
		Texps[atoi(parts[0])] = types.Texp{
			Lv: atoi(parts[0]), Val0: atoi(parts[1]),
			Val1: atoi(parts[2]), Val2: atoi(parts[3]),
		}
	}
	log.Printf("Loaded %d exp levels", len(Texps))
}

// LoadDataNpcOnMap loads NPC-on-map data from NpcOnMap.txt (tab-separated, 7 fields).
// Format: MapId, Id, NpcId, X, Y, Coord, SoLuong
func LoadDataNpcOnMap(dataDir string) {
	lines, err := readLines(filepath.Join(dataDir, "NpcOnMap.txt"))
	if err != nil {
		log.Printf("data: could not load NpcOnMap.txt: %v", err)
		return
	}
	for _, line := range lines {
		if len(line) == 0 || strings.HasPrefix(line, "//") {
			continue
		}
		parts := strings.Split(line, "\t")
		if len(parts) < 7 {
			continue
		}
		key := types.KeyNpcOnMap{MapId: atoi(parts[0]), Id: atoi(parts[1])}
		if _, exists := NpcOnMap[key]; !exists {
			NpcOnMap[key] = types.NpcOnMap{
				MapId:   atoi(parts[0]),
				Id:      atoi(parts[1]),
				NpcId:   atoi(parts[2]),
				X:       atoi(parts[3]),
				Y:       atoi(parts[4]),
				XFirst:  atoi(parts[3]),
				YFirst:  atoi(parts[4]),
				Coord:   atoi(parts[5]),
				SoLuong: atoi(parts[6]),
			}
			ListKeysNpcOnMap = append(ListKeysNpcOnMap, key)
		}
	}
	log.Printf("Loaded %d npcs on map", len(NpcOnMap))
}

// LoadDataItemOnMap loads item-on-map data from ItemOnMap.txt (tab-separated, 6 fields).
// Format: MapId, Id, ItemId, X, Y, Delay
func LoadDataItemOnMap(dataDir string) {
	lines, err := readLines(filepath.Join(dataDir, "ItemOnMap.txt"))
	if err != nil {
		log.Printf("data: could not load ItemOnMap.txt: %v", err)
		return
	}
	for _, line := range lines {
		if len(line) == 0 || strings.HasPrefix(line, "//") {
			continue
		}
		parts := strings.Split(line, "\t")
		if len(parts) < 6 {
			continue
		}
		key := types.KeyItemOnMap{
			MapId:  atoi(parts[0]),
			ItemId: atoi(parts[2]),
			X:      atoi(parts[3]),
			Y:      atoi(parts[4]),
		}
		if _, exists := ItemOnMap[key]; !exists {
			ItemOnMap[key] = types.ItemOnMap{
				MapId:  atoi(parts[0]),
				ItemId: atoi(parts[2]),
				X:      atoi(parts[3]),
				Y:      atoi(parts[4]),
				Delay:  atoi(parts[5]),
			}
			ListKeysItemOnMap = append(ListKeysItemOnMap, key)
		}
	}
	log.Printf("Loaded %d items on map", len(ItemOnMap))
}

// LoadDataEVe loads enemy spawn data from EVe.txt (tab-separated, 5 fields).
// Format: MapId, NpcId, Id, X, Y
func LoadDataEVe(dataDir string) {
	lines, err := readLines(filepath.Join(dataDir, "EVe.txt"))
	if err != nil {
		log.Printf("data: could not load EVe.txt: %v", err)
		return
	}
	for _, line := range lines {
		if len(line) == 0 || strings.HasPrefix(line, "//") {
			continue
		}
		parts := strings.Split(line, "\t")
		if len(parts) < 5 {
			continue
		}
		key := types.KeyEVe{
			MapId: atoi(parts[0]),
			NpcId: atoi(parts[1]),
			Id:    atoi(parts[2]),
		}
		if _, exists := DataEVe[key]; !exists {
			DataEVe[key] = types.EVe{
				MapId: atoi(parts[0]),
				NpcId: atoi(parts[1]),
				Id:    atoi(parts[2]),
				X:     atoi(parts[3]),
				Y:     atoi(parts[4]),
			}
			ListKeysEVe = append(ListKeysEVe, key)
		}
	}
	log.Printf("Loaded %d eve spawns", len(DataEVe))
}

// LoadDataBattleGates loads battle gate data from BattleGate.txt.
func LoadDataBattleGates(dataDir string) {
	lines, err := readLines(filepath.Join(dataDir, "BattleGate.txt"))
	if err != nil {
		log.Printf("data: could not load BattleGate.txt: %v", err)
		return
	}
	for _, line := range lines {
		if len(line) < 5 || strings.HasPrefix(line, "//") {
			continue
		}
		parts := strings.Split(line, "\t")
		if len(parts) < 13 {
			continue
		}
		var slots [10]int
		for i := 0; i < 10 && i+3 < len(parts); i++ {
			slots[i] = atoi(parts[i+3])
		}
		key := types.BattleGatesKey{MapId: atoi(parts[0]), WarpId: atoi(parts[1])}
		DataBattleGates[key] = types.BattleGates{
			MapId: atoi(parts[0]), WarpId: atoi(parts[1]),
			Diahinh: atoi(parts[2]), Slots: slots,
		}
	}
	LoadedData = true
	log.Printf("Loaded %d battle gates", len(DataBattleGates))
}

// --- Formula loaders ---

func LoadDataFormulaHP(dataDir string)   { loadFormula(filepath.Join(dataDir, "HP.txt"), FormulaHP) }
func LoadDataFormulaHPCS(dataDir string) { loadFormula(filepath.Join(dataDir, "HPCS.txt"), FormulaHPCS) }
func LoadDataFormulaSP(dataDir string)   { loadFormula(filepath.Join(dataDir, "SP.txt"), FormulaSP) }
func LoadDataFormulaSPCS(dataDir string) { loadFormula(filepath.Join(dataDir, "SPCS.txt"), FormulaSPCS) }

func loadFormula(path string, target map[int][]int) {
	lines, err := readLines(path)
	if err != nil {
		log.Printf("data: could not load %s: %v", path, err)
		return
	}
	for _, line := range lines {
		if len(line) == 0 || strings.HasPrefix(line, "//") {
			continue
		}
		parts := strings.Split(line, "\t")
		if len(parts) < 2 {
			continue
		}
		vals := make([]int, len(parts)-1)
		for i, p := range parts[1:] {
			vals[i] = atoi(p)
		}
		target[atoi(parts[0])] = vals
	}
}

// --- Lookup helpers ---

func GetDataNpc(id int, field string) int {
	if id <= 0 {
		return 0
	}
	n, ok := DataNpcs[id]
	if !ok {
		return 0
	}
	switch field {
	case "Id":
		return n.ID
	case "Lv":
		return n.Lv
	case "Thuoctinh":
		return n.Thuoctinh
	case "Hp":
		return n.Hp
	case "Sp":
		return n.Sp
	case "Hpx":
		return n.Hpx
	case "Spx":
		return n.Spx
	case "Int":
		return n.Int
	case "Atk":
		return n.Atk
	case "Def":
		return n.Def
	case "Agi":
		return n.Agi
	case "Skill1":
		return n.Skill1
	case "Skill2":
		return n.Skill2
	case "Skill3":
		return n.Skill3
	case "Skill4":
		return n.Skill4
	case "Item1":
		return n.Item1
	case "Item2":
		return n.Item2
	case "Item3":
		return n.Item3
	case "Item4":
		return n.Item4
	case "Item5":
		return n.Item5
	case "Item6":
		return n.Item6
	case "Bat":
		return n.Bat
	case "Reborn":
		return n.Reborn
	}
	return 0
}

func GetDataNpcName(id int) string {
	if id <= 0 {
		return ""
	}
	n, ok := DataNpcs[id]
	if !ok {
		return ""
	}
	return n.Name
}

func GetDataNpcExists(id int) bool {
	_, ok := DataNpcs[id]
	return ok
}

func GetDataSkill(id int, field string) int {
	if id <= 0 {
		return 0
	}
	s, ok := DataSkills[id]
	if !ok {
		return 0
	}
	switch field {
	case "Id":
		return s.ID
	case "Sp":
		return s.Sp
	case "Point":
		return s.Point
	case "Thuoctinh":
		return s.Thuoctinh
	case "IdDK1":
		return s.IdDK1
	case "IdDK2":
		return s.IdDK2
	case "IdDK3":
		return s.IdDK3
	case "IdDK4":
		return s.IdDK4
	case "IdDK5":
		return s.IdDK5
	case "LvMax":
		return s.LvMax
	case "Type":
		return s.Type
	case "DoManh":
		return s.DoManh
	case "SLdanh":
		return s.SLdanh
	case "Reborn":
		return s.Reborn
	case "Combo":
		return s.Combo
	case "Delay":
		return s.Delay
	case "TroiBuff":
		return s.TroiBuff
	}
	return 0
}

func GetDataSkillExists(id int) bool {
	_, ok := DataSkills[id]
	return ok
}

func GetDataItem(id int, field string) int {
	if id <= 0 {
		return 0
	}
	it, ok := DataItems[id]
	if !ok {
		return 0
	}
	switch field {
	case "id":
		return it.ID
	case "Lv":
		return it.Lv
	case "Hp":
		return it.Hp
	case "Sp":
		return it.Sp
	case "Int1":
		return it.Int1
	case "Atk1":
		return it.Atk1
	case "Def1":
		return it.Def1
	case "Hpx1":
		return it.Hpx1
	case "Spx1":
		return it.Spx1
	case "Agi1":
		return it.Agi1
	case "Fai1":
		return it.Fai1
	case "Int2":
		return it.Int2
	case "Atk2":
		return it.Atk2
	case "Def2":
		return it.Def2
	case "Hpx2":
		return it.Hpx2
	case "Spx2":
		return it.Spx2
	case "Agi2":
		return it.Agi2
	case "Fai2":
		return it.Fai2
	case "Thuoctinh":
		return it.Thuoctinh
	case "GiatriThuoctinh":
		return it.GiatriThuoctinh
	case "Loai":
		return it.Loai
	}
	return 0
}

func GetDataItemExists(id int) bool {
	_, ok := DataItems[id]
	return ok
}

func GetHP(hpType string, lv int, hpx int) int {
	var table map[int][]int
	switch hpType {
	case "FormulaHP":
		table = FormulaHP
	case "FormulaHPCS":
		table = FormulaHPCS
	default:
		return 0
	}
	if arr, ok := table[hpx]; ok && lv >= 0 && lv < len(arr) {
		return arr[lv]
	}
	return 0
}

func GetSP(spType string, lv int, spx int) int {
	var table map[int][]int
	switch spType {
	case "FormulaSP":
		table = FormulaSP
	case "FormulaSPCS":
		table = FormulaSPCS
	default:
		return 0
	}
	if arr, ok := table[spx]; ok && lv >= 0 && lv < len(arr) {
		return arr[lv]
	}
	return 0
}

func GetDataWarpExists(mapId1, warpId int) bool {
	_, ok := DataWarps[types.KeyWarp{MapId1: mapId1, WarpId: warpId}]
	return ok
}

func GetDataWarp(mapId1, warpId int, field string) int {
	w, ok := DataWarps[types.KeyWarp{MapId1: mapId1, WarpId: warpId}]
	if !ok {
		return 0
	}
	switch field {
	case "MapId1":
		return w.MapId1
	case "WarpId":
		return w.WarpId
	case "MapId2":
		return w.MapId2
	case "X":
		return w.X
	case "Y":
		return w.Y
	case "Battle":
		return w.Battle
	}
	return 0
}

func GetDataTalkCount(mapId int, typ string, id, step int) int {
	t, ok := DataTalks[types.KeyTalk{MapId: mapId, Type: typ, Id: id, Step: step}]
	if !ok {
		return 0
	}
	return t.Count
}

func GetDataTalkString(mapId int, typ string, id, step, talkIdx int) string {
	t, ok := DataTalks[types.KeyTalk{MapId: mapId, Type: typ, Id: id, Step: step}]
	if !ok || talkIdx < 1 || talkIdx > 10 {
		return ""
	}
	return t.Texts[talkIdx-1]
}

func GetDataTalkExists(mapId int, typ string, id, step int) bool {
	_, ok := DataTalks[types.KeyTalk{MapId: mapId, Type: typ, Id: id, Step: step}]
	return ok
}

// GetDataTalk returns the full Talk struct (or zero-value if not found).
func GetDataTalk(mapId int, typ string, id, step int) types.Talk {
	return DataTalks[types.KeyTalk{MapId: mapId, Type: typ, Id: id, Step: step}]
}

func TexpGetLvUp(currentLv, reborn, texp int) int {
	if currentLv >= 200 {
		return 0
	}
	result := 0
	for i := currentLv; i < 200; i++ {
		t, ok := Texps[i]
		if !ok {
			continue
		}
		var required int
		switch reborn {
		case 0:
			required = t.Val0
		case 1:
			required = t.Val1
		case 2:
			required = t.Val2
		default:
			return result
		}
		if texp < required {
			return result
		}
		if texp >= required {
			result = i - currentLv + 1
		}
	}
	return result
}

// readLines reads a file and returns all non-empty lines.
// Supports UTF-8 and UTF-16LE (with BOM) encoded files.
func readLines(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	// Read first 2 bytes to check for UTF-16LE BOM
	bom := make([]byte, 2)
	n, _ := f.Read(bom)
	var scanner *bufio.Scanner
	if n >= 2 && bom[0] == 0xFF && bom[1] == 0xFE {
		// UTF-16LE: read all, decode to UTF-8, then scan
		remain, _ := io.ReadAll(f)
		combined := append(bom[:n], remain...)
		utf8bytes := decodeUTF16LE(combined)
		scanner = bufio.NewScanner(bytes.NewReader(utf8bytes))
	} else {
		// UTF-8: seek back to start
		f.Seek(0, 0)
		scanner = bufio.NewScanner(f)
	}

	var lines []string
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			lines = append(lines, line)
		}
	}
	return lines, scanner.Err()
}

// decodeUTF16LE converts UTF-16LE bytes (with optional BOM) to UTF-8.
func decodeUTF16LE(b []byte) []byte {
	if len(b) >= 2 && b[0] == 0xFF && b[1] == 0xFE {
		b = b[2:]
	}
	u16 := make([]uint16, len(b)/2)
	for i := range u16 {
		u16[i] = uint16(b[2*i]) | uint16(b[2*i+1])<<8
	}
	runes := utf16.Decode(u16)
	var buf bytes.Buffer
	for _, r := range runes {
		buf.WriteRune(r)
	}
	return buf.Bytes()
}

func atoi(s string) int {
	v, err := strconv.Atoi(s)
	if err != nil {
		return 0
	}
	return v
}
