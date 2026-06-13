package game

import (
	"fmt"
	"log"
	"math/rand"
	"sync"
	"time"

	"tsonline-server/internal/database"
	"tsonline-server/internal/packet"
	"tsonline-server/internal/types"
)

type Battle struct {
	ID, Diahinh       int
	Wars              map[string]types.WarInfo
	Keys              []string
	qs                map[int]int
	mu                sync.RWMutex
	actionCh          chan PlayerAction
	stopCh, doneCh    chan struct{}
	leaderID          int
	members           []int
	npcID             int
}

type PlayerAction struct {
	ClientID, SkillID, TargetRow, TargetCol int
}

type BattleServer interface {
	SendToAllMapid(mapID int, pkt string)
	EndBattle(id int)
	GetBattle(id int) *Battle
}

func NewBattle(id, diahinh int) *Battle {
	b := &Battle{
		ID: id, Diahinh: diahinh,
		Wars: make(map[string]types.WarInfo), Keys: make([]string, 0, 20),
		qs: make(map[int]int), actionCh: make(chan PlayerAction, 50),
		stopCh: make(chan struct{}), doneCh: make(chan struct{}),
	}
	for i := 1; i <= 50; i++ { b.qs[i] = 0 }
	for r := 0; r < 4; r++ {
		for c := 0; c < 5; c++ {
			k := packet.BytesToHexString([]byte{byte(r), byte(c)})
			b.Wars[k] = types.WarInfo{Row: r, Column: c}
			b.Keys = append(b.Keys, k)
		}
	}
	return b
}

func posKey(r, c int) string { return packet.BytesToHexString([]byte{byte(r), byte(c)}) }

func unitPacket(id, tp, hpMx, spMx, hp, sp, lv, tt, r, c, npcOM int) string {
	return fmt.Sprintf("%02X%s%s00000000%02X%02X%s%s%s%s%02X%02X",
		tp, packet.WriteUint32LE(id), packet.WriteUint16LE(npcOM),
		r, c,
		packet.WriteUint16LE(hpMx), packet.WriteUint16LE(spMx),
		packet.WriteUint16LE(hp), packet.WriteUint16LE(sp),
		lv, tt)
}

func (b *Battle) AddPlayerRaw(cid, hpMx, hp, spMx, sp, lv, tt, reb, iS, atk, def, agi, npcOM, lid, tr, tc int) {
	b.mu.Lock(); defer b.mu.Unlock()
	k := posKey(tr, tc)
	info := types.WarInfo{Type: 2, Id: cid, IdNpcOnMap: npcOM, IdChar: 0, Row: tr, Column: tc,
		HpMax: hpMx, SpMax: spMx, Hp: hp, Sp: sp, Lv: lv, Thuoctinh: tt,
		LeaderId: lid, Int: iS, Atk: atk, Def: def, Agi: agi,
		Team: 1, Reborn: reb, Random: rand.Intn(1000)}
	info.Packet = unitPacket(cid, 2, hpMx, spMx, hp, sp, lv, tt, tr, tc, npcOM)
	b.Wars[k] = info
}

func (b *Battle) AddNPC(nid, npcOM, tr, tc int) {
	b.mu.Lock(); defer b.mu.Unlock()
	n, ok := database.DataNpcs[nid]
	if !ok { return }
	k := posKey(tr, tc)
	info := types.WarInfo{Type: 3, Id: nid, IdNpcOnMap: npcOM, IdChar: 0, Row: tr, Column: tc,
		HpMax: n.Hp, SpMax: n.Sp, Hp: n.Hp, Sp: n.Sp, Lv: n.Lv, Thuoctinh: n.Thuoctinh,
		Int: n.Int, Atk: n.Atk, Def: n.Def, Agi: n.Agi,
		Team: 2, Reborn: n.Reborn, Random: rand.Intn(1000)}
	info.Packet = unitPacket(nid, 3, n.Hp, n.Sp, n.Hp, n.Sp, n.Lv, n.Thuoctinh, tr, tc, npcOM)
	b.Wars[k] = info
}

func (b *Battle) GetUnit(r, c int) (types.WarInfo, bool) { b.mu.RLock(); defer b.mu.RUnlock(); x, o := b.Wars[posKey(r, c)]; return x, o }
func (b *Battle) SetUnit(r, c int, v types.WarInfo) { b.mu.Lock(); defer b.mu.Unlock(); b.Wars[posKey(r, c)] = v }
func (b *Battle) getCell(r, c int) types.WarInfo { if v, o := b.Wars[posKey(r, c)]; o { return v }; return types.WarInfo{} }
func (b *Battle) Alive(t int) []types.WarInfo { b.mu.RLock(); defer b.mu.RUnlock(); var r []types.WarInfo; for _, v := range b.Wars { if v.Team == t && v.Hp > 0 { r = append(r, v) } }; return r }
func (b *Battle) Enqueue(cid, sid, tr, tc int) { select { case b.actionCh <- PlayerAction{cid, sid, tr, tc}: default: } }
func (b *Battle) Stop() { close(b.stopCh); <-b.doneCh }
func (b *Battle) SetLeaderID(id int) { b.mu.Lock(); defer b.mu.Unlock(); b.leaderID = id }
func (b *Battle) SetMembers(ids []int) { b.mu.Lock(); defer b.mu.Unlock(); b.members = ids }
func (b *Battle) SetNpcID(id int) { b.mu.Lock(); defer b.mu.Unlock(); b.npcID = id }

func dmgFn(atk, def, lvA, lvD, doM int) int {
	d := float64(atk)*2 - float64(def)*1.6 + float64(lvA-lvD)/1.5 + float64(lvA)/20*8 + float64(doM) + 80
	if d < 1 { d = 1 }; return int(d)
}
func hitChk(agA, agD, lvA, lvD int) int {
	if (agA+lvA*2)-(agD+lvD*2) < 0 && rand.Intn(100) < 15 { return 0 }; return 1
}
func npcSk(nid int) (int, int) {
	n := database.DataNpcs[nid]; sl := []int{n.Skill1, n.Skill2, n.Skill3, n.Skill4}; var v []int
	for _, x := range sl { if x > 0 { v = append(v, x) } }; if len(v) == 0 { return 0, 0 }
	s := v[rand.Intn(len(v))]; l := database.GetDataSkill(s, "LvMax"); if l < 1 { l = 1 }; return s, l
}
func actPkt(sr, sc, sid, sd, st, tr, tc, ht, hs, dg int) string {
	return fmt.Sprintf("0F00%02X%02X%s%02X%02X%02X%02X%02X%02X%02X%02X%s",
		sr, sc, packet.WriteUint16LE(sid), sd, st, tr, tc, ht, 0, 1, hs, packet.WriteUint16LE(dg))
}

func (b *Battle) RunBattle(
	srv BattleServer,
	send func(pkt string),
	getHP func() (hp, hpMx, sp, spMx, lv int),
	setHP func(hp int),
	reward func(st int),
	done func(),
) {
	defer close(b.doneCh)
	defer func() { if done != nil { done() } }()

	log.Printf("battle %d: start leader=%d npc=%d", b.ID, b.leaderID, b.npcID)
	lu := b.getCell(3, 2)
	li := lu.Id

	// Init packets
	od := fmt.Sprintf("0BFA%s03%sF44403000B0A01", packet.WriteUint16LE(b.Diahinh), lu.Packet)
	send(types.PacketHeader + packet.WriteUint16LE(28) + od)
	send(fmt.Sprintf("F4440A000B0402%s000003", packet.WriteUint32LE(li)))
	send("F44402003401")
	for _, k := range b.Keys {
		v := b.Wars[k]
		if v.Team == 2 && v.Hp > 0 {
			send(fmt.Sprintf("F4441A000B0503%s", v.Packet))
		}
	}

	// Main battle loop - matching C# Battling()
	win := false
	for {
		select { case <-b.stopCh: return; default: }

		// 1. Reset all units (C# sets Attacked=0, IdSkill=0)
		b.mu.Lock()
		for _, k := range b.Keys {
			v := b.Wars[k]
			if v.Hp > 0 { v.Attacked, v.IdSkill, v.RowAttack, v.ColumnAttack = 0, 0, 0, 0; v.Random = rand.Intn(100); b.Wars[k] = v }
		}
		b.mu.Unlock()

		// 2. Win check
		al := b.Alive(1)
		en := b.Alive(2)
		if len(en) == 0 { win = true; break }
		if len(al) == 0 { win = false; break }

		// 3. Send SP regen tick -> starts client benchmark timer (~20s)
		send("F44402003401")

		// 4. Wait for player action (0x32) with 20s timeout
		// Client auto-sends 0x32 when benchmark timer reaches 0
	// 4. Drain player actions (non-blocking, C# style)
		for {
			select {
			case a := <-b.actionCh:
				b.mu.Lock()
				for _, k := range b.Keys {
					v := b.Wars[k]
					if v.Type == 2 && v.Id == a.ClientID && v.Hp > 0 {
						v.IdSkill = a.SkillID
						v.RowAttack, v.ColumnAttack = a.TargetRow, a.TargetCol
						v.Attacked = 1
						b.Wars[k] = v; break
					}
				}
				b.mu.Unlock()
			default:
				goto drained
			}
		}
drained:
			// 5. Set Attacked=1 for NPC only (player only attacks if 0x32 was received above)
			b.mu.Lock()
			for _, k := range b.Keys {
				v := b.Wars[k]
				if v.Team == 2 && v.Hp > 0 && v.Attacked == 0 {
					v.Attacked = 1; v.IdSkill, _ = npcSk(b.npcID)
					if len(al) > 0 { t := al[rand.Intn(len(al))]; v.RowAttack, v.ColumnAttack = t.Row, t.Column }
					b.Wars[k] = v
				}
			}
			b.mu.Unlock()

		// 6. Sort by Agi DESC (higher Agi attacks first)
		type sortUnit struct { v types.WarInfo; key int }
		var su []sortUnit
		for _, k := range b.Keys {
			v := b.Wars[k]
			if v.Hp > 0 && v.Attacked == 1 { su = append(su, sortUnit{v: v, key: v.Agi*10000 + (100 - v.Random)}) }
		}
		for i := 0; i < len(su); i++ {
			for j := i + 1; j < len(su); j++ {
				if su[i].key < su[j].key { su[i], su[j] = su[j], su[i] }
			}
		}

		// 7. Execute - all damage calculated before applying (simultaneous)
		type atk struct{ u, ti types.WarInfo; ht, d int }
		var atks []atk
		for _, s := range su {
			u := s.v
			if u.Hp <= 0 { continue }
			ti, ok := b.GetUnit(u.RowAttack, u.ColumnAttack)
			if !ok || ti.Hp <= 0 { continue }
			ht := hitChk(u.Agi, ti.Agi, u.Lv, ti.Lv)
			d := 0
			if ht == 1 { d = dmgFn(u.Atk+u.Int, ti.Def+ti.Agi, u.Lv, ti.Lv, 0) }
			atks = append(atks, atk{u, ti, ht, d})
		}
		pkt := ""
		for _, a := range atks {
			if a.d > 0 { a.ti.Hp -= a.d; if a.ti.Hp < 0 { a.ti.Hp = 0 }; b.SetUnit(a.ti.Row, a.ti.Column, a.ti); log.Printf("battle %d: (%d,%d) dmg=%d (%d,%d) hp=%d", b.ID, a.u.Row, a.u.Column, a.d, a.ti.Row, a.ti.Column, a.ti.Hp) }
			pkt += actPkt(a.u.Row, a.u.Column, a.u.IdSkill, 1, 1, a.ti.Row, a.ti.Column, a.ht, 25, a.d)
		}
		if pkt != "" { send(fmt.Sprintf("F444%s3201%s", packet.WriteUint16LE(len(pkt)/2+2), pkt)) }

		// 8. Sync HP
		h, _, _, _, _ := getHP()
		for _, u := range b.Alive(1) { if u.Type == 2 && u.Id == li && u.Hp != h { setHP(u.Hp) } }

		// Sleep 100ms like C# Thread.Sleep(100)
		time.Sleep(100 * time.Millisecond)
	}

	// Battle end
	log.Printf("battle %d: end win=%v", b.ID, win)
	time.Sleep(800 * time.Millisecond)
	send("F44402000504"); send("F44402001408")
	if win && b.npcID > 0 { reward(-1) }
	if h, _, _, _, _ := getHP(); h <= 0 { setHP(1) }
	srv.EndBattle(b.ID)
	log.Printf("battle %d: done", b.ID)
}
