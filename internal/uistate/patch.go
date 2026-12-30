package uistate

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"

	"opensidervscode/internal/paths"
)

// loadIndex reads a workspace index without hydrating session bodies. Incremental
// uploads only need metadata and hashes for untouched sessions; reading a 50MB
// transcript just to skip rewriting it would defeat the patch path.
func loadIndex(path string) (map[string]any, map[string]string, bool, error) {
	state, ok := readMap(path)
	if !ok {
		return nil, nil, false, nil
	}
	if hasInlineBodies(state) {
		loaded, hashes, err := loadSplit(path)
		return loaded, hashes, true, err
	}
	return state, indexHashes(state), false, nil
}

// SavePatch merges a panel patch (full settings + only changed sessions) into the
// on-disk workspace index without hydrating or hashing every untouched transcript.
func SavePatch(state map[string]any) error {
	order := stringSlice(state["sessionOrder"])
	workspaceIncoming, globalIncoming := Split(state)
	for _, key := range []string{"patch", "checkpoint", "sessionOrder"} {
		delete(workspaceIncoming, key)
		delete(globalIncoming, key)
	}
	if err := saveMerged(paths.GlobalStatePath(), globalIncoming, MergeGlobal); err != nil {
		return err
	}
	target := paths.WorkspaceUIStatePath()
	if target == "" {
		return nil
	}
	if err := writeWorkspaceMeta(); err != nil {
		return err
	}
	unlock, err := lockBucket(filepath.Dir(target))
	if err != nil {
		return err
	}
	defer unlock()
	base, hashes, hydrated, err := loadIndex(target)
	if err != nil {
		return err
	}
	if hydrated {
		merged := workspaceIncoming
		if base != nil {
			merged = MergeWorkspace(base, workspaceIncoming)
		}
		reorderSessions(merged, order)
		return writeSplit(target, merged, hashes)
	}
	return writeIndexPatch(target, base, hashes, workspaceIncoming, order)
}

func writeIndexPatch(target string, base map[string]any, hashes map[string]string, incoming map[string]any, order []string) error {
	if base == nil {
		base = map[string]any{}
	}
	baseSessions := sessionList(base["sessions"])
	incomingSessions := sessionList(incoming["sessions"])
	baseByID := make(map[string]map[string]any, len(baseSessions))
	for _, session := range baseSessions {
		if id := str(session["id"]); id != "" {
			baseByID[id] = session
		}
	}
	incomingByID := make(map[string]map[string]any, len(incomingSessions))
	for _, session := range incomingSessions {
		if id := str(session["id"]); id != "" {
			incomingByID[id] = session
		}
	}
	ids := make([]string, 0, len(baseSessions)+len(incomingSessions))
	addID := func(id string) {
		if id != "" && !containsID(ids, id) {
			ids = append(ids, id)
		}
	}
	// The writing window's order is authoritative for everything it knows about; sessions
	// only another window knows about follow in their existing order.
	for _, id := range order {
		if _, inIncoming := incomingByID[id]; inIncoming {
			addID(id)
		} else if _, inBase := baseByID[id]; inBase {
			addID(id)
		}
	}
	for _, session := range baseSessions {
		addID(str(session["id"]))
	}
	for _, session := range incomingSessions {
		addID(str(session["id"]))
	}

	graves := mergeTombstones(base["deletedSessions"], incoming["deletedSessions"])
	out := make([]any, 0, len(ids))
	keep := map[string]bool{}
	keepBase := func(session map[string]any) {
		out = append(out, session)
		if id := str(session["id"]); id != "" {
			if file, ok := sessionFile(target, id); ok && fileExists(file) {
				keep[filepath.Base(file)] = true
			}
		}
	}
	for _, id := range ids {
		incomingSession, inIncoming := incomingByID[id]
		baseSession, inBase := baseByID[id]
		winner := incomingSession
		useIncoming := true
		if inIncoming && inBase && newer(baseSession, incomingSession) {
			winner = baseSession
			useIncoming = false
		} else if !inIncoming && inBase {
			winner = baseSession
			useIncoming = false
		}
		if winner == nil || buried(winner, graves[id]) {
			continue
		}
		if useIncoming {
			if err := appendIncomingSession(&out, keep, target, winner, hashes[id]); err != nil {
				return err
			}
			continue
		}
		keepBase(winner)
	}
	merged := map[string]any{}
	for key, value := range base {
		merged[key] = value
	}
	for key, value := range incoming {
		if key == "sessions" || key == "deletedSessions" || key == "patch" || key == "checkpoint" || key == "sessionOrder" {
			continue
		}
		merged[key] = value
	}
	merged["sessions"] = out
	if pruned := pruneTombstones(graves); len(pruned) > 0 {
		merged["deletedSessions"] = pruned
	} else {
		delete(merged, "deletedSessions")
	}
	if _, ok := merged["version"]; !ok {
		merged["version"] = float64(1)
	}
	raw, err := json.MarshalIndent(merged, "", "  ")
	if err != nil {
		return err
	}
	if err := writeAtomic(target, append(raw, '\n')); err != nil {
		return err
	}
	removeOrphans(target, keep)
	return nil
}

func appendIncomingSession(out *[]any, keep map[string]bool, path string, session map[string]any, prevHash string) error {
	id := str(session["id"])
	meta, body := splitSession(session)
	file, hasFile := sessionFile(path, id)
	if archived(session) {
		if prevHash == "" {
			prevHash = str(meta["bodyHash"])
		}
		if prevHash != "" {
			meta["bodyHash"] = prevHash
		}
		*out = append(*out, meta)
		if hasFile && fileExists(file) {
			keep[filepath.Base(file)] = true
		}
		return nil
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	sum := sha256.Sum256(raw)
	hash := hex.EncodeToString(sum[:])
	meta["bodyHash"] = hash
	if hasFile {
		if prevHash != hash || !fileExists(file) {
			if err := writeAtomic(file, raw); err != nil {
				return err
			}
		}
		keep[filepath.Base(file)] = true
	}
	*out = append(*out, meta)
	return nil
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func stringSlice(value any) []string {
	items, ok := value.([]any)
	if !ok {
		if strings, ok := value.([]string); ok {
			return strings
		}
		return nil
	}
	out := make([]string, 0, len(items))
	for _, item := range items {
		if id := str(item); id != "" {
			out = append(out, id)
		}
	}
	return out
}

func containsID(items []string, wanted string) bool {
	for _, item := range items {
		if item == wanted {
			return true
		}
	}
	return false
}

func reorderSessions(state map[string]any, order []string) {
	if len(order) == 0 {
		return
	}
	sessions := sessionList(state["sessions"])
	byID := make(map[string]map[string]any, len(sessions))
	for _, session := range sessions {
		if id := str(session["id"]); id != "" {
			byID[id] = session
		}
	}
	seen := map[string]bool{}
	out := make([]any, 0, len(sessions))
	for _, id := range order {
		if session, ok := byID[id]; ok && !seen[id] {
			seen[id] = true
			out = append(out, session)
		}
	}
	for _, session := range sessions {
		id := str(session["id"])
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, session)
	}
	state["sessions"] = out
}
