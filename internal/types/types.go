package types

// PacketHeader is the constant header for all game packets
const PacketHeader = "F444"

// Type_Player holds the column names for the Player table
const (
	TypePlayerID            = "Id"
	TypePlayerName          = "Name"
	TypePlayerLv            = "Lv"
	TypePlayerHp            = "Hp"
	TypePlayerHpmax         = "Hpmax"
	TypePlayerSp            = "Sp"
	TypePlayerSpmax         = "Spmax"
	TypePlayerPoint         = "Point"
	TypePlayerSkillPoint    = "SkillPoint"
	TypePlayerInt           = "Int"
	TypePlayerAtk           = "Atk"
	TypePlayerDef           = "Def"
	TypePlayerHpx           = "Hpx"
	TypePlayerSpx           = "Spx"
	TypePlayerAgi           = "Agi"
	TypePlayerInt2          = "Int2"
	TypePlayerAtk2          = "Atk2"
	TypePlayerDef2          = "Def2"
	TypePlayerHpx2          = "Hpx2"
	TypePlayerSpx2          = "Spx2"
	TypePlayerAgi2          = "Agi2"
	TypePlayerTExp          = "TExp"
	TypePlayerMapId         = "MapId"
	TypePlayerMapX          = "MapX"
	TypePlayerMapY          = "MapY"
	TypePlayerReborn        = "Reborn"
	TypePlayerJob           = "Job"
	TypePlayerSex           = "Sex"
	TypePlayerHair          = "Hair"
	TypePlayerThuoctinh     = "Thuoctinh"
	TypePlayerGhost         = "Ghost"
	TypePlayerGod           = "God"
	TypePlayerColor         = "Color"
	TypePlayerGold          = "Gold"
	TypePlayerTiengtam      = "Tiengtam"
	TypePlayerGocnhin       = "Gocnhin"
	TypePlayerSttPetXuatChien = "SttPetXuatChien"
	TypePlayerPk            = "Pk"
	TypePlayerThamChien     = "ThamChien"
)

// Type_Pet holds the column names for the Pet table
const (
	TypePetStt        = "Stt"
	TypePetID         = "Id"
	TypePetLv         = "Lv"
	TypePetName       = "Name"
	TypePetThuoctinh  = "Thuoctinh"
	TypePetReborn     = "Reborn"
	TypePetHp         = "Hp"
	TypePetHpmax      = "Hpmax"
	TypePetSp         = "Sp"
	TypePetSpmax      = "Spmax"
	TypePetInt        = "Int"
	TypePetAtk        = "Atk"
	TypePetDef        = "Def"
	TypePetHpx        = "Hpx"
	TypePetSpx        = "Spx"
	TypePetAgi        = "Agi"
	TypePetFai        = "Fai"
	TypePetTexp       = "Texp"
	TypePetInt2       = "Int2"
	TypePetAtk2       = "Atk2"
	TypePetDef2       = "Def2"
	TypePetHpx2       = "Hpx2"
	TypePetSpx2       = "Spx2"
	TypePetAgi2       = "Agi2"
	TypePetThd        = "Thd"
	TypePetSkillPoint = "SkillPoint"
	TypePetQuest      = "Quest"
	TypePetIdSkill1   = "IdSkill1"
	TypePetLvSkill1   = "LvSkill1"
	TypePetIdSkill2   = "IdSkill2"
	TypePetLvSkill2   = "LvSkill2"
	TypePetIdSkill3   = "IdSkill3"
	TypePetLvSkill3   = "LvSkill3"
	TypePetIdSkill4   = "IdSkill4"
	TypePetLvSkill4   = "LvSkill4"
)

// Type_Status holds the hex status identifiers used in packets
const (
	TypeStatusHp        = "19"
	TypeStatusSp        = "1A"
	TypeStatusInt       = "1B"
	TypeStatusAtk       = "1C"
	TypeStatusDef       = "1D"
	TypeStatusAgi       = "1E"
	TypeStatusHpx       = "1F"
	TypeStatusSpx       = "20"
	TypeStatusLv        = "23"
	TypeStatusTExp      = "24"
	TypeStatusSkillPoint = "25"
	TypeStatusPoint     = "26"
	TypeStatusHpx2      = "CF"
	TypeStatusSpx2      = "D0"
	TypeStatusAtk2      = "D2"
	TypeStatusDef2      = "D3"
	TypeStatusInt2      = "D4"
	TypeStatusAgi2      = "D6"
	TypeStatusTiengTam  = "3E"
	TypeStatusFai       = "40"
)

// Type_Skill holds the column names for the Skill table
const (
	TypeSkillID       = "Id"
	TypeSkillSp       = "Sp"
	TypeSkillPoint    = "Point"
	TypeSkillThuoctinh = "Thuoctinh"
	TypeSkillIdDK1    = "IdDK1"
	TypeSkillIdDK2    = "IdDK2"
	TypeSkillIdDK3    = "IdDK3"
	TypeSkillIdDK4    = "IdDK4"
	TypeSkillIdDK5    = "IdDK5"
	TypeSkillIdDK6    = "IdDK6"
	TypeSkillLvMax    = "LvMax"
	TypeSkillType     = "Type"
	TypeSkillDoManh   = "DoManh"
	TypeSkillSLdanh   = "SLdanh"
	TypeSkillReborn   = "Reborn"
	TypeSkillCombo    = "Combo"
	TypeSkillDelay    = "Delay"
	TypeSkillTroiBuff = "TroiBuff"
)

// Type_Homdo holds the column names for the Homdo/Trangbi table
const (
	TypeHomdoID            = "Id"
	TypeHomdoCount         = "Count"
	TypeHomdoLv            = "Lv"
	TypeHomdoDoben         = "Doben"
	TypeHomdoInt1          = "Int1"
	TypeHomdoAtk1          = "Atk1"
	TypeHomdoDef1          = "Def1"
	TypeHomdoHpx1          = "Hpx1"
	TypeHomdoSpx1          = "Spx1"
	TypeHomdoAgi1          = "Agi1"
	TypeHomdoFai1          = "Fai1"
	TypeHomdoInt2          = "Int2"
	TypeHomdoAtk2          = "Atk2"
	TypeHomdoDef2          = "Def2"
	TypeHomdoHpx2          = "Hpx2"
	TypeHomdoSpx2          = "Spx2"
	TypeHomdoAgi2          = "Agi2"
	TypeHomdoFai2          = "Fai2"
	TypeHomdoHp            = "Hp"
	TypeHomdoSp            = "Sp"
	TypeHomdoLong          = "Long"
	TypeHomdoGiatriLong    = "GiatriLong"
	TypeHomdoKhang         = "Khang"
	TypeHomdoThuoctinh     = "Thuoctinh"
	TypeHomdoGiatriThuoctinh = "GiatriThuoctinh"
	TypeHomdoLoai          = "Loai"
	TypeHomdoTExp          = "TExp"
)

// Type_Npc holds the column names for the Npc table
const (
	TypeNpcID       = "Id"
	TypeNpcName     = "Name"
	TypeNpcLv       = "Lv"
	TypeNpcThuoctinh = "Thuoctinh"
	TypeNpcHp       = "Hp"
	TypeNpcSp       = "Sp"
	TypeNpcHpx      = "Hpx"
	TypeNpcSpx      = "Spx"
	TypeNpcInt      = "Int"
	TypeNpcAtk      = "Atk"
	TypeNpcDef      = "Def"
	TypeNpcAgi      = "Agi"
	TypeNpcSkill1   = "Skill1"
	TypeNpcSkill2   = "Skill2"
	TypeNpcSkill3   = "Skill3"
	TypeNpcSkill4   = "Skill4"
	TypeNpcItem1    = "Item1"
	TypeNpcItem2    = "Item2"
	TypeNpcItem3    = "Item3"
	TypeNpcItem4    = "Item4"
	TypeNpcItem5    = "Item5"
	TypeNpcItem6    = "Item6"
	TypeNpcBat      = "Bat"
	TypeNpcReborn   = "Reborn"
)

// Type_Item holds the column names for the Items table
const (
	TypeItemID            = "id"
	TypeItemName          = "Name"
	TypeItemLv            = "Lv"
	TypeItemHp            = "Hp"
	TypeItemSp            = "Sp"
	TypeItemInt1          = "Int1"
	TypeItemAtk1          = "Atk1"
	TypeItemDef1          = "Def1"
	TypeItemHpx1          = "Hpx1"
	TypeItemSpx1          = "Spx1"
	TypeItemAgi1          = "Agi1"
	TypeItemFai1          = "Fai1"
	TypeItemInt2          = "Int2"
	TypeItemAtk2          = "Atk2"
	TypeItemDef2          = "Def2"
	TypeItemHpx2          = "Hpx2"
	TypeItemSpx2          = "Spx2"
	TypeItemAgi2          = "Agi2"
	TypeItemFai2          = "Fai2"
	TypeItemThuoctinh     = "Thuoctinh"
	TypeItemGiatriThuoctinh = "GiatriThuoctinh"
	TypeItemLoai          = "Loai"
)

// Type_Warp holds the column names for the Warps table
const (
	TypeWarpMapId1 = "MapId1"
	TypeWarpWarpId = "WarpId"
	TypeWarpMapId2 = "MapId2"
	TypeWarpX      = "X"
	TypeWarpY      = "Y"
)

// Type_NpcOnMap holds the column names for the NpcOnMap table
const (
	TypeNpcOnMapMapId   = "MapId"
	TypeNpcOnMapId      = "Id"
	TypeNpcOnMapNpcId   = "NpcId"
	TypeNpcOnMapX       = "X"
	TypeNpcOnMapY       = "Y"
	TypeNpcOnMapCoord   = "Coord"
	TypeNpcOnMapSoLuong = "SoLuong"
	TypeNpcOnMapDelay   = "Delay"
	TypeNpcOnMapXFirst  = "X_First"
	TypeNpcOnMapYFirst  = "Y_First"
	TypeNpcOnMapIdBattle = "IdBattle"
)

// Type_ItemOnMap holds the column names for the ItemOnMap table
const (
	TypeItemOnMapMapId    = "MapId"
	TypeItemOnMapId       = "Id"
	TypeItemOnMapItemId   = "ItemId"
	TypeItemOnMapX        = "X"
	TypeItemOnMapY        = "Y"
	TypeItemOnMapDelay    = "Delay"
	TypeItemOnMapDelayDec = "DelayDec"
)

// Type_Battle holds the column names for the WarInfo table
const (
	TypeBattleType         = "Type"
	TypeBattleId           = "Id"
	TypeBattleIdNpcOnMap   = "IdNpcOnMap"
	TypeBattleIdChar       = "IdChar"
	TypeBattleRow          = "Row"
	TypeBattleColumn       = "Column"
	TypeBattleHpMax        = "HpMax"
	TypeBattleSpMax        = "SpMax"
	TypeBattleHp           = "Hp"
	TypeBattleSp           = "Sp"
	TypeBattleLv           = "Lv"
	TypeBattleThuoctinh    = "Thuoctinh"
	TypeBattleLeaderId     = "LeaderId"
	TypeBattleIdSkill      = "IdSkill"
	TypeBattleRowAttack    = "RowAttack"
	TypeBattleColumnAttack = "ColumnAttack"
	TypeBattleInt          = "Int"
	TypeBattleAtk          = "Atk"
	TypeBattleDef          = "Def"
	TypeBattleAgi          = "Agi"
	TypeBattleTeam         = "Team"
	TypeBattlePacket       = "Packet"
	TypeBattleRandom       = "Random"
	TypeBattleLvSKill      = "LvSKill"
	TypeBattleReborn       = "Reborn"
	TypeBattleType3Id      = "Type3_Id"
	TypeBattleType3Lv      = "Type3_Lv"
	TypeBattleType3Turn    = "Type3_Turn"
	TypeBattleType4Id      = "Type4_Id"
	TypeBattleType4Lv      = "Type4_Lv"
	TypeBattleType4Turn    = "Type4_Turn"
	TypeBattleType15Id     = "Type15_Id"
	TypeBattleType15Lv     = "Type15_Lv"
	TypeBattleType15Turn   = "Type15_Turn"
	TypeBattleType19Id     = "Type19_Id"
	TypeBattleType19Lv     = "Type19_Lv"
	TypeBattleType19Turn   = "Type19_Turn"
	TypeBattleAttacked     = "Attacked"
	TypeBattleExp          = "Exp"
)

// Type_Account holds the column names for the Account table
const (
	TypeAccountID    = "Id"
	TypeAccountPass1 = "pass1"
	TypeAccountPass2 = "Pass2"
)

// Type_BattleGate holds the column names for the BattleGate table
const (
	TypeBattleGateId      = "Id"
	TypeBattleGateDiahinh = "Diahinh"
)

// Type_MySkill holds the column names for the MySkill table
const (
	TypeMySkillId   = "Id"
	TypeMySkillLv   = "Lv"
	TypeMySkillSp   = "Sp"
	TypeMySkillSave = "Save"
)

// Type_Thung holds the chest/container type names
const (
	TypeThungTrangbi = "Trangbi"
	TypeThungHomdo   = "Homdo"
	TypeThungTuideo  = "Tuideo"
	TypeThungLuulang = "Luulang"
)

// Type_GetHp holds the HP formula type names
const (
	TypeGetHpHp    = "FormulaHP"
	TypeGetHpHpCs  = "FormulaHPCS"
	TypeGetHpHPTs1 = "FormulaHPTS1"
	TypeGetHpHPTs2 = "FormulaHPTS2"
	TypeGetHpHPTs3 = "FormulaHPTS3"
	TypeGetHpHPTs4 = "FormulaHPTS4"
)

// Type_GetSp holds the SP formula type names
const (
	TypeGetSpSp    = "FormulaSP"
	TypeGetSpSpCs  = "FormulaSPCS"
	TypeGetSpSpTs1 = "FormulaSPTS1"
	TypeGetSpSpTs2 = "FormulaSPTS2"
	TypeGetSpSpTs3 = "FormulaSPTS3"
	TypeGetSpSpTs4 = "FormulaSPTS4"
)

// Type_Talk holds the column names for the Talks table
const (
	TypeTalkMapId = "MapId"
	TypeTalkType  = "Type"
	TypeTalkId    = "Id"
	TypeTalkCount = "Count"
)

// Type_StatusAttack_Def_Lantranh holds battle position status values
const (
	StatusPosAttack   = 0
	StatusPosDef      = 1
	StatusPosLantranh = 2
)

// Type_StatusAttackMiss holds attack/miss status values
const (
	TypeAttack = 1
	TypeMiss   = 0
)

// Type_StatusBuffHpSP holds buff status values
const (
	TypeBuffAttack = 1
	TypeBuff       = 0
)

// Type_StatusTroiBuffHpSp holds debuff/buff type IDs
const (
	TypeTroiBuffMiss  = 0
	TypeTroiBuffType3 = 221
	TypeTroiBuffType4 = 222
	TypeTroiBuffType15 = 223
	TypeTroiBuffType19 = 225
	TypeTroiBuffHp    = 25
	TypeTroiBuffSp    = 26
	TypeTroiBuffHochu = 14
)

// Type_TroiBuffEnd holds debuff end values
const (
	TypeTroiBuffEndType3  = 1
	TypeTroiBuffEndType4  = 2
	TypeTroiBuffEndType15 = 3
	TypeTroiBuffEndType19 = 5
)

// --- Data Structures ---

// HomdoInfo represents an inventory item slot
type HomdoInfo struct {
	ID               int
	Lv               int
	Count            int
	Doben            int
	Int1, Atk1, Def1, Hpx1, Spx1, Agi1, Fai1 int
	Int2, Atk2, Def2, Hpx2, Spx2, Agi2, Fai2 int
	Hp, Sp                              int
	Long                                int
	GiatriLong                          int
	Khang                               int
	Thuoctinh                           int
	GiatriThuoctinh                     int
	Loai                                int
	TExp                                int
}

// Npc represents an NPC template
type Npc struct {
	ID                     int
	Name                   string
	Lv, Thuoctinh, Hp, Sp int
	Hpx, Spx              int
	Int, Atk, Def, Agi    int
	Skill1, Skill2, Skill3, Skill4 int
	Item1, Item2, Item3, Item4, Item5, Item6 int
	Bat, Reborn            int
}

// Skill represents a skill template
type Skill struct {
	ID                     int
	Sp, Point, Thuoctinh  int
	IdDK1, IdDK2, IdDK3, IdDK4, IdDK5, IdDK6 int
	LvMax, Type, DoManh   int
	SLdanh                int
	Reborn                int
	Combo                 int
	Delay                 int
	TroiBuff              int
}

// Item represents an item template
type Item struct {
	ID                        int
	Name                      string
	Lv, Hp, Sp               int
	Int1, Atk1, Def1, Hpx1, Spx1, Agi1, Fai1 int
	Int2, Atk2, Def2, Hpx2, Spx2, Agi2, Fai2 int
	Thuoctinh, GiatriThuoctinh int
	Loai                     int
}

// Warp represents a warp point between maps
type Warp struct {
	MapId1, WarpId, MapId2 int
	X, Y                   int
	Battle                 int
}

// KeyWarp is the composite key for Warp lookup
type KeyWarp struct {
	MapId1 int
	WarpId int
}

// MyPet represents a player's pet slot
type MyPet struct {
	ID    int
	Name  string
	Quest int
}

// Texp represents an experience table entry
type Texp struct {
	Lv       int
	Val0     int
	Val1     int
	Val2     int
}

// Talk represents an NPC dialogue entry
type Talk struct {
	MapId      int
	Type       string
	Id         int
	Count      int
	Step       int
	Texts      [10]string
	// Quest rewards (parsed from [OnWin] / [OnLose] sections)
	OnWinDialogs  []string  // Success dialogs
	OnLoseDialogs []string  // Failure dialogs
	Rewards       []QuestReward
	RandomRewards []QuestReward
	AddSkills     []QuestAddSkill
	AddPets       []int
	PlayerEnhance []QuestPlayerEnhance
	SaveLeader    bool
	WarpTo        *QuestWarpTo
	UseItems      []string
}

// QuestReward represents an item reward: itemId-count-enhanceLevel
type QuestReward struct {
	ItemID int
	Count  int
	Level  int
}

// QuestAddSkill represents a skill reward: skillId level
type QuestAddSkill struct {
	SkillID int
	Level   int
}

// QuestPlayerEnhance represents player stat changes: e.g. "Point-1" or "SkillPoint-1"
type QuestPlayerEnhance struct {
	Field string // "Point", "SkillPoint", etc.
	Delta int    // typically -1 (deduct)
}

// QuestWarpTo represents a warp destination
type QuestWarpTo struct {
	MapID int
	X     int
	Y     int
}

// KeyTalk is the composite key for Talk lookup
type KeyTalk struct {
	MapId int
	Type  string
	Id    int
	Step  int
}

// NpcOnMap represents an NPC placed on a map
type NpcOnMap struct {
	MapId, Id, NpcId int
	XFirst, YFirst   int
	Coord            int
	X, Y             int
	Delay            int
	SoLuong          int
	IdBattle         int
}

// KeyNpcOnMap is the composite key for NpcOnMap lookup
type KeyNpcOnMap struct {
	MapId int
	Id    int
}

// ItemOnMap represents an item placed on a map
type ItemOnMap struct {
	MapId, ItemId, X, Y int
	Delay, DelayDec     int
}

// KeyItemOnMap is the composite key for ItemOnMap lookup
type KeyItemOnMap struct {
	MapId  int
	ItemId int
	X, Y   int
}

// ItemDropOnMap represents a dropped item on a map
type ItemDropOnMap struct {
	MapId, MapX, MapY, Delay, Slot int
	Id, Lv, Count, Doben          int
	Int1, Atk1, Def1, Hpx1, Spx1, Agi1, Fai1 int
	Int2, Atk2, Def2, Hpx2, Spx2, Agi2, Fai2 int
	Hp, Sp                         int
	Long, GiatriLong, Khang        int
	Thuoctinh, GiatriThuoctinh     int
	Loai, TExp, Gold              int
}

// KeyItemDropOnMap is the composite key for ItemDropOnMap lookup
type KeyItemDropOnMap struct {
	MapId int
	Slot  int
}

// BattleGates represents a battle gate configuration
type BattleGates struct {
	MapId, WarpId, Diahinh int
	Slots                  [10]int
}

// BattleGatesKey is the composite key for BattleGates lookup
type BattleGatesKey struct {
	MapId  int
	WarpId int
}

// EVe represents an enemy spawn entry (EVe.txt) — which NPCs spawn on which map tiles.
type EVe struct {
	MapId    int
	NpcId    int
	Id       int
	X, Y     int
}

// KeyEVe is the composite key for EVe lookup (unique per NPC per tile).
type KeyEVe struct {
	MapId int
	NpcId int
	Id    int
}

// WarInfo represents a unit in a battle
type WarInfo struct {
	Type, Id, IdNpcOnMap, IdChar int
	Row, Column                  int
	HpMax, SpMax, Hp, Sp        int
	Lv, Thuoctinh               int
	LeaderId                     int
	IdSkill                      int
	RowAttack, ColumnAttack      int
	Int, Atk, Def, Agi           int
	Team                         int
	Random                       int
	LvSKill                      int
	Reborn                       int
	Type3_Id, Type3_Lv, Type3_Turn   int
	Type4_Id, Type4_Lv, Type4_Turn   int
	Type15_Id, Type15_Lv, Type15_Turn int
	Type19_Id, Type19_Lv, Type19_Turn int
	Attacked                     int
	Exp                          int
	Packet                       string
}

// TeamDeffender represents a team of defenders
type TeamDeffender struct {
	IDs [10]int
}

// PlayerData holds all player fields for DB load/save
type PlayerData struct {
	ID                     int
	Name                   string
	Lv                     int
	Hp, HpMax, Sp, SpMax  int
	Point, SkillPoint      int
	Int, Atk, Def, Hpx, Spx, Agi       int
	Int2, Atk2, Def2, Hpx2, Spx2, Agi2 int
	TExp                   int
	MapId, MapX, MapY      int
	Reborn, Job, Sex, Hair int
	Thuoctinh, Ghost, God  int
	Color                  string
	Gold, Tiengtam, Gocnhin int
	SttPetXuatChien, Pk, ThamChien int
}

// SkillEntry holds one row from the Skill table
type SkillEntry struct {
	Id   int
	Lv   int
	Sp   int
	Save int
}

// SkillSaveEntry holds one row from the SkillSave table
type SkillSaveEntry struct {
	Id      int
	IdSkill int
}

// HomdoEntry holds one row from Homdo/Tuideo/Luulang tables
type HomdoEntry struct {
	Slot             int
	Id               int
	Count            int
	Doben            int
	Thuoctinh        int
	GiatriThuoctinh  int
	Long             int
	GiatriLong       int
	Khang            int
	TExp             int
}
