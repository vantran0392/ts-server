package server

import (
	"fmt"
	"log"
	"strings"

	"tsonline-server/internal/database"
	"tsonline-server/internal/packet"
	"tsonline-server/internal/types"
)

type PacketHandler func(client *Client, opcode byte, data []byte)

var opcodeHandlers map[byte]PacketHandler

func init() {
	opcodeHandlers = map[byte]PacketHandler{
		0x00: handleOp00, // Login ping
		0x01: handleOp01, // Login (Rec Login)
		0x02: handleOp02, // Chat
		0x03: handleOp03, // Already Login
		0x06: handleOp06, // Walk / Sleep
		0x08: handleOp08, // Update Status
		0x09: handleOp09, // Create Character
		0x0A: handleOp0A, // Keep-Alive
		0x0B: handleOp0B, // Battle
		0x0C: handleOp0C, // Friend/Party
		0x0D: handleOp0D, // Team
		0x0F: handleOp0F, // Pet
		0x13: handleOp13, // Change Pet in War
		0x14: handleOp14, // Talk / Use Item
		0x17: handleOp17, // Item Manage
		0x1C: handleOp1C, // Skill Manage
		0x1D: handleOp1D, // Banking
		0x1E: handleOp1E,
		0x20: handleOp20,
		0x21: handleOp21, // Setting Fighting
		0x22: handleOp22, // Money on Character
		0x23: handleOp23, // ChangePass/DeletedChar
		0x25: handleOp25, // Client IP report
		0x28: handleOp28, // Set Skill Hot Key
		0x32: handleOp32, // While Battle
		0x42: handleOp42, // Shop
		0x48: handleOp48, // Client Ready/Unlock
	}
}

func endTalk(client *Client) {
	// F44402000504 = unlock character movement (cần gửi TRƯỚC khi đóng dialog)
	// F44402001408 = close dialog window
	client.SendPacket("F44402000504")
	client.SendPacket("F44402001408")
}

// ─── Keep-Alive (0x0A) ────────────────────────────────────────

func handleOp0A(client *Client, opcode byte, data []byte) {
	// C# silent drop
}

// ─── Client IP Report (0x25) ─────────────────────────────────

func handleOp25(client *Client, opcode byte, data []byte) {
	// C# silent drop
}

// ─── Client Ready/Unlock (0x48) ──────────────────────────────

// Client sends this after loading map assets to request movement unlock.
// Data format: "4805" where 48=opcode, 05=subCmd
// Reply with EndTalk to confirm
func handleOp48(client *Client, opcode byte, data []byte) {
	log.Printf("client %d: Client Ready (0x48), replying EndTalk to unlock movement", client.id)
	endTalk(client)
}

// ─── Login ping (0x00) ───────────────────────────────────────

func handleOp00(client *Client, opcode byte, data []byte) {
	log.Printf("client %d: Login ping", client.id)
	client.SendPacket("F4440300010901")
}

// ─── Login Auth (0x01) ───────────────────────────────────────

func handleOp01(client *Client, opcode byte, data []byte) {
	if len(data) < 14 {
		log.Printf("client %d: login packet too short (%d bytes)", client.id, len(data))
		return
	}

	accountID := int(packet.ReadUint32LE(data[2:6]))
	if accountID <= 0 {
		log.Printf("client %d: invalid account ID: %d", client.id, accountID)
		return
	}

	var prefix [2]byte
	if len(data) > 6 {
		prefix[0] = data[6]
	}
	if len(data) > 7 {
		prefix[1] = data[7]
	}
	prefixStr := string(prefix[:])
	if strings.ToLower(prefixStr) != strings.ToLower(client.server.IDPrefix) {
		log.Printf("client %d: wrong server prefix: %s (expected %s)", client.id, prefixStr, client.server.IDPrefix)
		client.Disconnect()
		return
	}

	passLen := len(data) - 10
	if passLen <= 0 {
		log.Printf("client %d: empty password", client.id)
		return
	}
	password := string(data[10:])
	password = strings.TrimRight(password, "\x00")

	db := database.ConnAccount
	if db == nil {
		log.Printf("client %d: no database connection", client.id)
		client.SendPacket("F44402000106")
		return
	}

	exists, err := database.MemberGetIDExists(db, accountID)
	if err != nil {
		log.Printf("client %d: db error checking account: %v", client.id, err)
		return
	}
	if !exists {
		log.Printf("client %d: account %d does not exist", client.id, accountID)
		client.Disconnect()
		return
	}

	storedPass, err := database.MemberGetData(db, accountID, types.TypeAccountPass1)
	if err != nil {
		log.Printf("client %d: db error reading password: %v", client.id, err)
		return
	}
	if strings.TrimSpace(storedPass) != strings.TrimSpace(password) {
		log.Printf("client %d: wrong password for account %d", client.id, accountID)
		client.SendPacket("F44402000106")
		return
	}

	client.server.clientsMu.RLock()
	existing := client.server.clients[accountID]
	client.server.clientsMu.RUnlock()
	if existing != nil && existing != client {
		log.Printf("client %d: account %d already logged in elsewhere, kicking old", client.id, accountID)
		existing.Disconnect()
	}

	client.MyID = accountID
	log.Printf("client %d: login OK for account %d, checking player data...", client.id, accountID)

	playerExists, err := database.PlayerGetIDExists(db, accountID)
	if err != nil {
		log.Printf("client %d: db error checking player: %v", client.id, err)
		return
	}

	if playerExists {
		client.Logined()
	} else {
		log.Printf("client %d: no player data for account %d", client.id, accountID)
		client.SendPacket("F4440300010300")
	}
}

// ─── Already Login Confirm (0x03) ────────────────────────────

func handleOp03(client *Client, opcode byte, data []byte) {
	if len(data) < 2 {
		return
	}
	subCmd := data[1]
	if subCmd == 0x01 {
		log.Printf("client %d: Already Login confirmed (0x03/0x01)", client.id)
		if client.MyID > 0 && client.MyLogined == 0 {
			client.Logined()
		} else {
			log.Printf("client %d: Already Login skipped (already logined)", client.id)
		}
	}
}

// ─── Chat (0x02) ─────────────────────────────────────────────

func handleOp02(client *Client, opcode byte, data []byte) {
	if len(data) < 2 {
		return
	}
	subCmd := data[1]
	switch subCmd {
	case 2:
		handleChatCommand(client, data)
	case 3:
		handleWhisper(client, data)
	case 5:
		handlePartyChat(client, data)
	default:
		log.Printf("client %d: chat subCmd=%d", client.id, subCmd)
	}
}

func handleChatCommand(client *Client, data []byte) {
	if len(data) < 3 {
		return
	}
	text := strings.ToLower(string(data[2:]))
	text = strings.TrimRight(text, "\x00")
	if len(text) > 60 {
		text = text[:60]
	}
	log.Printf("client %d: chat: %s", client.id, text)

	if strings.HasPrefix(text, "/additem") {
		itemStr := strings.TrimSpace(text[8:])
		itemID := 0
		count := 1
		if idx := strings.Index(itemStr, ","); idx >= 0 {
			fmt.Sscanf(itemStr[:idx], "%d", &itemID)
			fmt.Sscanf(itemStr[idx+1:], "%d", &count)
		} else {
			fmt.Sscanf(itemStr, "%d", &itemID)
		}
		if itemID > 0 && count > 0 {
			if count > 50 {
				count = 50
			}
			log.Printf("client %d: /additem %d x%d (stub)", client.id, itemID, count)
		}
		return
	}
	if strings.HasPrefix(text, "/addpet") {
		petID := 0
		fmt.Sscanf(text[7:], "%d", &petID)
		if petID > 0 {
			log.Printf("client %d: /addpet %d (stub)", client.id, petID)
		}
		return
	}
	if strings.HasPrefix(text, "///sleep") {
		client.Sleep()
		return
	}
	if strings.HasPrefix(text, "///addskpoint") {
		ipt := 0
		fmt.Sscanf(text[12:], "%d", &ipt)
		log.Printf("client %d: ///addskpoint %d", client.id, ipt)
		db := database.ConnAccount
		if db != nil {
			database.PlayerUpdateDataID(db, client.MyID, types.TypePlayerSkillPoint, ipt)
		}
		client.SendSkillPointToClient(ipt)
		return
	}
	if strings.HasPrefix(text, "/addpoints") {
		val := 100 // default
		fmt.Sscanf(text[10:], "%d", &val)
		if val <= 0 || val > 50000 {
			val = 100
		}
		log.Printf("client %d: /addpoints +%d status +%d skill", client.id, val, val)
		db := database.ConnAccount
		if db != nil {
			// Cộng dồn status point
			database.PlayerUpdateDataID(db, client.MyID, types.TypePlayerPoint, client.MyPoint+val)
			client.MyPoint += val
			client.SendPlayerUpdateStatus(types.TypeStatusPoint, client.MyPoint)

			// Cộng dồn skill point
			database.PlayerUpdateDataID(db, client.MyID, types.TypePlayerSkillPoint, client.MySkillPoint+val)
			client.MySkillPoint += val
			client.SendSkillPointToClient(client.MySkillPoint)
		}
		return
	}
	if strings.HasPrefix(text, "/heal") {
		log.Printf("client %d: /heal", client.id)
		db := database.ConnAccount
		if db == nil {
			return
		}
		// Tính HP/SP max dựa trên level và stat hiện tại
		newHpMax := CongThucHP(client.MyReborn, client.MyJob, client.MyLv, client.MyHpx) + client.MyHpx2
		newSpMax := CongThucSP(client.MyReborn, client.MyJob, client.MyLv, client.MySpx) + client.MySpx2
		client.MyHpMax = newHpMax
		client.MySpMax = newSpMax
		client.MyHp = newHpMax
		client.MySp = newSpMax
		database.PlayerUpdateDataID(db, client.MyID, types.TypePlayerHpmax, newHpMax)
		database.PlayerUpdateDataID(db, client.MyID, types.TypePlayerSpmax, newSpMax)
		database.PlayerUpdateDataID(db, client.MyID, types.TypePlayerHp, newHpMax)
		database.PlayerUpdateDataID(db, client.MyID, types.TypePlayerSp, newSpMax)
		client.SendPlayerUpdateStatus(types.TypeStatusHp, client.MyHp)
		client.SendPlayerUpdateStatus(types.TypeStatusHp, client.MyHpMax)
		client.SendPlayerUpdateStatus(types.TypeStatusSp, client.MySp)
		client.SendPlayerUpdateStatus(types.TypeStatusSp, client.MySpMax)
		return
	}
	if strings.HasPrefix(text, "/setlevel") {
		newLv := 150
		fmt.Sscanf(text[9:], "%d", &newLv)
		if newLv < 1 || newLv > 500 {
			newLv = 150
		}
		log.Printf("client %d: /setlevel %d", client.id, newLv)
		db := database.ConnAccount
		if db == nil {
			return
		}
		client.MyLv = newLv
		database.PlayerUpdateDataID(db, client.MyID, types.TypePlayerLv, newLv)
		// Tính lại HP/SP max theo level mới
		newHpMax := CongThucHP(client.MyReborn, client.MyJob, client.MyLv, client.MyHpx) + client.MyHpx2
		newSpMax := CongThucSP(client.MyReborn, client.MyJob, client.MyLv, client.MySpx) + client.MySpx2
		client.MyHpMax = newHpMax
		client.MySpMax = newSpMax
		if client.MyHp > newHpMax {
			client.MyHp = newHpMax
		}
		if client.MySp > newSpMax {
			client.MySp = newSpMax
		}
		database.PlayerUpdateDataID(db, client.MyID, types.TypePlayerHpmax, newHpMax)
		database.PlayerUpdateDataID(db, client.MyID, types.TypePlayerSpmax, newSpMax)
		database.PlayerUpdateDataID(db, client.MyID, types.TypePlayerHp, client.MyHp)
		database.PlayerUpdateDataID(db, client.MyID, types.TypePlayerSp, client.MySp)
		// Gửi lại packet 0503 để client cập nhật level & stats
		client.sendSkillList()
		return
	}
	if strings.HasPrefix(text, "/where") {
		msg := fmt.Sprintf("MapID:%d X:%d Y:%d", client.MyMapID, client.MyMapX, client.MyMapY)
		client.SendPacket(fmt.Sprintf("F444%s020B00000000%s",
			packet.WriteUint16LE(len(msg)+6),
			packet.StringToHexUTF16(msg)))
		return
	}
	if strings.HasPrefix(text, "/warp") {
		mapID := 0
		fmt.Sscanf(text[5:], "%d", &mapID)
		if mapID <= 0 {
			return
		}
		log.Printf("client %d: /warp to map %d", client.id, mapID)

		// Find a default spawn position: look for a warp targeting this map
		dstX, dstY := 500, 500
		for _, w := range database.DataWarps {
			if w.MapId2 == mapID {
				dstX = w.X
				dstY = w.Y
				break
			}
		}
		client.WarpPlayer(mapID, dstX, dstY)
		return
	}

	// Normal chat
	senderID := client.MyID
	chatlen := len(text)
	isGlobal := false
	db := database.ConnAccount
	if db != nil {
		equip6ID, _ := database.TrangbiGetDataItem(db, 6, "Id")
		if equip6ID == 23100 {
			isGlobal = true
		}
	}
	if isGlobal {
		client.server.SendToAllClient(senderID, fmt.Sprintf("F444%s0201%s%s",
			packet.WriteUint16LE(chatlen+7),
			packet.WriteUint32LE(senderID),
			packet.StringToHexUTF16(text)))
	} else {
		client.server.SendToAllClientMapid(senderID, fmt.Sprintf("F444%s0202%s%s",
			packet.WriteUint16LE(chatlen+7),
			packet.WriteUint32LE(senderID),
			packet.StringToHexUTF16(text)))
	}
}

func handleWhisper(client *Client, data []byte) {
	if len(data) < 10 {
		return
	}
	targetID := int(packet.ReadUint32LE(data[2:6]))
	text := string(data[10:])
	text = strings.TrimRight(text, "\x00")
	if len(text) > 60 {
		text = text[:60]
	}
	chatlen := len(text)
	whisperPkt := fmt.Sprintf("F444%s0203%s%s",
		packet.WriteUint16LE(chatlen+7),
		packet.WriteUint32LE(targetID),
		packet.StringToHexUTF16(text))
	client.server.SendToClient(targetID, whisperPkt)
	client.SendPacket(whisperPkt)
}

func handlePartyChat(client *Client, data []byte) {
	if len(data) < 6 {
		return
	}
	text := string(data[6:])
	text = strings.TrimRight(text, "\x00")
	if len(text) > 60 {
		text = text[:60]
	}
	chatlen := len(text)
	pkt := fmt.Sprintf("F444%s0205%s%s",
		packet.WriteUint16LE(chatlen+7),
		packet.WriteUint32LE(client.MyID),
		packet.StringToHexUTF16(text))
	members := []int{client.MyIdLeader, client.MyIdMem1, client.MyIdMem2, client.MyIdMem3, client.MyIdMem4}
	for _, m := range members {
		if m > 0 {
			client.server.SendToClient(m, pkt)
		}
	}
}

// ─── Walk (0x06) ─────────────────────────────────────────────

func handleOp06(client *Client, opcode byte, data []byte) {
	if len(data) < 2 {
		return
	}
	subCmd := data[1]
	if subCmd == 0x1F {
		client.Sleep()
		return
	}
	if subCmd != 1 {
		return
	}
	if len(data) < 7 {
		log.Printf("client %d: walk packet too short: %d bytes", client.id, len(data))
		return
	}
	if client.MyIdBattle > 0 {
		return
	}

	direction := int(data[2])
	x := int(packet.ReadUint16LE(data[3:5]))
	y := int(packet.ReadUint16LE(data[5:7]))

	log.Printf("client %d: Walk dir=%d x=%d y=%d", client.id, direction, x, y)

	if client.MyIdLeader > 0 && client.MyIdLeader != client.MyID {
		return
	}

	client.Walked(client.MyID, x, y, direction)

	if client.MyIdLeader == client.MyID && client.MyIdLeader > 0 {
		members := []int{client.MyIdMem1, client.MyIdMem2, client.MyIdMem3, client.MyIdMem4}
		for _, m := range members {
			if m > 0 {
				client.Walked(m, x, y, direction)
			}
		}
	}
}

func (c *Client) Walked(id, x, y, direction int) {
	db := database.ConnAccount
	if db != nil {
		database.PlayerUpdateDataID(db, id, types.TypePlayerGocnhin, direction)
		database.PlayerUpdateDataID(db, id, types.TypePlayerMapX, x)
		database.PlayerUpdateDataID(db, id, types.TypePlayerMapY, y)
	}
	if id == c.MyID {
		c.MyMapX = x
		c.MyMapY = y
		c.MyGocnhin = direction
	}
	walkPkt := fmt.Sprintf("F4440B000601%s%02X%s%s",
		packet.WriteUint32LE(id),
		direction,
		packet.WriteUint16LE(x),
		packet.WriteUint16LE(y),
	)
	c.server.SendToAllClientMapid(id, walkPkt)
}

func (c *Client) Sleep() {
	if c.MyIdBattle > 0 {
		return
	}
	c.SendPacket("F44402001F0A")
	if c.MyHp < c.MyHpMax {
		db := database.ConnAccount
		if db != nil {
			database.PlayerUpdateDataID(db, c.MyID, types.TypePlayerHp, c.MyHpMax)
		}
		c.MyHp = c.MyHpMax
	}
	if c.MySp < c.MySpMax {
		db := database.ConnAccount
		if db != nil {
			database.PlayerUpdateDataID(db, c.MyID, types.TypePlayerSp, c.MySpMax)
		}
		c.MySp = c.MySpMax
	}
	db := database.ConnAccount
	if db != nil {
		for stt := 1; stt <= 4; stt++ {
			petID, err := database.PetGetData(db, stt, "Id")
			if err != nil || petID <= 0 {
				continue
			}
			petHpMax, _ := database.PetGetData(db, stt, "Hpmax")
			petSpMax, _ := database.PetGetData(db, stt, "Spmax")
			database.PetUpdateData(db, c.MyID, stt, "Hp", petHpMax)
			database.PetUpdateData(db, c.MyID, stt, "Sp", petSpMax)
		}
	}
	c.SendPacket("F44403001F0100")
	if c.MyIdLeader == c.MyID && c.MyIdLeader > 0 {
		members := []int{c.MyIdMem1, c.MyIdMem2, c.MyIdMem3, c.MyIdMem4}
		for _, m := range members {
			if m > 0 {
				mc := c.server.GetClient(m)
				if mc != nil {
					mc.SendPacket("F44402001F0A")
					if mc.MyHp < mc.MyHpMax {
						database.PlayerUpdateDataID(db, m, types.TypePlayerHp, mc.MyHpMax)
						mc.MyHp = mc.MyHpMax
					}
					if mc.MySp < mc.MySpMax {
						database.PlayerUpdateDataID(db, m, types.TypePlayerSp, mc.MySpMax)
						mc.MySp = mc.MySpMax
					}
					for stt := 1; stt <= 4; stt++ {
						petID, err := database.PetGetData(db, stt, "Id")
						if err != nil || petID <= 0 {
							continue
						}
						petHpMax, _ := database.PetGetData(db, stt, "Hpmax")
						petSpMax, _ := database.PetGetData(db, stt, "Spmax")
						database.PetUpdateData(db, m, stt, "Hp", petHpMax)
						database.PetUpdateData(db, m, stt, "Sp", petSpMax)
					}
					mc.SendPacket("F44403001F0100")
				}
			}
		}
	}
}

// ─── Status Update (0x08) ────────────────────────────────────

func handleOp08(client *Client, opcode byte, data []byte) {
	if len(data) < 2 {
		return
	}
	subCmd := data[1]
	if subCmd != 1 {
		return
	}
	if client.MyIdBattle > 0 {
		return
	}
	if len(data) < 5 {
		return
	}
	statType := int(data[4])
	points := int(packet.ReadUint32LE(data[5:9]))
	if client.MyPoint <= 0 || client.MyPoint < points {
		return
	}
	db := database.ConnAccount
	if db == nil {
		return
	}
	switch statType {
	case 25: // HP
		if client.MyHpx < 50000 {
			newHP := CongThucHP(client.MyReborn, client.MyJob, client.MyLv, client.MyHpx+points) + client.MyHpx2
			client.MyHpx += points
			client.MyHpMax = newHP
			client.MyPoint -= points
			database.PlayerUpdateDataID(db, client.MyID, types.TypePlayerPoint, client.MyPoint)
			database.PlayerUpdateDataID(db, client.MyID, types.TypePlayerHpx, client.MyHpx)
			database.PlayerUpdateDataID(db, client.MyID, types.TypePlayerHpmax, newHP)
			client.SendPlayerUpdateStatus(types.TypeStatusHpx, client.MyHpx)
			client.SendPlayerUpdateStatus(types.TypeStatusHp, client.MyHpMax)
			client.SendPlayerUpdateStatus(types.TypeStatusHp, client.MyHp)
			client.SendPlayerUpdateStatus(types.TypeStatusPoint, client.MyPoint)
		}
	case 26: // SP
		if client.MySpx < 50000 {
			newSP := CongThucSP(client.MyReborn, client.MyJob, client.MyLv, client.MySpx+points) + client.MySpx2
			client.MySpx += points
			client.MySpMax = newSP
			client.MyPoint -= points
			database.PlayerUpdateDataID(db, client.MyID, types.TypePlayerPoint, client.MyPoint)
			database.PlayerUpdateDataID(db, client.MyID, types.TypePlayerSpx, client.MySpx)
			database.PlayerUpdateDataID(db, client.MyID, types.TypePlayerSpmax, newSP)
			client.SendPlayerUpdateStatus(types.TypeStatusSpx, client.MySpx)
			client.SendPlayerUpdateStatus(types.TypeStatusSp, client.MySpMax)
			client.SendPlayerUpdateStatus(types.TypeStatusSp, client.MySp)
			client.SendPlayerUpdateStatus(types.TypeStatusPoint, client.MyPoint)
		}
	case 27: // Int
		if client.MyInt < 50000 {
			client.MyInt += points
			client.MyPoint -= points
			database.PlayerUpdateDataID(db, client.MyID, types.TypePlayerPoint, client.MyPoint)
			database.PlayerUpdateDataID(db, client.MyID, types.TypePlayerInt, client.MyInt)
			client.SendPlayerUpdateStatus(types.TypeStatusInt, client.MyInt)
			client.SendPlayerUpdateStatus(types.TypeStatusPoint, client.MyPoint)
		}
	case 28: // Atk
		if client.MyAtk < 50000 {
			client.MyAtk += points
			client.MyPoint -= points
			database.PlayerUpdateDataID(db, client.MyID, types.TypePlayerPoint, client.MyPoint)
			database.PlayerUpdateDataID(db, client.MyID, types.TypePlayerAtk, client.MyAtk)
			client.SendPlayerUpdateStatus(types.TypeStatusAtk, client.MyAtk)
			client.SendPlayerUpdateStatus(types.TypeStatusPoint, client.MyPoint)
		}
	case 29: // Def
		if client.MyDef < 10000 {
			client.MyDef += points
			client.MyPoint -= points
			database.PlayerUpdateDataID(db, client.MyID, types.TypePlayerPoint, client.MyPoint)
			database.PlayerUpdateDataID(db, client.MyID, types.TypePlayerDef, client.MyDef)
			client.SendPlayerUpdateStatus(types.TypeStatusDef, client.MyDef)
			client.SendPlayerUpdateStatus(types.TypeStatusPoint, client.MyPoint)
		}
	case 30: // Agi
		if client.MyAgi < 50000 {
			client.MyAgi += points
			client.MyPoint -= points
			database.PlayerUpdateDataID(db, client.MyID, types.TypePlayerPoint, client.MyPoint)
			database.PlayerUpdateDataID(db, client.MyID, types.TypePlayerAgi, client.MyAgi)
			client.SendPlayerUpdateStatus(types.TypeStatusAgi, client.MyAgi)
			client.SendPlayerUpdateStatus(types.TypeStatusPoint, client.MyPoint)
		}
	case 31: // Hpx
		if client.MyHpx < 500 {
			newHP := CongThucHP(client.MyReborn, client.MyJob, client.MyLv, client.MyHpx+points) + client.MyHpx2
			client.MyHpx += points
			client.MyHpMax = newHP
			client.MyPoint -= points
			database.PlayerUpdateDataID(db, client.MyID, types.TypePlayerPoint, client.MyPoint)
			database.PlayerUpdateDataID(db, client.MyID, types.TypePlayerHpx, client.MyHpx)
			database.PlayerUpdateDataID(db, client.MyID, types.TypePlayerHpmax, newHP)
			client.SendPlayerUpdateStatus(types.TypeStatusHpx, client.MyHpx)
			client.SendPlayerUpdateStatus(types.TypeStatusHp, client.MyHpMax)
			client.SendPlayerUpdateStatus(types.TypeStatusHp, client.MyHp)
			client.SendPlayerUpdateStatus(types.TypeStatusPoint, client.MyPoint)
		}
	case 32: // Spx
		if client.MySpx < 500 {
			newSP := CongThucSP(client.MyReborn, client.MyJob, client.MyLv, client.MySpx+points) + client.MySpx2
			client.MySpx += points
			client.MySpMax = newSP
			client.MyPoint -= points
			database.PlayerUpdateDataID(db, client.MyID, types.TypePlayerPoint, client.MyPoint)
			database.PlayerUpdateDataID(db, client.MyID, types.TypePlayerSpx, client.MySpx)
			database.PlayerUpdateDataID(db, client.MyID, types.TypePlayerSpmax, newSP)
			client.SendPlayerUpdateStatus(types.TypeStatusSpx, client.MySpx)
			client.SendPlayerUpdateStatus(types.TypeStatusSp, client.MySpMax)
			client.SendPlayerUpdateStatus(types.TypeStatusSp, client.MySp)
			client.SendPlayerUpdateStatus(types.TypeStatusPoint, client.MyPoint)
		}
	}
}

// ─── Stub Handlers ───────────────────────────────────────────
func handleOp09(client *Client, opcode byte, data []byte) { log.Printf("client %d: Create Character", client.id) }
func handleOp0B(client *Client, opcode byte, data []byte) {
	// Opcode 0x0B — Battle sub-commands (start battle, warp to battle)
	_ = opcode
	if client.MyIdBattle > 0 {
		return // already in battle
	}
	if len(data) < 2 {
		return
	}
	subCmd := data[1]
	switch subCmd {
	case 0x02:
		// Player clicked PK on an NPC to start battle (0x0B/0x02).
		// Packet structure (after opcode+subCmd, Go data):
		//   [flag:1B] [npcId:2B LE] [padding:2B] [idNpcOnMap:1B] [??:1B]
		// Example: 0B 02 03 41 3B 00 00 09 00
		//             flag   npcId    pad  id  ??
		// Where: 41 3B (LE) = 0x3B41 = 15169 = NPC template ID
		//        data[7] = 0x09 = NpcOnMap instance ID
		if len(data) < 8 {
			log.Printf("client %d: Battle 0x0B/0x02: packet too short (%d)", client.id, len(data))
			return
		}
		// Parse NPC template ID from data[3:5] (uint16 LE)
		npcID := int(packet.ReadUint16LE(data[3:5]))
		// Parse NpcOnMap instance ID from data[7]
		idNpcOnMap := int(data[7])
		log.Printf("client %d: Battle 0x0B/0x02: npcId=%d idNpcOnMap=%d", client.id, npcID, idNpcOnMap)

		// Look up NpcOnMap by instance ID
		key := types.KeyNpcOnMap{MapId: client.MyMapID, Id: idNpcOnMap}
		npcOnMap, ok := database.NpcOnMap[key]
		if !ok {
			log.Printf("client %d: Battle 0x0B/0x02: no NpcOnMap for map=%d id=%d", client.id, client.MyMapID, idNpcOnMap)
			return
		}

		log.Printf("client %d: Battle 0x0B/0x02: starting battle with NPC %d (idNpcOnMap=%d soLuong=%d)",
			client.id, npcOnMap.NpcId, idNpcOnMap, npcOnMap.SoLuong)
		client.server.StartBattle(client, npcOnMap)

	default:
		log.Printf("client %d: Battle 0x0B subCmd=0x%02X (unhandled)", client.id, subCmd)
	}
}
func handleOp0C(client *Client, opcode byte, data []byte) {
	log.Printf("client %d: Friend/Party", client.id)
	if len(data) < 2 {
		return
	}
	subCmd := data[1]
	switch subCmd {
	case 0x01:
		// C# Update_HC: after warp, client sends 0x0C/0x01 to signal map loaded
		log.Printf("client %d: Update_HC (0x0C/0x01) — warp map loaded", client.id)
		if client.MyIdLeader > 0 && client.MyIdLeader != client.MyID {
			// Party member (not leader): just unlock
			client.SendPacket("F44402000504")
			endTalk(client)
		} else {
			// Solo or party leader: set WarpFinish, client will send 0x14/0x06 next
			client.WarpFinish = true
			client.SendPacket("F44402000504")
			endTalk(client)
		}
	default:
		// Other Friend/Party sub-commands — stub for now
	}
}
func handleOp0D(client *Client, opcode byte, data []byte) { log.Printf("client %d: Team", client.id) }
func handleOp0F(client *Client, opcode byte, data []byte) { log.Printf("client %d: Pet", client.id) }
func handleOp13(client *Client, opcode byte, data []byte) { log.Printf("client %d: ChangePet", client.id) }
func handleOp14(client *Client, opcode byte, data []byte) {
	if len(data) < 2 { endTalk(client); return }
	switch data[1] {
	case 0x00: endTalk(client)
	case 0x01:
		handleOp14StartTalk(client, data)
	case 0x04:
		endTalk(client)
	case 0x06:
		// C# FTalk.H6: warp finish unlock OR NPC talk continue
		if client.WarpFinish {
			log.Printf("client %d: Warp ready (0x14/0x06), unlocking movement", client.id)
			client.SendPacket("F44402000504")
			endTalk(client)
			client.WarpFinish = false
		} else {
			log.Printf("client %d: Talk next (0x14/0x06)", client.id)
			handleOp14TalkNext(client, data)
		}
	case 0x07: endTalk(client)
	case 0x08: handleOp14Warp(client, data)
	case 0x09:
		handleOp14SelectMenu(client, data)
	default:
		log.Printf("client %d: Talk/UseItem subCmd=0x%02X (unhandled)", client.id, data[1])
		endTalk(client)
	}
}

// handleOp14StartTalk handles NPC talk start (subCmd 0x01).
// C# equivalent: FTalk.H1
func handleOp14StartTalk(client *Client, data []byte) {
	if len(data) < 4 {
		endTalk(client)
		return
	}
	idTalking := int(packet.ReadUint16LE(data[2:4]))
	client.IdTalking = idTalking
	client.TalkCount = 0
	client.TypeTalk = "NPC"
	client.SelectMenu = 0

	// Look up NpcOnMap to get actual NPC ID
	key := types.KeyNpcOnMap{MapId: client.MyMapID, Id: idTalking}
	npcOnMap, ok := database.NpcOnMap[key]
	if !ok {
		log.Printf("client %d: startTalk: no NpcOnMap for map=%d id=%d", client.id, client.MyMapID, idTalking)
		endTalk(client)
		return
	}
	client.IdNpcTalking = npcOnMap.NpcId
	log.Printf("client %d: startTalk with npcOnMap=%d npcId=%d soLuong=%d", client.id, idTalking, npcOnMap.NpcId, npcOnMap.SoLuong)

	// Range check
	dx := client.MyMapX - npcOnMap.XFirst
	dy := client.MyMapY - npcOnMap.YFirst
	if dx < -150 || dx > 150 || dy < -150 || dy > 150 {
		log.Printf("client %d: startTalk: NPC out of range (%d,%d)", client.id, dx, dy)
		endTalk(client)
		return
	}

	if npcOnMap.SoLuong == 0 {
		// Quest/talk NPC — read current quest step from DB per-player
		step := 0
		db := database.ConnAccount
		if db != nil {
			step = database.QuestGetStep(db, client.MyID, client.MyMapID, idTalking)
		}
		log.Printf("client %d: startTalk: quest step for player=%d map=%d id=%d = %d", client.id, client.MyID, client.MyMapID, idTalking, step)

		if !database.GetDataTalkExists(client.MyMapID, client.TypeTalk, idTalking, step) {
			log.Printf("client %d: startTalk: no talk data for map=%d type=%s id=%d step=%d", client.id, client.MyMapID, client.TypeTalk, idTalking, step)
			endTalk(client)
			return
		}
		count := database.GetDataTalkCount(client.MyMapID, client.TypeTalk, idTalking, step)
		if count == 0 {
			endTalk(client)
			return
		}
		client.SendPacket("F44402000602")
		dialog := database.GetDataTalkString(client.MyMapID, client.TypeTalk, idTalking, step, client.TalkCount+1)
		client.SendPacket(dialog)
		log.Printf("client %d: startTalk: sent dialog %d/%d for step %d", client.id, client.TalkCount+1, count, step)
	} else {
		// Battle NPC (SoLuong > 0)
		log.Printf("client %d: startTalk: starting battle with NPC (soLuong=%d)", client.id, npcOnMap.SoLuong)
		endTalk(client)
		client.server.StartBattle(client, npcOnMap)
	}
}

// handleOp14TalkNext handles next dialog (subCmd 0x04 / 0x06).
// C# equivalent: FTalk.H4 / FTalk.H6 (NPC dialog advance)
func handleOp14TalkNext(client *Client, data []byte) {
	client.TalkCount++

	db := database.ConnAccount

	// Read current quest step from DB (per-player)
	step := 0
	if db != nil {
		step = database.QuestGetStep(db, client.MyID, client.MyMapID, client.IdTalking)
	}
	count := database.GetDataTalkCount(client.MyMapID, client.TypeTalk, client.IdTalking, step)
	log.Printf("client %d: talkNext: TalkCount=%d count=%d step=%d", client.id, client.TalkCount, count, step)

	if client.TalkCount >= count {
		// If SelectMenu was already chosen (via 0x14/0x09), skip the 140C check and process quest advance.
		if client.SelectMenu == 0 {
			lastDialog := database.GetDataTalkString(client.MyMapID, client.TypeTalk, client.IdTalking, step, count)
			if strings.Contains(lastDialog, "140C") {
				log.Printf("client %d: end of dialogs, menu packet pending (SelectMenu=%d)", client.id, client.SelectMenu)
				return
			}
		}
		// Try quest advance: move to next step
		if db != nil && client.IdTalking > 0 {
			currentStep := database.QuestGetStep(db, client.MyID, client.MyMapID, client.IdTalking)
			nextStep := currentStep + 1
			if database.GetDataTalkExists(client.MyMapID, client.TypeTalk, client.IdTalking, nextStep) {
				log.Printf("client %d: quest advance step %d -> %d (player=%d)", client.id, currentStep, nextStep, client.MyID)
				err := database.QuestSetStep(db, client.MyID, client.MyMapID, client.IdTalking, nextStep)
				if err != nil {
					log.Printf("client %d: quest advance: QuestSetStep error: %v", client.id, err)
					endTalk(client)
					return
				}
				// Apply reward from the COMPLETED step before advancing
				applyQuestReward(client, currentStep)
				client.TalkCount = 0
				client.SelectMenu = 0 // reset after consuming
				nextCount := database.GetDataTalkCount(client.MyMapID, client.TypeTalk, client.IdTalking, nextStep)
				if nextCount > 0 {
					nd := database.GetDataTalkString(client.MyMapID, client.TypeTalk, client.IdTalking, nextStep, 1)
					if nd != "" {
						client.SendPacket("F44402000602")
						client.SendPacket(nd)
						return
					}
				}
			} else {
				log.Printf("client %d: talkNext: no next step (%d) for map=%d type=%s id=%d", client.id, nextStep, client.MyMapID, client.TypeTalk, client.IdTalking)
				// No more steps — apply reward from the current step
				applyQuestReward(client, currentStep)
			}
		}
		endTalk(client)
		return
	}
	dialog := database.GetDataTalkString(client.MyMapID, client.TypeTalk, client.IdTalking, step, client.TalkCount+1)
	if dialog != "" {
		client.SendPacket(dialog)
	} else {
		endTalk(client)
	}
}

// handleOp14SelectMenu handles SelectMenu response (subCmd 0x09).
// C# packet structure: F444 [len] 14 09 [selected]
//                      Byte 0-3  4-5  6  7    8
// Go data structure (stripped of F444 + len): 14 09 [selected]
//                                            [0] [1]   [2]
func handleOp14SelectMenu(client *Client, data []byte) {
	if len(data) < 3 {
		return
	}
	selected := int(data[2])
	client.SelectMenu = selected
	log.Printf("client %d: SelectMenu = %d", client.id, selected)

	// Auto-advance: trigger quest advance from the current step.
	db := database.ConnAccount
	if db == nil || client.IdTalking <= 0 {
		endTalk(client)
		return
	}
	currentStep := database.QuestGetStep(db, client.MyID, client.MyMapID, client.IdTalking)
	nextStep := currentStep + 1
	if database.GetDataTalkExists(client.MyMapID, client.TypeTalk, client.IdTalking, nextStep) {
		log.Printf("client %d: SelectMenu: quest advance step %d -> %d (player=%d)", client.id, currentStep, nextStep, client.MyID)
		err := database.QuestSetStep(db, client.MyID, client.MyMapID, client.IdTalking, nextStep)
		if err != nil {
			log.Printf("client %d: SelectMenu: QuestSetStep error: %v", client.id, err)
			endTalk(client)
			return
		}
		// Apply reward from the COMPLETED step
		applyQuestReward(client, currentStep)
		client.TalkCount = 0
		client.SelectMenu = 0 // reset after consuming
		nextCount := database.GetDataTalkCount(client.MyMapID, client.TypeTalk, client.IdTalking, nextStep)
		if nextCount > 0 {
			nd := database.GetDataTalkString(client.MyMapID, client.TypeTalk, client.IdTalking, nextStep, 1)
			if nd != "" {
				client.SendPacket("F44402000602")
				client.SendPacket(nd)
				return
			}
		}
	} else {
		// No next step — apply reward from current step
		log.Printf("client %d: SelectMenu: no next step (%d), applying reward", client.id, nextStep)
		applyQuestReward(client, currentStep)
	}
	// No next step or no dialog to send → end the conversation
	endTalk(client)
}

// ──────────────────────────────────────────────
// Quest Reward System
// ──────────────────────────────────────────────

// applyQuestReward applies the [OnWin]/[OnLose] rewards for a completed quest step.
// Rewards include: dialogs, items, skills, pets, stat enhancements, warp, etc.
func applyQuestReward(client *Client, completedStep int) {
	talk := database.GetDataTalk(client.MyMapID, client.TypeTalk, client.IdTalking, completedStep)
	if talk.MapId == 0 {
		return // No data for this step
	}

	db := database.ConnAccount
	if db == nil {
		return
	}

	log.Printf("client %d: applying quest reward for step %d: OnWinDialogs=%d Rewards=%d AddSkills=%d AddPets=%d SaveLeader=%v WarpTo=%v",
		client.id, completedStep, len(talk.OnWinDialogs), len(talk.Rewards),
		len(talk.AddSkills), len(talk.AddPets), talk.SaveLeader, talk.WarpTo != nil)

	// 1. Send OnWin dialogs (success dialogs) if present
	if len(talk.OnWinDialogs) > 0 {
		for _, d := range talk.OnWinDialogs {
			client.SendPacket("F44402000602")
			client.SendPacket(d)
		}
	}

	// 2. AddSkill — teach or level up a skill
	for _, sk := range talk.AddSkills {
		if database.GetDataSkillExists(sk.SkillID) {
			currentLv := database.SkillGetLevel(db, sk.SkillID)
			if sk.Level > currentLv {
				err := database.SkillUpsert(db, sk.SkillID, sk.Level)
				if err != nil {
					log.Printf("client %d: AddSkill error: %v", client.id, err)
				} else {
					log.Printf("client %d: quest reward: learned skill %d lv %d", client.id, sk.SkillID, sk.Level)
					// Notify client — send skill list + skill point update packets
					client.sendSkillListUpdate()
					client.SendSkillPointToClient(client.MySkillPoint)
					// Send skill data packet (F4440C0008016E01 + lv + skillId) — giống handleLearnSkill
					skillPkt := "F4440C0008016E01" + packet.WriteUint32LE(sk.Level) + packet.WriteUint32LE(sk.SkillID)
					client.SendPacket(skillPkt)
				}
			}
		} else {
			log.Printf("client %d: AddSkill: skill %d not found in data", client.id, sk.SkillID)
		}
	}

	// 3. Item rewards
	for _, r := range talk.Rewards {
		_ = r // TODO: add item to inventory (need HomdoAddItem port)
		log.Printf("client %d: quest reward: item %d x%d (lv %d) — add to inventory NYI", client.id, r.ItemID, r.Count, r.Level)
	}

	// 4. Random item rewards (pick one at random)
	if len(talk.RandomRewards) > 0 {
		idx := database.RandIntN(len(talk.RandomRewards))
		r := talk.RandomRewards[idx]
		log.Printf("client %d: quest reward: random item %d x%d", client.id, r.ItemID, r.Count)
		_ = r // TODO: add to inventory
	}

	// 5. AddPet — give a pet
	for _, petID := range talk.AddPets {
		_ = petID // TODO: add pet to player's pet list
		log.Printf("client %d: quest reward: pet %d — add pet NYI", client.id, petID)
	}

	// 6. PlayerEnhance — modify player stats (Point, SkillPoint, etc.)
	for _, pe := range talk.PlayerEnhance {
		switch pe.Field {
		case "Point":
			client.MyPoint += pe.Delta
			database.PlayerUpdateDataID(db, client.MyID, types.TypePlayerPoint, client.MyPoint)
			log.Printf("client %d: quest reward: Point %d -> %d", client.id, pe.Delta, client.MyPoint)
		case "SkillPoint":
			client.MySkillPoint += pe.Delta
			database.PlayerUpdateDataID(db, client.MyID, types.TypePlayerSkillPoint, client.MySkillPoint)
			client.SendSkillPointToClient(client.MySkillPoint)
			log.Printf("client %d: quest reward: SkillPoint %d -> %d", client.id, pe.Delta, client.MySkillPoint)
		default:
			log.Printf("client %d: quest reward: unknown PlayerEnhance field: %s", client.id, pe.Field)
		}
	}

	// 7. WarpTo — teleport player
	if talk.WarpTo != nil {
		log.Printf("client %d: quest reward: warping to map %d (%d,%d)", client.id, talk.WarpTo.MapID, talk.WarpTo.X, talk.WarpTo.Y)
		client.WarpPlayer(talk.WarpTo.MapID, talk.WarpTo.X, talk.WarpTo.Y)
	}

	// 8. SaveLeaderQuests — mark boss quest as saved (C#: SaveLeaderQuests=AUTO)
	if talk.SaveLeader {
		// In C#, AUTO saves the current quest as the leader's quest for battle gates.
		log.Printf("client %d: quest reward: SaveLeaderQuests (AUTO)", client.id)
		// TODO: implement battle gate quest saving when battle system is complete
	}
}

// handleOp14Warp handles warp (subCmd 0x08).
// C# equivalent: FTalk.H8 → Data.Warped
// Sequence:
//   1. Send F44402001407 (warp begin / "end talk" subOp 07)
//   2. ServerSend_PlayerGotoMap to source map (player leaving)
//   3. Update DB and in-memory client state
//   4. ServerSend_PlayerGotoMap to destination map (player arriving)
//   5. SendWarpFinish to client (F4440D000C) — CRITICAL: client unblocks after this
//   6. SendPlayersOnline (other players on new map)
//   7. GetDataItemOnMap (items on new map)
// NOTE: endTalk (subOp 08) is NOT called here. The client sends 0x48 after loading
// the new map assets, and handleOp48 calls endTalk to unlock movement.
func handleOp14Warp(client *Client, data []byte) {
	if len(data) < 4 {
		log.Printf("client %d: Warp: packet too short", client.id)
		endTalk(client)
		return
	}
	// Parse warp ID from bytes 2-3 (little-endian uint16)
	warpID := int(packet.ReadUint16LE(data[2:4]))
	srcMapID := client.MyMapID
	log.Printf("client %d: Warp srcMap=%d warpID=%d", client.id, srcMapID, warpID)

	// Look up warp destination
	if !database.GetDataWarpExists(srcMapID, warpID) {
		log.Printf("client %d: Warp: no warp data for map=%d warp=%d", client.id, srcMapID, warpID)
		endTalk(client)
		return
	}
	dstMapID := database.GetDataWarp(srcMapID, warpID, "MapId2")
	dstX := database.GetDataWarp(srcMapID, warpID, "X")
	dstY := database.GetDataWarp(srcMapID, warpID, "Y")
	dstBattle := database.GetDataWarp(srcMapID, warpID, "Battle")
	_ = dstBattle // may be used for battle-gate warps later
	gocnhin := client.MyGocnhin // preserve current direction

	log.Printf("client %d: Warp dstMap=%d dstX=%d dstY=%d", client.id, dstMapID, dstX, dstY)

	// Step 1: Send warp begin packet (subOp 07 "end talk")
	client.SendPacket("F44402001407")

	// Step 2: Broadcast leaving to players on source map (old coords)
	client.server.ServerSend_PlayerGotoMap(client, client.MyMapID, client.MyMapX, client.MyMapY, gocnhin)

	// Step 3: Update database
	db := database.ConnAccount
	if db != nil {
		database.PlayerUpdateDataID(db, client.MyID, types.TypePlayerMapId, dstMapID)
		database.PlayerUpdateDataID(db, client.MyID, types.TypePlayerMapX, dstX)
		database.PlayerUpdateDataID(db, client.MyID, types.TypePlayerMapY, dstY)
	}

	// Step 4: Update in-memory client state BEFORE any broadcasts to new map
	client.MyMapID = dstMapID
	client.MyMapX = dstX
	client.MyMapY = dstY

	// Step 5: Broadcast arrival to players on new map
	client.server.ServerSend_PlayerGotoMap(client, dstMapID, dstX, dstY, gocnhin)

	// Step 6: Send warp finish to the warping player (client unblocks)
	client.server.SendWarpFinish(client, dstMapID, dstX, dstY, gocnhin)

	// Step 7: Send players on new map (position + equipment format = F4440B0007 + ...0500)
	client.server.SendPlayerOnMap(client)

	// Step 8: Send items on new map (stub for now — item drop not fully implemented)
	// TODO: send GetDataItemOnMap packet when item drops are implemented

	// Step 9: Party update
	// TODO: SendAllParty(client)

	log.Printf("client %d: Warp complete to map %d (%d, %d)", client.id, dstMapID, dstX, dstY)
	// Note: endTalk is NOT called here. Client sends 0x48 after loading map assets,
	// and handleOp48 responds with endTalk to unlock movement.
}
func handleOp17(client *Client, opcode byte, data []byte) { log.Printf("client %d: ItemManage", client.id); endTalk(client) }
func handleOp1C(client *Client, opcode byte, data []byte) {
	if len(data) < 4 {
		return
	}
	subCmd := data[1]
	switch subCmd {
	case 1:
		handleLearnSkill(client, data)
	default:
		log.Printf("client %d: SkillManage subCmd=%d (unhandled)", client.id, subCmd)
	}
}

// handleLearnSkill handles skill learning (0x1C/0x01).
// Packet format (after header): 1C 01 [skillId:2 LE] [lv] [skillId:2 LE] [lv] ...
// Each 3-byte block: skillId (uint16 LE), lv (byte)
func handleLearnSkill(client *Client, data []byte) {
	if len(data) < 5 {
		return
	}
	db := database.ConnAccount
	if db == nil {
		return
	}

	// Parse skill blocks starting at data[2]: [skillId LE 2] [lv 1]
	offset := 2
	var text string
	learned := 0
	for offset+3 <= len(data) {
		skillId := int(packet.ReadUint16LE(data[offset : offset+2]))
		lv := int(data[offset+2])
		offset += 3

		// Validate: skill must exist in data, player must have enough points
		if !database.GetDataSkillExists(skillId) {
			log.Printf("client %d: learn skill %d does not exist in data", client.id, skillId)
			continue
		}

		currentLv := database.SkillGetLevel(db, skillId)
		if lv <= currentLv {
			log.Printf("client %d: learn skill %d lv=%d already at lv=%d", client.id, skillId, lv, currentLv)
			continue
		}

		needed := lv - currentLv
		if client.MySkillPoint < needed {
			log.Printf("client %d: learn skill %d not enough SP (%d < %d)", client.id, skillId, client.MySkillPoint, needed)
			continue
		}

		// Deduct SP and save
		client.MySkillPoint -= needed
		database.SkillUpsert(db, skillId, lv)
		log.Printf("client %d: learned skill %d lv=%d (SP left=%d)", client.id, skillId, lv, client.MySkillPoint)
		// Gửi packet xác nhận skill — C#: F4440C0008016E01 + smethod_12(lv) + smethod_12(skillId)
		// 0x6E = 110 là status type cho skill level
		text += "F4440C0008016E01" + packet.WriteUint32LE(lv) + packet.WriteUint32LE(skillId)
		learned++
	}

	if learned > 0 {
		// Update DB with remaining SP
		database.PlayerUpdateDataID(db, client.MyID, types.TypePlayerSkillPoint, client.MySkillPoint)
		// Send SP update to client
		client.SendSkillPointToClient(client.MySkillPoint)
		// Send skill confirmation packets (accumulated in `text`)
		if len(text) > 0 {
			client.SendPacket(text)
		}
	}
}
func handleOp1D(client *Client, opcode byte, data []byte) { log.Printf("client %d: Banking", client.id) }
func handleOp1E(client *Client, opcode byte, data []byte) { log.Printf("client %d: Op1E", client.id) }
func handleOp20(client *Client, opcode byte, data []byte) { log.Printf("client %d: Op20", client.id) }
func handleOp21(client *Client, opcode byte, data []byte) { log.Printf("client %d: Setting Fighting", client.id); endTalk(client) }
func handleOp22(client *Client, opcode byte, data []byte) { log.Printf("client %d: Money on Character", client.id); endTalk(client) }
func handleOp23(client *Client, opcode byte, data []byte) { log.Printf("client %d: ChangePass/DeletedChar", client.id); endTalk(client) }
func handleOp28(client *Client, opcode byte, data []byte) { log.Printf("client %d: Set Skill Hot Key", client.id) }
func handleOp32(client *Client, opcode byte, data []byte) {
	// Opcode 0x32 — in-battle actions
	_ = opcode
	if client.MyIdBattle <= 0 {
		return // not in battle
	}
	if len(data) < 2 {
		return
	}
	subCmd := data[1]
	switch subCmd {
	case 0x01:
		// Attack / Use skill
		// Packet: 32 01 [skillId:2 LE] [targetRow] [targetCol]
		if len(data) < 6 {
			return
		}
		skillID := int(packet.ReadUint16LE(data[2:4]))
		targetRow := int(data[4])
		targetCol := int(data[5])
		log.Printf("client %d: Battle action: skill=%d target=(%d,%d)", client.id, skillID, targetRow, targetCol)

		// Enqueue the action to the battle
		client.server.BattlesMu.RLock()
		b := client.server.Battles[client.MyIdBattle]
		client.server.BattlesMu.RUnlock()
		if b != nil {
			b.Enqueue(client.MyID, skillID, targetRow, targetCol)
		}
	default:
		log.Printf("client %d: Battle action subCmd=0x%02X (unhandled)", client.id, subCmd)
	}
}
func handleOp42(client *Client, opcode byte, data []byte) { log.Printf("client %d: Shop", client.id); endTalk(client) }

// ─── HP/SP Formula ──────────────────────────────────────────
// Reborn 0: 1 hpx → 10 HP, 1 spx → 5 SP
// Reborn 1: 1 hpx → 16 HP, 1 spx → 8 SP
// Reborn 2: 1 hpx → 20 HP, 1 spx → 10 SP
func CongThucHP(reborn, job, lv, hpx int) int {
	multiplier := 10
	switch reborn {
	case 1:
		multiplier = 16
	case 2:
		multiplier = 20
	}
	return hpx*multiplier + lv*5
}
func CongThucSP(reborn, job, lv, spx int) int {
	multiplier := 5
	switch reborn {
	case 1:
		multiplier = 8
	case 2:
		multiplier = 10
	}
	return spx*multiplier + lv*3
}
