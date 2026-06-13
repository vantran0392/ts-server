package server

import (
	"context"
	"log"
	"net"
	"sync"

	"tsonline-server/internal/database"
	"tsonline-server/internal/game"
	"tsonline-server/internal/packet"
	"tsonline-server/internal/types"
)

type Server struct {
	addr      string
	listener  net.Listener
	clients   map[int]*Client
	clientsMu sync.RWMutex
	nextID    int
	ctx       context.Context
	cancel    context.CancelFunc
	wg        sync.WaitGroup

	PerEXP        int
	PercentItem1  int
	PercentItem2  int
	PercentItem3  int
	PercentItem4  int
	PercentItem5  int
	PercentItem6  int
	IDPrefix      string
	IdBattleCount int

	// Battle management
	Battles   map[int]*game.Battle
	BattlesMu sync.RWMutex
}

func NewServer(addr string) *Server {
	return &Server{
		addr:          addr,
		clients:       make(map[int]*Client),
		PerEXP:        1000,
		PercentItem1:  200,
		PercentItem2:  150,
		PercentItem3:  100,
		PercentItem4:  50,
		PercentItem5:  30,
		PercentItem6:  10,
		IDPrefix:      "vn",
		IdBattleCount: 1,
		Battles:       make(map[int]*game.Battle),
	}
}

func (s *Server) Start(ctx context.Context) error {
	s.ctx, s.cancel = context.WithCancel(ctx)
	var err error
	s.listener, err = net.Listen("tcp", s.addr)
	if err != nil {
		return err
	}
	log.Printf("Server started on %s", s.addr)
	go func() {
		<-s.ctx.Done()
		s.listener.Close()
	}()
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			if s.ctx.Err() != nil {
				return nil
			}
			log.Printf("server: accept error: %v", err)
			continue
		}
		client := NewClient(conn, s)
		s.addClient(client)
		s.wg.Add(1)
		go client.ReadLoop()
	}
}

func (s *Server) Stop() {
	if s.cancel != nil {
		s.cancel()
	}
	s.clientsMu.Lock()
	for id, c := range s.clients {
		c.Disconnect()
		delete(s.clients, id)
	}
	s.clientsMu.Unlock()
	s.wg.Wait()
	log.Println("Server stopped")
}

func (s *Server) addClient(c *Client) {
	s.clientsMu.Lock()
	defer s.clientsMu.Unlock()
	s.nextID++
	c.id = s.nextID
	s.clients[c.id] = c
	log.Printf("Client connected: id=%d, addr=%s", c.id, c.conn.RemoteAddr())
}

func (s *Server) removeClient(id int) {
	s.clientsMu.Lock()
	defer s.clientsMu.Unlock()
	if c, ok := s.clients[id]; ok {
		log.Printf("Client disconnected: id=%d, addr=%s", id, c.conn.RemoteAddr())
		delete(s.clients, id)
	}
}

func (s *Server) GetClient(id int) *Client {
	s.clientsMu.RLock()
	defer s.clientsMu.RUnlock()
	return s.clients[id]
}

func (s *Server) SendToClient(id int, packet string) {
	s.clientsMu.RLock()
	client, ok := s.clients[id]
	s.clientsMu.RUnlock()
	if ok {
		client.SendPacket(packet)
	}
}

func (s *Server) SendToAllClient(excludeID int, packet string) {
	s.clientsMu.RLock()
	defer s.clientsMu.RUnlock()
	for id, client := range s.clients {
		if id != excludeID && client.conn != nil {
			client.SendPacket(packet)
		}
	}
}

func (s *Server) SendToAllClientMapid(excludeID int, packet string) {
	s.clientsMu.RLock()
	excludeClient := s.clients[excludeID]
	s.clientsMu.RUnlock()
	if excludeClient == nil {
		return
	}
	s.clientsMu.RLock()
	defer s.clientsMu.RUnlock()
	for id, client := range s.clients {
		if id == excludeID || client.conn == nil || client.MyMapID != excludeClient.MyMapID {
			continue
		}
		client.SendPacket(packet)
	}
}

func (s *Server) SendToAllMapid(mapID int, packet string) {
	s.clientsMu.RLock()
	defer s.clientsMu.RUnlock()
	for _, client := range s.clients {
		if client.conn != nil && client.MyMapID == mapID {
			client.SendPacket(packet)
		}
	}
}

// ServerSend_PlayerGotoMap broadcasts a player's map transition to all other players on the same map.
// Ported from C# Server.ServerSend_PlayerGotoMap.
func (s *Server) ServerSend_PlayerGotoMap(client *Client, mapIdTo, x, y, gocnhin int) {
	pkt := "F4440D000C" +
		packet.WriteUint32LE(client.MyID) +
		packet.WriteUint16LE(mapIdTo) +
		packet.WriteUint16LE(x) +
		packet.WriteUint16LE(y) +
		packet.WriteUint16LE(gocnhin)
	s.SendToAllClientMapid(client.MyID, pkt)
}

// SendWarpFinish sends the warp confirmation to the warping player.
// Ported from C# Data.SendWarpFinish.
// This is the critical packet the client waits for after a warp — without it the client freezes.
func (s *Server) SendWarpFinish(client *Client, mapId, x, y, gocnhin int) {
	pkt := "F4440D000C" +
		packet.WriteUint32LE(client.MyID) +
		packet.WriteUint16LE(mapId) +
		packet.WriteUint16LE(x) +
		packet.WriteUint16LE(y) +
		packet.WriteUint16LE(gocnhin)
	client.SendPacket(pkt)
}

// SendPlayerOnMap sends to the warping client the list of other players on the same map
// (positions + equipment). Ported from C# Server.SendPlayerOnMap.
// This is called after warp, NOT during login (which uses SendPlayersOnline).
// This sends F4440B0007 (position) + F444...0500 (equipment items) per player.
func (s *Server) SendPlayerOnMap(client *Client) {
	s.clientsMu.RLock()
	defer s.clientsMu.RUnlock()
	var combined string
	for _, other := range s.clients {
		if other.MyID == client.MyID || other.MyMapID != client.MyMapID || other.conn == nil || other.MyID <= 0 {
			continue
		}
		// F4440B0007 — position packet
		combined += "F4440B0007" +
			packet.WriteUint32LE(other.MyID) +
			packet.WriteUint16LE(other.MyMapID) +
			packet.WriteUint16LE(other.MyMapX) +
			packet.WriteUint16LE(other.MyMapY)

		// Equipment items (F444...0500)
		db := database.ConnAccount
		var equipText string
		if db != nil {
			for slot := 1; slot <= 6; slot++ {
				id, _ := database.TrangbiGetDataItem(db, slot, "Id")
				if id > 0 {
					equipText += packet.WriteUint16LE(id)
				}
			}
		}
		itemLen := 6 + len(equipText)/2
		combined += "F444" + packet.WriteUint16LE(itemLen) + "0500" +
			packet.WriteUint32LE(other.MyID) + equipText

		// TODO: pet data (F4440F07), horse (F4440E0F05), dongtac (F44407002002)
		// as in C# Server.SendPlayerOnMap lines 438-280
	}
	if len(combined) > 0 {
		client.SendPacket(combined)
	}
}

func (s *Server) GetOnlineCount() int {
	s.clientsMu.RLock()
	defer s.clientsMu.RUnlock()
	return len(s.clients)
}

// ServerSendPlayerOnline broadcasts a player's appearance to all other players.
func (s *Server) ServerSendPlayerOnline(client *Client) {
	if client.MyID <= 0 {
		return
	}
	db := database.ConnAccount
	var equipIDs [6]int
	if db != nil {
		for slot := 1; slot <= 6; slot++ {
			id, _ := database.TrangbiGetDataItem(db, slot, "Id")
			equipIDs[slot-1] = id
		}
	}
	var equipText string
	for _, id := range equipIDs {
		if id > 0 {
			equipText += packet.WriteUint16LE(id)
		}
	}
	equipCount := 0
	for _, id := range equipIDs {
		if id > 0 {
			equipCount++
		}
	}
	packetStr := packet.BuildPlayerAppearanceOther(
		client.MyID, client.MySex, client.MyThuoctinh, client.MyLv, client.MyGhost, client.MyGod, client.MyMapID,
		client.MyMapX, client.MyMapY, client.MyGocnhin,
		client.MyHair, client.MyColor, equipCount, equipText,
		client.MyReborn, client.MyJob, client.MyName, "03",
	)
	s.SendToAllClient(client.MyID, packetStr)
}

// SendPlayersOnline sends to `client` the list of all other players on the same map.
func (s *Server) SendPlayersOnline(client *Client) {
	s.clientsMu.RLock()
	defer s.clientsMu.RUnlock()
	var combined string
	for _, other := range s.clients {
		if other.MyID == client.MyID || other.MyMapID != client.MyMapID || other.conn == nil || other.MyID <= 0 {
			continue
		}
		db := database.ConnAccount
		var equipIDs [6]int
		if db != nil {
			for slot := 1; slot <= 6; slot++ {
				id, _ := database.TrangbiGetDataItem(db, slot, "Id")
				equipIDs[slot-1] = id
			}
		}
		var equipText string
		for _, id := range equipIDs {
			if id > 0 {
				equipText += packet.WriteUint16LE(id)
			}
		}
		equipCount := 0
		for _, id := range equipIDs {
			if id > 0 {
				equipCount++
			}
		}
		otherPkt := packet.BuildPlayerAppearanceOther(
			other.MyID, other.MySex, other.MyThuoctinh, other.MyLv, other.MyGhost, other.MyGod, other.MyMapID,
			other.MyMapX, other.MyMapY, other.MyGocnhin,
			other.MyHair, other.MyColor, equipCount, equipText,
			other.MyReborn, other.MyJob, other.MyName, "04",
		)
		combined += otherPkt
	}
	if len(combined) > 0 {
		client.SendPacket(combined)
	}
}

// GetBattle returns the battle with the given ID (nil if not found).
func (s *Server) GetBattle(id int) *game.Battle {
	s.BattlesMu.RLock()
	defer s.BattlesMu.RUnlock()
	return s.Battles[id]
}

// EndBattle removes a battle from the server's battle map.
func (s *Server) EndBattle(id int) {
	s.BattlesMu.Lock()
	defer s.BattlesMu.Unlock()
	delete(s.Battles, id)
}

// StartBattle initiates a PvE battle between a player and an NPC on the map.
func (s *Server) StartBattle(client *Client, npcOnMap types.NpcOnMap) {
	s.BattlesMu.Lock()
	battleID := s.IdBattleCount
	s.IdBattleCount++
	s.BattlesMu.Unlock()

	b := game.NewBattle(battleID, 1) // diaHinh=0 (default terrain)
	b.SetLeaderID(client.MyID)
	b.SetMembers([]int{client.MyID})
	b.SetNpcID(npcOnMap.NpcId)

	// Add player to grid (row 3, col 2) with combined stats
	hpMax := client.MyHpMax
	spMax := client.MySpMax
	hp := client.MyHpMax
	sp := client.MySpMax
	lv := client.MyLv
	thuoctinh := client.MyThuoctinh
	reborn := client.MyReborn
	intStat := client.MyInt + client.MyInt2
	atk := client.MyAtk + client.MyAtk2
	def := client.MyDef + client.MyDef2
	agi := client.MyAgi + client.MyAgi2

	b.AddPlayerRaw(client.MyID, hpMax, hp, spMax, sp, lv, thuoctinh,
		reborn, intStat, atk, def, agi, npcOnMap.Id, client.MyID, 3, 2)

	// Add NPC enemy to grid (row 0, col 2)
	b.AddNPC(npcOnMap.NpcId, npcOnMap.Id, 0, 2)

	// Register the battle
	s.BattlesMu.Lock()
	s.Battles[battleID] = b
	s.BattlesMu.Unlock()

	client.MyIdBattle = battleID

	log.Printf("StartBattle: battle %d started — player=%d vs NPC=%d (map=%d id=%d)",
		battleID, client.MyID, npcOnMap.NpcId, client.MyMapID, npcOnMap.Id)

	// Launch battle goroutine
	go b.RunBattle(
		s,
		func(pkt string) { client.SendPacket(pkt) },
		func() (hp, hpMax, sp, spMax, lv int) {
			return client.MyHp, client.MyHpMax, client.MySp, client.MySpMax, client.MyLv
		},
		func(hp int) {
			client.MyHp = hp
			database.PlayerUpdateDataID(database.ConnAccount, client.MyID, types.TypePlayerHp, hp)
		},
		func(step int) {
			log.Printf("StartBattle: post-battle reward for NPC %d", npcOnMap.NpcId)
		},
		func() {
			client.MyIdBattle = 0
		},
	)

	// client.MyIdBattle is now reset via onComplete callback (above)
}
