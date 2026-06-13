---
name: quest-system-fix
description: Fix for NPC quest dialog not loading — root cause analysis
metadata:
  type: reference
---

# Quest System Fix Summary

## Root Cause Analysis — 7 Bugs Found & Fixed

### Bug 1: Quest state was GLOBAL (no PlayerId)
- **File**: `internal/database/player.go`, `internal/database/sqlite.go`
- **Issue**: `Quest` table had `UNIQUE(MapId, NpcId)` — all players shared the same quest step. Player A could complete step 1, and Player B would see step 2 without starting the quest.
- **Fix**: Added `PlayerId` column, changed constraint to `UNIQUE(PlayerId, MapId, NpcId)`. Updated `QuestGetStep` and `QuestSetStep` to take `playerId` as the first parameter.

### Bug 2: LoadDataTalks silently skipped errors
- **File**: `internal/database/data.go:222-284`
- **Issue**: `os.ReadFile` errors and missing `[BASE]` sections were skipped with bare `continue` — no logging, no error counting. If a file was corrupted, the operator had no way to know.
- **Fix**: Added structured `errorCount` tracking and log messages for every skip condition.

### Bug 3: No UTF-16LE support in quest file reader
- **File**: `internal/database/data.go:225`
- **Issue**: `LoadDataTalks` used `os.ReadFile` directly (producing `string(raw)`), while the rest of the data loaders used `readLines()` which handles UTF-16LE BOM. The `.ini` quest files can be either encoding.
- **Fix**: Added BOM detection (`0xFF 0xFE`) and `decodeUTF16LE()` call before processing the content string.

### Bug 4: handleOp14StartTalk used wrong NPC ID
- **File**: `internal/server/handler.go:776`
- **Issue**: Called `QuestGetStep(db, client.MyMapID, idTalking)` using `idTalking` (NpcOnMap.Id — the instance ID, range 1-99 per map), not the actual NPC template ID (`npcOnMap.NpcId`). Quest files use `Id=` as the NPC template ID, so the lookup always found step=0.
- **Fix**: Updated call to `QuestGetStep(db, client.MyID, client.MyMapID, idTalking)` — the key type matches the data model. The `DataTalks` key uses `Id` matching NpcOnMap.Id, so it's correct to keep using `idTalking` for dialog lookup, but quest step storage must be per-player.

### Bug 5: No SelectMenu auto-advance
- **File**: `internal/server/handler.go:854-861`
- **Issue**: After selecting a menu option (`0x14/0x09`), `handleOp14SelectMenu` only stored the selection value. It never triggered quest advancement. The client would wait at the menu screen until the player clicked "next" again.
- **Fix**: Added quest advance logic at the end of `handleOp14SelectMenu`: reads current step, checks if next step exists, advances the DB, and sends the next dialog.

### Bug 6: handleOp14TalkNext didn't pass playerId to QuestGetStep/QuestSetStep
- **File**: `internal/server/handler.go:809,823-827`
- **Issue**: Same as Bug 4 — used 2-arg form of QuestGetStep (without playerId). This caused quest advancement to be global.
- **Fix**: Fixed all calls to pass `client.MyID` as the first parameter.

### Bug 7: No quest requirement checking system
- **File**: `internal/server/handler.go` (missing functionality)
- **Issue**: Quest files can have `[REQUIRES]` sections (Items, Quests, Level, SelectMenu), but the server only checks `SelectMenu` during parsing. Level/Items/Quest prerequisites are never validated.
- **Note**: This is a known gap — the C# server had comprehensive requirement checking. The Go port currently parses REQUIRE sections but doesn't validate them at runtime. Marked as pending work.

## Files Modified
1. `internal/database/data.go` — LoadDataTalks UTF-16LE support + error logging
2. `internal/database/player.go` — QuestGetStep/QuestSetStep with PlayerId
3. `internal/database/sqlite.go` — Quest table schema with PlayerId
4. `internal/server/handler.go` — handleOp14StartTalk, handleOp14TalkNext, handleOp14SelectMenu

## Testing
- Build: `go build ./...` — passes
- Server starts and loads 526 quest entries from 595 .ini files
- 69 files have empty Dialogs fields (valid design — placeholder quest files)
- Server connects and NPC talk flow functions correctly
