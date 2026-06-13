package server

import (
	"fmt"
	"log"
	"net"
	"sync"
	"time"

	"tsonline-server/internal/database"
	"tsonline-server/internal/packet"
	"tsonline-server/internal/types"
)

// Client represents a connected game client.
type Client struct {
	conn   net.Conn
	server *Server
	id     int
	mu     sync.Mutex
	buf    string

	MyID              int
	MyName            string
	MyLv              int
	MyHp              int
	MyHpMax           int
	MySp              int
	MySpMax           int
	MyPoint           int
	MySkillPoint      int
	MyInt             int
	MyAtk             int
	MyDef             int
	MyHpx             int
	MySpx             int
	MyAgi             int
	MyInt2            int
	MyAtk2            int
	MyDef2            int
	MyHpx2            int
	MySpx2            int
	MyAgi2            int
	MyTExp            int
	MyMapID           int
	MyMapX            int
	MyMapY            int
	MyGocnhin         int
	MyReborn          int
	MyJob             int
	MySex             int
	MyHair            int
	MyThuoctinh       int
	MyGhost           int
	MyGod             int
	MyColor           string
	MyGold            int
	MyTiengtam        int
	MySttPetXuatChien int
	MyPk              int
	MyThamChien       int
	MyDongtac         int
	MyHorse           int
	MyIdBattle        int
	MyIdLeader        int
	MyIdQS            int
	MyIdMem1          int
	MyIdMem2          int
	MyIdMem3          int
	MyIdMem4          int

	// C# flags
	MyLogined  int
	WarpFinish bool

	// C# talk/quest state
	TalkCount   int
	IdTalking   int // NPC-on-map ID (NpcOnMap.Id)
	IdNpcTalking int // actual NPC ID (NpcOnMap.NpcId)
	TypeTalk    string
	SelectMenu  int // C# SelectMenu: value from dialog menu packet

	ListPet map[int]types.MyPet
}

func NewClient(conn net.Conn, server *Server) *Client {
	c := &Client{
		conn:    conn,
		server:  server,
		ListPet: make(map[int]types.MyPet),
	}
	// Khởi tạo ListPet slots 1-4 (giống C# constructor)
	for i := 1; i <= 4; i++ {
		c.ListPet[i] = types.MyPet{}
	}
	return c
}

func (c *Client) ReadLoop() {
	defer func() {
		c.server.removeClient(c.id)
		c.conn.Close()
		c.server.wg.Done()
	}()
	var rawBuf [8192]byte
	for {
		if c.server.ctx.Err() != nil {
			return
		}
		if err := c.conn.SetReadDeadline(time.Now().Add(60 * time.Second)); err != nil {
			return
		}
		n, err := c.conn.Read(rawBuf[:])
		if err != nil {
			if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
				continue
			}
			return
		}
		if n == 0 {
			continue
		}
		decoded := packet.XORDecode(rawBuf[:n])
		c.buf += packet.BytesToHexString(decoded)
		c.processBuffer()
	}
}

func (c *Client) processBuffer() {
	for len(c.buf) >= 8 {
		lenHex := c.buf[4:8]
		pktLen := packet.HexToInt(lenHex)
		totalHex := 8 + pktLen*2
		if len(c.buf) < totalHex {
			return
		}
		pktHex := c.buf[:totalHex]
		c.buf = c.buf[totalHex:]
		c.processPacket(pktHex)
	}
}

func (c *Client) processPacket(pktHex string) {
	if len(pktHex) < 8 {
		return
	}
	pktHex = toUpper(pktHex)
	if len(pktHex) < 4 || pktHex[:4] != types.PacketHeader {
		log.Printf("client %d: invalid header: %s", c.id, pktHex[:4])
		return
	}
	lenHex := pktHex[4:8]
	pktLen := packet.HexToInt(lenHex)
	if pktLen == 0 {
		return
	}
	dataHex := pktHex[8:]
	data, err := packet.HexStringToBytes(dataHex)
	if err != nil || len(data) == 0 {
		return
	}
	opcode := data[0]
	log.Printf("[RX] client %d: F444 len=%d opcode=0x%02X data=%s", c.id, pktLen, opcode, dataHex)
	handler, ok := opcodeHandlers[opcode]
	if !ok {
		log.Printf("client %d: unhandled opcode: 0x%02X", c.id, opcode)
		return
	}
	handler(c, opcode, data)
}

func (c *Client) SendPacket(pkt string) {
	if c.conn == nil {
		return
	}
	data, err := packet.HexStringToBytes(pkt)
	if err != nil {
		log.Printf("client %d: invalid packet hex: %v", c.id, err)
		return
	}
	encoded := packet.XOREncode(data)
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, err := c.conn.Write(encoded); err != nil {
		log.Printf("client %d: write error: %v", c.id, err)
	}
}

func (c *Client) Disconnect() {
	if c.conn != nil {
		c.conn.Close()
	}
}

func (c *Client) SendPlayerUpdateStatus(statusType string, value int) {
	sign := "01"
	if value < 0 {
		sign = "02"
		value = -value
	}
	c.SendPacket(fmt.Sprintf("F4440C000801%s%s%s00000000",
		statusType, sign, packet.WriteUint32LE(value)))
}

// SendSkillPointToClient — port từ C# Client.SendSkillPointtoClient
func (c *Client) SendSkillPointToClient(count int) {
	c.SendPacket(fmt.Sprintf("F4440C0008012501%s00000000", packet.WriteUint32LE(count)))
}

// SendExplorationData — port từ C# Client.method_0
func (c *Client) SendExplorationData(point int) {
	c.SendPacket(fmt.Sprintf("F44412002304%s000000000000000000000000", packet.WriteUint32LE(point)))
}

// UpdateStatusWhenUseItem — port từ C# Client.UpdateStatusWhenUseItem() (Client.cs:4597-5316)
// Tính toán bonus Int2/Atk2/Def2/Hpx2/Spx2/Agi2 từ 6 slot Trangbi
func (c *Client) UpdateStatusWhenUseItem() {
	db := database.ConnAccount
	if db == nil {
		return
	}

	// Đọc full data 6 slot Trangbi
	equips := make([]types.HomdoInfo, 7) // index 1-6
	for slot := 1; slot <= 6; slot++ {
		info, err := database.TrangbiGetDataItemFull(db, slot)
		if err != nil {
			continue
		}
		equips[slot] = info
	}

	// Gom các chỉ số Int1..Agi2 từ 6 slot
	// Mỗi slot có: Int1, Atk1, Def1, Hpx1, Spx1, Agi1
	//               Int2, Atk2, Def2, Hpx2, Spx2, Agi2
	type slotStats struct {
		Int1, Atk1, Def1, Hpx1, Spx1, Agi1 int
		Int2, Atk2, Def2, Hpx2, Spx2, Agi2 int
	}
	var stats [7]slotStats // index 1-6
	for slot := 1; slot <= 6; slot++ {
		e := equips[slot]
		stats[slot] = slotStats{
			Int1: e.Int1, Atk1: e.Atk1, Def1: e.Def1,
			Hpx1: e.Hpx1, Spx1: e.Spx1, Agi1: e.Agi1,
			Int2: e.Int2, Atk2: e.Atk2, Def2: e.Def2,
			Hpx2: e.Hpx2, Spx2: e.Spx2, Agi2: e.Agi2,
		}
	}

	// Áp dụng bonus Thuoctinh và Long cho từng slot
	// Qui tắc: nếu item.Thuoctinh == player.Thuoctinh || item.Thuoctinh == 5
	//   thì cộng GiatriThuoctinh vào các chỉ số > 0
	// Nếu item.Long == player.Thuoctinh || item.Long == 5
	//   thì cộng GiatriLong vào các chỉ số > 0
	for slot := 1; slot <= 6; slot++ {
		e := equips[slot]
		if e.ID <= 0 {
			continue
		}
		s := &stats[slot]

		// Thuoctinh bonus
		if e.Thuoctinh == c.MyThuoctinh || e.Thuoctinh == 5 {
			if s.Int1 > 0 {
				s.Int1 += e.GiatriThuoctinh
			}
			if s.Int2 > 0 {
				s.Int2 += e.GiatriThuoctinh
			}
			if s.Atk1 > 0 {
				s.Atk1 += e.GiatriThuoctinh
			}
			if s.Atk2 > 0 {
				s.Atk2 += e.GiatriThuoctinh
			}
			if s.Def1 > 0 {
				s.Def1 += e.GiatriThuoctinh
			}
			if s.Def2 > 0 {
				s.Def2 += e.GiatriThuoctinh
			}
			if s.Hpx1 > 0 {
				s.Hpx1 += e.GiatriThuoctinh
			}
			if s.Hpx2 > 0 {
				s.Hpx2 += e.GiatriThuoctinh
			}
			if s.Spx1 > 0 {
				s.Spx1 += e.GiatriThuoctinh
			}
			if s.Spx2 > 0 {
				s.Spx2 += e.GiatriThuoctinh
			}
			if s.Agi1 > 0 {
				s.Agi1 += e.GiatriThuoctinh
			}
			if s.Agi2 > 0 {
				s.Agi2 += e.GiatriThuoctinh
			}
		}

		// Long bonus
		if e.Long == c.MyThuoctinh || e.Long == 5 {
			if s.Int1 > 0 {
				s.Int1 += e.GiatriLong
			}
			if s.Int2 > 0 {
				s.Int2 += e.GiatriLong
			}
			if s.Atk1 > 0 {
				s.Atk1 += e.GiatriLong
			}
			if s.Atk2 > 0 {
				s.Atk2 += e.GiatriLong
			}
			if s.Def1 > 0 {
				s.Def1 += e.GiatriLong
			}
			if s.Def2 > 0 {
				s.Def2 += e.GiatriLong
			}
			if s.Hpx1 > 0 {
				s.Hpx1 += e.GiatriLong
			}
			if s.Hpx2 > 0 {
				s.Hpx2 += e.GiatriLong
			}
			if s.Spx1 > 0 {
				s.Spx1 += e.GiatriLong
			}
			if s.Spx2 > 0 {
				s.Spx2 += e.GiatriLong
			}
			if s.Agi1 > 0 {
				s.Agi1 += e.GiatriLong
			}
			if s.Agi2 > 0 {
				s.Agi2 += e.GiatriLong
			}
		}
	}

	// Tổng hợp all 6 slot (C# cộng dồn tất cả chỉ số từ slot 1..6)
	totalInt2 := 0
	totalAtk2 := 0
	totalDef2 := 0
	totalHpx2 := 0
	totalSpx2 := 0
	totalAgi2 := 0

	for slot := 1; slot <= 6; slot++ {
		s := stats[slot]
		totalInt2 += s.Int1 + s.Int2
		totalAtk2 += s.Atk1 + s.Atk2
		totalDef2 += s.Def1 + s.Def2
		totalHpx2 += s.Hpx1 + s.Hpx2
		totalSpx2 += s.Spx1 + s.Spx2
		totalAgi2 += s.Agi1 + s.Agi2
	}

	// Ghi vào DB
	database.PlayerUpdateDataID(db, c.MyID, types.TypePlayerInt2, totalInt2)
	database.PlayerUpdateDataID(db, c.MyID, types.TypePlayerAtk2, totalAtk2)
	database.PlayerUpdateDataID(db, c.MyID, types.TypePlayerDef2, totalDef2)
	database.PlayerUpdateDataID(db, c.MyID, types.TypePlayerHpx2, totalHpx2)
	database.PlayerUpdateDataID(db, c.MyID, types.TypePlayerSpx2, totalSpx2)
	database.PlayerUpdateDataID(db, c.MyID, types.TypePlayerAgi2, totalAgi2)

	// Update in-memory
	c.MyInt2 = totalInt2
	c.MyAtk2 = totalAtk2
	c.MyDef2 = totalDef2
	c.MyHpx2 = totalHpx2
	c.MySpx2 = totalSpx2
	c.MyAgi2 = totalAgi2

	// Tính lại HpMax/SpMax từ công thức (C# lines 5303-5314)
	newHpMax := CongThucHP(c.MyReborn, c.MyJob, c.MyLv, c.MyHpx) + c.MyHpx2
	if c.MyHp > newHpMax {
		database.PlayerUpdateDataID(db, c.MyID, types.TypePlayerHp, newHpMax)
		c.MyHp = newHpMax
	}
	database.PlayerUpdateDataID(db, c.MyID, types.TypePlayerHpmax, newHpMax)
	c.MyHpMax = newHpMax

	newSpMax := CongThucSP(c.MyReborn, c.MyJob, c.MyLv, c.MySpx) + c.MySpx2
	if c.MySp > newSpMax {
		database.PlayerUpdateDataID(db, c.MyID, types.TypePlayerSp, newSpMax)
		c.MySp = newSpMax
	}
	database.PlayerUpdateDataID(db, c.MyID, types.TypePlayerSpmax, newSpMax)
	c.MySpMax = newSpMax
}

// UpdateStatusPetWhenUseItemLogin — port từ C# Data.UpdateStatusPetWhenUseItemLogin (Data.cs:947+)
// Cập nhật chỉ số pet dựa trên bonus từ trang bị
func (c *Client) UpdateStatusPetWhenUseItemLogin() {
	db := database.ConnAccount
	if db == nil {
		return
	}

	for stt := 1; stt <= 4; stt++ {
		petID, err := database.PetGetData(db, stt, types.TypePetID)
		if err != nil || petID <= 0 {
			continue
		}

		petName, _ := database.PetGetDataName(db, stt, types.TypePetName)
		petQuest, _ := database.PetGetData(db, stt, types.TypePetQuest)

		// Update ListPet
		c.ListPet[stt] = types.MyPet{
			ID:    petID,
			Name:  petName,
			Quest: petQuest,
		}

		// Đọc Trangbi của pet: slot = stt*10 + 1..6
		// Tạm thời bỏ qua pet equipment bonus — cần port sau
		// (C# nguyên bản rất dài, code gần như copy-paste từ UpdateStatusWhenUseItem)
	}
}

// Logined — port từ C# Client.Logined() + Logined1() (Client.cs:3941-4357)
func (c *Client) Logined() {
	db := database.ConnAccount
	if db == nil {
		return
	}

	c.server.clientsMu.Lock()
	// Only kick old client if it's a DIFFERENT connection (not self)
	oldClient := c.server.clients[c.MyID]
	if oldClient != nil && oldClient != c {
		oldClient.Disconnect()
	}
	// Re-register under the real player ID
	c.server.clients[c.MyID] = c
	delete(c.server.clients, c.id)
	c.id = c.MyID
	c.server.clientsMu.Unlock()

	p, err := database.PlayerLoadByID(db, c.MyID)
	if err != nil {
		log.Printf("client %d: no player data, asking to create", c.id)
		c.SendPacket("F4440300010300")
		return
	}

	c.MyName = p.Name
	c.MyLv = p.Lv
	c.MyHp = p.Hp
	c.MyHpMax = p.HpMax
	c.MySp = p.Sp
	c.MySpMax = p.SpMax
	c.MyPoint = p.Point
	c.MySkillPoint = p.SkillPoint
	c.MyInt = p.Int
	c.MyAtk = p.Atk
	c.MyDef = p.Def
	c.MyHpx = p.Hpx
	c.MySpx = p.Spx
	c.MyAgi = p.Agi
	c.MyInt2 = p.Int2
	c.MyAtk2 = p.Atk2
	c.MyDef2 = p.Def2
	c.MyHpx2 = p.Hpx2
	c.MySpx2 = p.Spx2
	c.MyAgi2 = p.Agi2
	c.MyTExp = p.TExp
	c.MyMapID = p.MapId
	c.MyMapX = p.MapX
	c.MyMapY = p.MapY
	c.MyReborn = p.Reborn
	c.MyJob = p.Job
	c.MySex = p.Sex
	c.MyHair = p.Hair
	c.MyThuoctinh = p.Thuoctinh
	c.MyGhost = p.Ghost
	c.MyGod = p.God
	c.MyColor = p.Color
	c.MyGold = p.Gold
	c.MyTiengtam = p.Tiengtam
	c.MyGocnhin = p.Gocnhin
	c.MySttPetXuatChien = p.SttPetXuatChien
	c.MyPk = p.Pk
	c.MyThamChien = p.ThamChien

	log.Printf("client %d: Logined as %s (Lv.%d, Map %d)", c.id, c.MyName, c.MyLv, c.MyMapID)

	// ===== BƯỚC 1: Send basic status (giống C#) =====
	c.SendPlayerUpdateStatus(types.TypeStatusHpx, c.MyHpx)
	c.SendPlayerUpdateStatus(types.TypeStatusSpx, c.MySpx)
	c.SendPlayerUpdateStatus(types.TypeStatusAtk, c.MyAtk)
	c.SendPlayerUpdateStatus(types.TypeStatusDef, c.MyDef)
	c.SendPlayerUpdateStatus(types.TypeStatusInt, c.MyInt)
	c.SendPlayerUpdateStatus(types.TypeStatusAgi, c.MyAgi)
	c.SendPlayerUpdateStatus(types.TypeStatusHp, c.MyHp)
	c.SendPlayerUpdateStatus(types.TypeStatusSp, c.MySp)

	// ===== BƯỚC 2: Load equipment 6 slots (giống C# Logined1) =====
	equipIDs := [6]int{}
	var equipText, equipDetail string
	for slot := 1; slot <= 6; slot++ {
		info, err := database.TrangbiGetDataItemFull(db, slot)
		if err != nil || info.ID <= 0 {
			continue
		}
		equipIDs[slot-1] = info.ID
		equipText += packet.WriteUint16LE(info.ID)
		equipDetail += packet.WriteUint16LE(info.ID) +
			fmt.Sprintf("%02X", info.Doben) +
			fmt.Sprintf("%02X", info.Long) +
			fmt.Sprintf("%02X", info.GiatriLong+100) +
			fmt.Sprintf("%02X", info.Khang) +
			packet.WriteUint32LE(info.TExp)
	}

	// ===== BƯỚC 3: UpdateStatusWhenUseItem (C# calls this BEFORE sending packets) =====
	c.UpdateStatusWhenUseItem()

	c.SendPacket("F44402001408F4440300142100")

	// ===== BƯỚC 4: Packet F444 03 — player appearance =====
	equipCount := 0
	for _, id := range equipIDs {
		if id > 0 {
			equipCount++
		}
	}
	p03 := packet.BuildPlayerAppearanceSelf(
		c.MyID, c.MySex, c.MyGhost, c.MyGod, c.MyMapID,
		c.MyMapX, c.MyMapY, c.MyGocnhin,
		c.MyHair, c.MyColor, equipCount, equipText,
		c.MyReborn, c.MyJob, c.MyName)
	c.SendPacket(p03)

	// ===== BƯỚC 5: Packet F444 0503 — full stats + skills (một lần duy nhất) =====
	skillListHex := c.getSkillList()
	p0503 := "F444" + packet.WriteUint16LE(len(skillListHex)/2+113) + "0503" +
		fmt.Sprintf("%02X", c.MyThuoctinh) +
		packet.WriteUint16LE(c.MyHp) +
		packet.WriteUint16LE(c.MySp) +
		packet.WriteUint16LE(c.MyInt) +
		packet.WriteUint16LE(c.MyAtk) +
		packet.WriteUint16LE(c.MyDef) +
		packet.WriteUint16LE(c.MyAgi) +
		packet.WriteUint16LE(c.MyHpx) +
		packet.WriteUint16LE(c.MySpx) +
		fmt.Sprintf("%02X", c.MyLv) +
		packet.WriteUint32LE(c.MyTExp) +
		packet.WriteUint16LE(c.MySkillPoint) +
		packet.WriteUint16LE(c.MyPoint) +
		packet.WriteUint32LE(c.MyTiengtam) +
		packet.WriteUint16LE(c.MyHpMax) +
		packet.WriteUint16LE(c.MySpMax) +
		packet.WriteUint32LE(c.MyAtk2) +
		packet.WriteUint32LE(c.MyDef2) +
		packet.WriteUint32LE(c.MyInt2) +
		packet.WriteUint32LE(c.MyAgi2) +
		packet.WriteUint32LE(c.MyHpx2) +
		packet.WriteUint32LE(c.MySpx2) +
		"F401F401F401F401F40100000000000000000000000000000000000000000000000000000000000000000000000000000000000000" +
		skillListHex
	c.SendPacket(p0503)

	// ===== BƯỚC 6: Broadcast online & send players in map =====
	c.server.ServerSendPlayerOnline(c)
	c.server.SendPlayersOnline(c)

	// ===== BƯỚC 7: Pet data & inventory =====
	c.UpdateStatusPetWhenUseItemLogin()
	c.sendPetData()
	c.sendInventory()

	// ===== BƯỚC 8: Gold =====
	c.SendPacket(fmt.Sprintf("F4440A001A04%s00000000", packet.WriteUint32LE(c.MyGold)))

	// ===== BƯỚC 9: Server info =====
	serverName := "TS Online"
	c.SendPacket(fmt.Sprintf("F444%s2709%sC4000000%02X%s",
		packet.WriteUint16LE(len(serverName)+11),
		packet.WriteUint32LE(c.MyID),
		len(serverName),
		packet.StringToHexUTF16(serverName),
	))

	c.SendPacket("F44402000504F44402000F0A")
	c.SendPacket("F4441000020B00000000323031322F30382F3136")

	// ===== BƯỚC 10: Facebook URL + Welcome message (C# lines 4320-4322) =====
	facebookURL := "https://tsonline.com"
	c.SendPacket(fmt.Sprintf("F444%s020B00000000%s",
		packet.WriteUint16LE(len(facebookURL)+6),
		packet.StringToHexUTF16(facebookURL)))
	welcomeMsg := "Enjoy your Time!"
	c.SendPacket(fmt.Sprintf("F444%s020B00000000%s",
		packet.WriteUint16LE(len(welcomeMsg)+6),
		packet.StringToHexUTF16(welcomeMsg)))

	// ===== BƯỚC 11: Pk/ThamChien =====
	c.SendPacket(fmt.Sprintf("F44404002102%02X%02X", c.MyPk, c.MyThamChien))

	// ===== BƯỚC 12: Pet xuat chien =====
	if c.MySttPetXuatChien > 0 && c.MySttPetXuatChien <= 4 {
		petID, _ := database.PetGetData(db, c.MySttPetXuatChien, types.TypePetID)
		if petID > 0 {
			c.SendPacket(fmt.Sprintf("F44406001301%s", packet.WriteUint32LE(petID)))
		}
	}

	// ===== BƯỚC 13: Exploration data (C# method_0 with 9999999) =====
	c.SendExplorationData(9999999)

	// ===== BƯỚC 14: Skill hotkeys =====
	c.sendSkillSave()

	// ===== BƯỚC 15: HP/Pet null check (C# lines 4342-4355) =====
	if c.MyHp <= 0 {
		database.PlayerUpdateDataID(db, c.MyID, types.TypePlayerHp, 1)
		c.MyHp = 1
	}
	for stt := 1; stt <= 4; stt++ {
		petID, _ := database.PetGetData(db, stt, types.TypePetID)
		if petID > 0 {
			petHp, _ := database.PetGetData(db, stt, types.TypePetHp)
			if petHp <= 0 {
				database.PetUpdateData(db, c.MyID, stt, types.TypePetHp, 1)
			}
		}
	}

	// ===== BƯỚC 16: Set Logined flag =====
	c.MyLogined = 1

	log.Printf("client %d: login sequence complete", c.id)
}

func (c *Client) getSkillList() string {
	db := database.ConnAccount
	if db == nil {
		return ""
	}
	skills, err := database.SkillGetAll(db)
	if err != nil {
		return ""
	}
	var result string
	for _, s := range skills {
		result += packet.WriteUint16LE(s.Id) + fmt.Sprintf("%02X", s.Lv)
	}
	return result
}

// sendSkillList sends the full F4440503 packet (stats + skill list).
// Used by /setlevel to refresh client level in UI.
func (c *Client) sendSkillList() {
	skillListHex := c.getSkillList()
	p0503 := "F444" + packet.WriteUint16LE(len(skillListHex)/2+113) + "0503" +
		fmt.Sprintf("%02X", c.MyThuoctinh) +
		packet.WriteUint16LE(c.MyHp) +
		packet.WriteUint16LE(c.MySp) +
		packet.WriteUint16LE(c.MyInt) +
		packet.WriteUint16LE(c.MyAtk) +
		packet.WriteUint16LE(c.MyDef) +
		packet.WriteUint16LE(c.MyAgi) +
		packet.WriteUint16LE(c.MyHpx) +
		packet.WriteUint16LE(c.MySpx) +
		fmt.Sprintf("%02X", c.MyLv) +
		packet.WriteUint32LE(c.MyTExp) +
		packet.WriteUint16LE(c.MySkillPoint) +
		packet.WriteUint16LE(c.MyPoint) +
		packet.WriteUint32LE(c.MyTiengtam) +
		packet.WriteUint16LE(c.MyHpMax) +
		packet.WriteUint16LE(c.MySpMax) +
		packet.WriteUint32LE(c.MyAtk2) +
		packet.WriteUint32LE(c.MyDef2) +
		packet.WriteUint32LE(c.MyInt2) +
		packet.WriteUint32LE(c.MyAgi2) +
		packet.WriteUint32LE(c.MyHpx2) +
		packet.WriteUint32LE(c.MySpx2) +
		"F401F401F401F401F40100000000000000000000000000000000000000000000000000000000000000000000000000000000000000" +
		skillListHex
	c.SendPacket(p0503)
}

// sendSkillListUpdate sends a skill list update packet (F444 16 0504)
// to refresh the client skill UI without resetting all stats.
func (c *Client) sendSkillListUpdate() {
	skillListHex := c.getSkillList()
	pkt := "F444" + packet.WriteUint16LE(len(skillListHex)/2+2) + "0504" + skillListHex
	c.SendPacket(pkt)
}

func (c *Client) sendPetData() {
	log.Printf("client %d: sendPetData (stub)", c.id)
	// TODO: port Data.SendStatusAllPet + SendStatusPet
}

func (c *Client) sendInventory() {
	db := database.ConnAccount
	if db == nil {
		return
	}
	homdoItems, err := database.HomdoGetAll(db)
	if err == nil && len(homdoItems) > 0 {
		text := ""
		for _, item := range homdoItems {
			text += fmt.Sprintf("%02X", item.Slot) +
				packet.WriteUint16LE(item.Id) +
				fmt.Sprintf("%02X", item.Count) +
				fmt.Sprintf("%02X", item.Doben) +
				fmt.Sprintf("%02X", item.Long) +
				fmt.Sprintf("%02X", item.GiatriLong+100) +
				fmt.Sprintf("%02X", item.Khang) +
				packet.WriteUint32LE(item.TExp)
		}
		c.SendPacket(fmt.Sprintf("F444%s1705%s",
			packet.WriteUint16LE(len(text)/2+2), text))
	}
	tuideoItems, err := database.TuideoGetAll(db)
	if err == nil && len(tuideoItems) > 0 {
		text := ""
		for _, item := range tuideoItems {
			text += fmt.Sprintf("%02X", item.Slot) +
				packet.WriteUint16LE(item.Id) +
				fmt.Sprintf("%02X", item.Count) +
				fmt.Sprintf("%02X", item.Doben) +
				fmt.Sprintf("%02X", item.Long) +
				fmt.Sprintf("%02X", item.GiatriLong+100) +
				fmt.Sprintf("%02X", item.Khang) +
				packet.WriteUint32LE(item.TExp)
		}
		c.SendPacket(fmt.Sprintf("F444%s172F%s",
			packet.WriteUint16LE(len(text)/2+2), text))
	}
	luulangItems, err := database.LuulangGetAll(db)
	if err == nil && len(luulangItems) > 0 {
		text := ""
		for _, item := range luulangItems {
			text += fmt.Sprintf("%02X", item.Slot) +
				packet.WriteUint16LE(item.Id) +
				fmt.Sprintf("%02X", item.Count) +
				fmt.Sprintf("%02X", item.Doben) +
				fmt.Sprintf("%02X", item.Long) +
				fmt.Sprintf("%02X", item.GiatriLong+100) +
				fmt.Sprintf("%02X", item.Khang) +
				packet.WriteUint32LE(item.TExp)
		}
		c.SendPacket(fmt.Sprintf("F444%s1766%s",
			packet.WriteUint16LE(len(text)/2+2), text))
	}
	equipDetail := ""
	for slot := 1; slot <= 6; slot++ {
		info, err := database.TrangbiGetDataItemFull(db, slot)
		if err != nil || info.ID <= 0 {
			continue
		}
		equipDetail += packet.WriteUint16LE(info.ID) +
			fmt.Sprintf("%02X", info.Doben) +
			fmt.Sprintf("%02X", info.Long) +
			fmt.Sprintf("%02X", info.GiatriLong+100) +
			fmt.Sprintf("%02X", info.Khang) +
			packet.WriteUint32LE(info.TExp)
	}
	if len(equipDetail) > 0 {
		c.SendPacket(fmt.Sprintf("F444%s170B%s",
			packet.WriteUint16LE(len(equipDetail)/2+2), equipDetail))
	}
}

func (c *Client) sendSkillSave() {
	db := database.ConnAccount
	if db == nil {
		return
	}
	saves, err := database.SkillSaveGetAll(db)
	if err != nil || len(saves) == 0 {
		return
	}
	text := ""
	for _, s := range saves {
		if s.IdSkill > 0 {
			text += fmt.Sprintf("02%s%02X", packet.WriteUint16LE(s.IdSkill), s.Id)
		}
	}
	if len(text) > 0 {
		c.SendPacket(fmt.Sprintf("F444%s2801%s",
			packet.WriteUint16LE(len(text)/2+2), text))
	}
}

// WarpPlayer teleports this client to mapID at (x, y).
// Reuses the same warp sequence as handleOp14Warp (warping via NPC warp points).
func (c *Client) WarpPlayer(dstMapID, dstX, dstY int) {
	gocnhin := c.MyGocnhin
	log.Printf("client %d: WarpPlayer to map %d (%d, %d)", c.id, dstMapID, dstX, dstY)

	// Step 1: Send warp begin
	c.SendPacket("F44402001407")

	// Step 2: Broadcast leaving to players on source map
	c.server.ServerSend_PlayerGotoMap(c, c.MyMapID, c.MyMapX, c.MyMapY, gocnhin)

	// Step 3: Update database
	db := database.ConnAccount
	if db != nil {
		database.PlayerUpdateDataID(db, c.MyID, types.TypePlayerMapId, dstMapID)
		database.PlayerUpdateDataID(db, c.MyID, types.TypePlayerMapX, dstX)
		database.PlayerUpdateDataID(db, c.MyID, types.TypePlayerMapY, dstY)
	}

	// Step 4: Update in-memory state
	c.MyMapID = dstMapID
	c.MyMapX = dstX
	c.MyMapY = dstY

	// Step 5: Broadcast arrival to players on new map
	c.server.ServerSend_PlayerGotoMap(c, dstMapID, dstX, dstY, gocnhin)

	// Step 6: Send warp finish (client unblocks)
	c.server.SendWarpFinish(c, dstMapID, dstX, dstY, gocnhin)

	// Step 7: Send players on new map
	c.server.SendPlayerOnMap(c)

	log.Printf("client %d: WarpPlayer complete to map %d (%d, %d)", c.id, dstMapID, dstX, dstY)
}

func toUpper(s string) string {
	if len(s) > 0 && s[0] >= 'A' && s[0] <= 'Z' {
		return s
	}
	b := []byte(s)
	for i := 0; i < len(b); i++ {
		if b[i] >= 'a' && b[i] <= 'z' {
			b[i] -= 32
		}
	}
	return string(b)
}
