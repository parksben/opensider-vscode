package uistate

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"opensidervscode/internal/paths"
)

func session(id, updatedAt string, messages int) map[string]any {
	list := make([]any, messages)
	for i := range list {
		list[i] = map[string]any{"role": "user"}
	}
	return map[string]any{"id": id, "updatedAt": updatedAt, "messages": list}
}

func ids(raw any) []string {
	var out []string
	for _, item := range sessionList(raw) {
		out = append(out, str(item["id"]))
	}
	return out
}

func TestBucketNameIsStableAndReadable(t *testing.T) {
	alpha := paths.BucketName("/Users/me/projects/alpha", "alpha")
	if alpha != paths.BucketName("/Users/me/projects/alpha", "alpha") {
		t.Fatal("bucket name is not deterministic")
	}
	if alpha == paths.BucketName("/Users/me/projects/beta", "beta") {
		t.Fatal("two workspaces share a bucket")
	}
	if !strings.HasPrefix(alpha, "alpha-") {
		t.Fatalf("bucket name is not human-readable: %q", alpha)
	}
	if paths.BucketName("/Users/me/projects/alpha/", "alpha") != alpha {
		t.Fatal("a trailing separator changes the bucket")
	}
	if paths.BucketName("", "") != "" {
		t.Fatal("a folder-less window must not get a bucket")
	}
	// A project named only in CJK has no safe short form; the hash still separates it.
	cjk := paths.BucketName("/Users/me/项目", "项目")
	if !strings.HasPrefix(cjk, "workspace-") {
		t.Fatalf("non-ascii name should fall back to a plain slug: %q", cjk)
	}
	if cjk == paths.BucketName("/Users/me/其他", "其他") {
		t.Fatal("two non-ascii workspaces collided")
	}
}

func TestSplitPutsSessionsInTheWorkspaceAndPrefsInGlobal(t *testing.T) {
	workspace, global := Split(map[string]any{
		"version":            float64(1),
		"sessions":           []any{session("a", "2026-01-01T00:00:00Z", 1)},
		"selectedId":         "a",
		"agentMode":          "unattended",
		"theme":              "dark",
		"locale":             "zh",
		"activeTab":          "agent",
		"drawerPinned":       true,
		"selectedProviderId": "cursor",
	})
	for _, key := range []string{"sessions", "selectedId", "agentMode"} {
		if _, ok := workspace[key]; !ok {
			t.Fatalf("%s must be per-workspace", key)
		}
		if _, ok := global[key]; ok {
			t.Fatalf("%s leaked into the global file", key)
		}
	}
	for _, key := range []string{"theme", "locale", "activeTab", "drawerPinned", "selectedProviderId"} {
		if _, ok := global[key]; !ok {
			t.Fatalf("%s must be global", key)
		}
		if _, ok := workspace[key]; ok {
			t.Fatalf("%s leaked into the workspace bucket", key)
		}
	}
	if global["version"] == nil {
		t.Fatal("the global half needs its own envelope to be readable alone")
	}
}

func TestMergeWorkspaceKeepsBothWindowsSessions(t *testing.T) {
	onDisk := map[string]any{"sessions": []any{session("shared", "2026-01-01T00:00:00Z", 1), session("fromB", "2026-01-02T00:00:00Z", 2)}}
	fromA := map[string]any{"sessions": []any{session("shared", "2026-01-01T00:00:00Z", 1), session("fromA", "2026-01-03T00:00:00Z", 3)}}

	got := ids(MergeWorkspace(onDisk, fromA)["sessions"])
	want := map[string]bool{"shared": true, "fromA": true, "fromB": true}
	if len(got) != 3 {
		t.Fatalf("expected all three sessions, got %v", got)
	}
	for _, id := range got {
		if !want[id] {
			t.Fatalf("unexpected session %q in %v", id, got)
		}
	}
}

func TestMergeWorkspacePrefersTheNewerCopy(t *testing.T) {
	onDisk := map[string]any{"sessions": []any{session("s", "2026-01-05T00:00:00Z", 9)}}
	stale := map[string]any{"sessions": []any{session("s", "2026-01-01T00:00:00Z", 1)}}

	merged := sessionList(MergeWorkspace(onDisk, stale)["sessions"])
	if len(merged) != 1 {
		t.Fatalf("expected one session, got %d", len(merged))
	}
	if got := len(merged[0]["messages"].([]any)); got != 9 {
		t.Fatalf("a stale window overwrote a newer session: %d messages", got)
	}
}

func TestMergeWorkspaceHonoursTombstones(t *testing.T) {
	// Window B still holds the session A just deleted. Without the tombstone B's next
	// save would resurrect it.
	stale := map[string]any{"sessions": []any{session("doomed", "2026-01-01T00:00:00Z", 1)}}
	afterDelete := map[string]any{
		"sessions":        []any{},
		"deletedSessions": map[string]any{"doomed": "2026-01-02T00:00:00Z"},
	}

	merged := MergeWorkspace(stale, afterDelete)
	if got := ids(merged["sessions"]); len(got) != 0 {
		t.Fatalf("deleted session came back: %v", got)
	}

	// But a session edited *after* the delete is a new intent and must survive.
	revived := map[string]any{"sessions": []any{session("doomed", "2026-01-03T00:00:00Z", 4)}}
	if got := ids(MergeWorkspace(merged, revived)["sessions"]); len(got) != 1 {
		t.Fatalf("a session newer than its tombstone was wrongly buried: %v", got)
	}
}

func TestMergeGlobalMergesProviderMapsPerKey(t *testing.T) {
	onDisk := map[string]any{"theme": "dark", "selectedModelByProvider": map[string]any{"claude": "opus"}}
	incoming := map[string]any{"theme": "light", "selectedModelByProvider": map[string]any{"cursor": "auto"}}

	merged := MergeGlobal(onDisk, incoming)
	if merged["theme"] != "light" {
		t.Fatal("a scalar preference should be last-write-wins")
	}
	models := merged["selectedModelByProvider"].(map[string]any)
	if models["claude"] != "opus" || models["cursor"] != "auto" {
		t.Fatalf("provider map lost an entry: %v", models)
	}
}

// scratchHome points every paths.* helper at a temp directory. The real
// ~/.opensider-vscode must never be touched by a test.
func scratchHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Cleanup(func() { paths.SetWorkspace("", "", "") })
	return home
}

func TestMigrationLandsInExactlyOneBucket(t *testing.T) {
	home := scratchHome(t)
	sidebar := filepath.Join(home, ".opensider-vscode")
	if err := os.MkdirAll(sidebar, 0o755); err != nil {
		t.Fatal(err)
	}
	legacy := filepath.Join(sidebar, "ui-state.json")
	original := map[string]any{
		"version":  float64(1),
		"theme":    "dark",
		"locale":   "zh",
		"sessions": []any{session("real", "2026-01-01T00:00:00Z", 2)},
	}
	raw, _ := json.Marshal(original)
	if err := os.WriteFile(legacy, raw, 0o644); err != nil {
		t.Fatal(err)
	}

	// First window: workspace "alpha" opens and claims the legacy state.
	paths.SetWorkspace(filepath.Join(home, "alpha"), filepath.Join(home, "alpha"), "alpha")
	Migrate()

	alphaState, ok := Load()
	if !ok {
		t.Fatal("alpha cannot read the migrated state")
	}
	if got := ids(alphaState["sessions"]); len(got) != 1 || got[0] != "real" {
		t.Fatalf("the session did not land in alpha: %v", got)
	}
	if alphaState["theme"] != "dark" || alphaState["locale"] != "zh" {
		t.Fatal("global preferences were lost in the migration")
	}
	if got := len(sessionList(alphaState["sessions"])[0]["messages"].([]any)); got != 2 {
		t.Fatalf("migrated session lost its messages: %d", got)
	}

	// Second window: a different workspace must NOT inherit the history.
	paths.SetWorkspace(filepath.Join(home, "beta"), filepath.Join(home, "beta"), "beta")
	Migrate()
	betaState, _ := Load()
	if got := ids(betaState["sessions"]); len(got) != 0 {
		t.Fatalf("history was duplicated into beta: %v", got)
	}
	if betaState["theme"] != "dark" {
		t.Fatal("beta should still share the global theme")
	}

	// The original file is backed up and consumed, never simply deleted.
	entries, _ := os.ReadDir(sidebar)
	var backup, migrated bool
	for _, entry := range entries {
		if strings.Contains(entry.Name(), "ui-state.json.backup-") {
			backup = true
		}
		if strings.Contains(entry.Name(), "ui-state.json.migrated-") {
			migrated = true
		}
	}
	if !backup {
		t.Fatal("the irreplaceable original was not backed up")
	}
	if !migrated {
		t.Fatal("the legacy file was not retired")
	}
	if _, err := os.Stat(legacy); err == nil {
		t.Fatal("the legacy file is still in place and would migrate again")
	}
}

func TestMigrationWaitsForAWorkspace(t *testing.T) {
	home := scratchHome(t)
	sidebar := filepath.Join(home, ".opensider-vscode")
	_ = os.MkdirAll(sidebar, 0o755)
	legacy := filepath.Join(sidebar, "ui-state.json")
	_ = os.WriteFile(legacy, []byte(`{"version":1,"sessions":[{"id":"real","updatedAt":"2026-01-01T00:00:00Z","messages":[{}]}]}`), 0o644)

	paths.SetWorkspace("", "", "")
	Migrate()

	if _, err := os.Stat(legacy); err != nil {
		t.Fatal("a folder-less window consumed the legacy file with nowhere to put it")
	}
}

func TestFolderlessWindowSavesPrefsButNoSessions(t *testing.T) {
	scratchHome(t)
	paths.SetWorkspace("", "", "")

	if err := Save(map[string]any{
		"version":  float64(1),
		"theme":    "light",
		"sessions": []any{session("ephemeral", "2026-01-01T00:00:00Z", 1)},
	}); err != nil {
		t.Fatal(err)
	}
	state, ok := Load()
	if !ok {
		t.Fatal("preferences should still persist without a folder")
	}
	if state["theme"] != "light" {
		t.Fatal("preference was not saved")
	}
	if got := ids(state["sessions"]); len(got) != 0 {
		t.Fatalf("a folder-less window persisted chat history: %v", got)
	}
}

func TestConcurrentSavesToTheSameWorkspaceLoseNothing(t *testing.T) {
	home := scratchHome(t)
	paths.SetWorkspace(filepath.Join(home, "shared"), filepath.Join(home, "shared"), "shared")

	const windows = 8
	const rounds = 10
	var wg sync.WaitGroup
	for w := 0; w < windows; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			for r := 0; r < rounds; r++ {
				id := "w" + string(rune('A'+w))
				_ = Save(map[string]any{
					"version":  float64(1),
					"sessions": []any{session(id, time.Now().UTC().Format(time.RFC3339Nano), r+1)},
				})
			}
		}(w)
	}
	wg.Wait()

	state, ok := Load()
	if !ok {
		t.Fatal("state file is unreadable after concurrent writes")
	}
	got := ids(state["sessions"])
	if len(got) != windows {
		t.Fatalf("expected %d sessions after concurrent writes, got %d: %v", windows, len(got), got)
	}
}

func TestSaveKeepsMessagesBesideTheIndex(t *testing.T) {
	home := scratchHome(t)
	paths.SetWorkspace(filepath.Join(home, "alpha"), filepath.Join(home, "alpha"), "alpha")

	if err := Save(map[string]any{
		"version":  float64(1),
		"sessions": []any{session("s1", "2026-01-02T00:00:00Z", 3)},
	}); err != nil {
		t.Fatal(err)
	}

	index := readIndex(t, paths.WorkspaceUIStatePath())
	stored := sessionList(index["sessions"])
	if len(stored) != 1 {
		t.Fatalf("index sessions: %d", len(stored))
	}
	if _, ok := stored[0]["messages"]; ok {
		t.Fatal("ui-state.json still carries messages")
	}
	if str(stored[0]["bodyHash"]) == "" {
		t.Fatal("index is missing the body hash used to skip unchanged writes")
	}

	body := readIndex(t, filepath.Join(filepath.Dir(paths.WorkspaceUIStatePath()), "sessions", "s1.json"))
	if got := len(body["messages"].([]any)); got != 3 {
		t.Fatalf("session file messages: %d", got)
	}

	loaded, ok := Load()
	if !ok {
		t.Fatal("load failed")
	}
	if got := len(sessionList(loaded["sessions"])[0]["messages"].([]any)); got != 3 {
		t.Fatalf("hydrated messages: %d", got)
	}
	if _, ok := sessionList(loaded["sessions"])[0]["bodyHash"]; ok {
		t.Fatal("body hash leaked into the state sent to the panel")
	}
}

func TestInlineHistoryIsBackedUpThenSplit(t *testing.T) {
	home := scratchHome(t)
	paths.SetWorkspace(filepath.Join(home, "alpha"), filepath.Join(home, "alpha"), "alpha")
	path := paths.WorkspaceUIStatePath()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(map[string]any{
		"version":  float64(1),
		"sessions": []any{session("legacy", "2026-01-01T00:00:00Z", 4)},
	})
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}

	loaded, ok := Load()
	if !ok {
		t.Fatal("load failed")
	}
	if got := len(sessionList(loaded["sessions"])[0]["messages"].([]any)); got != 4 {
		t.Fatalf("legacy messages did not come back: %d", got)
	}
	index := readIndex(t, path)
	if _, ok := sessionList(index["sessions"])[0]["messages"]; ok {
		t.Fatal("legacy file was not rewritten as an index")
	}
	entries, _ := os.ReadDir(filepath.Dir(path))
	var backup bool
	for _, entry := range entries {
		if strings.Contains(entry.Name(), "ui-state.json.sessions-backup-") {
			backup = true
		}
	}
	if !backup {
		t.Fatal("the inline history was not backed up before the split")
	}
}

func TestStaleSaveDoesNotClobberANewerTranscript(t *testing.T) {
	home := scratchHome(t)
	paths.SetWorkspace(filepath.Join(home, "alpha"), filepath.Join(home, "alpha"), "alpha")
	if err := Save(map[string]any{"version": float64(1), "sessions": []any{session("s", "2026-01-05T00:00:00Z", 9)}}); err != nil {
		t.Fatal(err)
	}
	if err := Save(map[string]any{"version": float64(1), "sessions": []any{session("s", "2026-01-01T00:00:00Z", 1)}}); err != nil {
		t.Fatal(err)
	}
	loaded, _ := Load()
	if got := len(sessionList(loaded["sessions"])[0]["messages"].([]any)); got != 9 {
		t.Fatalf("stale save overwrote the newer transcript: %d messages", got)
	}
}

func TestUnchangedTranscriptIsNotRewritten(t *testing.T) {
	home := scratchHome(t)
	paths.SetWorkspace(filepath.Join(home, "alpha"), filepath.Join(home, "alpha"), "alpha")
	state := map[string]any{"version": float64(1), "sessions": []any{session("s", "2026-01-05T00:00:00Z", 2)}}
	if err := Save(state); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(filepath.Dir(paths.WorkspaceUIStatePath()), "sessions", "s.json")
	info, err := os.Stat(file)
	if err != nil {
		t.Fatal(err)
	}
	old := info.ModTime()
	time.Sleep(20 * time.Millisecond)
	if err := Save(state); err != nil {
		t.Fatal(err)
	}
	info, err = os.Stat(file)
	if err != nil {
		t.Fatal(err)
	}
	if info.ModTime() != old {
		t.Fatal("an unchanged session file was rewritten")
	}
}

func TestDeletedSessionDropsItsFile(t *testing.T) {
	home := scratchHome(t)
	paths.SetWorkspace(filepath.Join(home, "alpha"), filepath.Join(home, "alpha"), "alpha")
	if err := Save(map[string]any{"version": float64(1), "sessions": []any{session("doomed", "2026-01-01T00:00:00Z", 1)}}); err != nil {
		t.Fatal(err)
	}
	if err := Save(map[string]any{
		"version":         float64(1),
		"sessions":        []any{},
		"deletedSessions": map[string]any{"doomed": "2026-01-02T00:00:00Z"},
	}); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(filepath.Dir(paths.WorkspaceUIStatePath()), "sessions", "doomed.json")
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Fatal("deleted session file is still on disk")
	}
}

func readIndex(t *testing.T, path string) map[string]any {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestArchiveSessionsKeepsTranscriptFiles(t *testing.T) {
	home := scratchHome(t)
	paths.SetWorkspace(filepath.Join(home, "project"), "project", "project")
	state := map[string]any{
		"version": 1,
		"sessions": []any{
			session("s1", "2026-01-01T00:00:00Z", 1),
			session("s2", "2026-01-02T00:00:00Z", 1),
		},
	}
	if err := Save(state); err != nil {
		t.Fatal(err)
	}
	path := paths.WorkspaceUIStatePath()
	file := filepath.Join(filepath.Dir(path), "sessions", "s1.json")
	before, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	// A session whose body never reached the disk must be refused, not archived.
	if err := os.Remove(filepath.Join(filepath.Dir(path), "sessions", "s2.json")); err != nil {
		t.Fatal(err)
	}

	archivedAt, archived, skipped, err := ArchiveSessions([]string{"s1", "s2"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if archivedAt == "" {
		t.Fatal("no archive timestamp")
	}
	if len(archived) != 1 || archived[0] != "s1" {
		t.Fatalf("archived = %v", archived)
	}
	if len(skipped) != 1 || skipped[0] != "s2" {
		t.Fatalf("skipped = %v", skipped)
	}

	got, ok := Load()
	if !ok {
		t.Fatal("load failed")
	}
	byID := map[string]map[string]any{}
	for _, item := range sessionList(got["sessions"]) {
		byID[str(item["id"])] = item
	}
	if str(byID["s1"]["archivedAt"]) != archivedAt {
		t.Fatal("s1 is not archived in the index")
	}
	if messages, _ := byID["s1"]["messages"].([]any); len(messages) != 0 {
		t.Fatalf("s1 body stayed in the index: %d messages", len(messages))
	}
	if str(byID["s2"]["archivedAt"]) != "" {
		t.Fatal("s2 was archived without a body file")
	}
	after, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != string(before) {
		t.Fatal("archiving overwrote the transcript file")
	}
	body, ok := ReadSessionBody("s1")
	if !ok {
		t.Fatal("archived body is not readable")
	}
	if messages, _ := body["messages"].([]any); len(messages) != 1 {
		t.Fatalf("archived body messages: %d", len(messages))
	}
}

func TestArchiveSessionsRefusesRunningSessions(t *testing.T) {
	home := scratchHome(t)
	paths.SetWorkspace(filepath.Join(home, "project"), "project", "project")
	state := map[string]any{
		"version": 1,
		"sessions": []any{
			map[string]any{
				"id":           "s1",
				"acpSessionId": "acp-1",
				"updatedAt":    "2026-01-01T00:00:00Z",
				"messages":     []any{map[string]any{"id": "m1", "role": "user"}},
			},
			session("s2", "2026-01-02T00:00:00Z", 1),
		},
	}
	if err := Save(state); err != nil {
		t.Fatal(err)
	}
	_, archived, skipped, err := ArchiveSessions([]string{"s1", "s2"}, map[string]bool{"acp-1": true})
	if err != nil {
		t.Fatal(err)
	}
	if len(skipped) != 1 || skipped[0] != "s1" {
		t.Fatalf("skipped = %v", skipped)
	}
	if len(archived) != 1 || archived[0] != "s2" {
		t.Fatalf("archived = %v", archived)
	}
}

func TestPatchUpdatesOnlyChangedSessions(t *testing.T) {
	home := scratchHome(t)
	paths.SetWorkspace(filepath.Join(home, "alpha"), filepath.Join(home, "alpha"), "alpha")
	initial := map[string]any{
		"version":    float64(1),
		"savedAt":    "first",
		"theme":      "dark",
		"locale":     "en",
		"selectedId": "a",
		"sessions": []any{
			map[string]any{"id": "a", "updatedAt": "2026-01-01T00:00:00Z", "messages": []any{map[string]any{"id": "old"}}},
			map[string]any{"id": "b", "updatedAt": "2026-01-01T00:00:00Z", "messages": []any{map[string]any{"id": "keep"}}},
		},
	}
	if err := Save(initial); err != nil {
		t.Fatal(err)
	}
	path := paths.WorkspaceUIStatePath()
	fileA := filepath.Join(filepath.Dir(path), "sessions", "a.json")
	fileB := filepath.Join(filepath.Dir(path), "sessions", "b.json")
	infoB, err := os.Stat(fileB)
	if err != nil {
		t.Fatal(err)
	}
	oldB := infoB.ModTime()
	time.Sleep(20 * time.Millisecond)
	patch := map[string]any{
		"patch":   true,
		"savedAt": "second",
		"theme":   "light",
		"locale":  "zh",
		"sessions": []any{
			map[string]any{"id": "a", "updatedAt": "2026-01-01T00:00:01Z", "messages": []any{map[string]any{"id": "new"}}},
		},
	}
	if err := Save(patch); err != nil {
		t.Fatal(err)
	}
	index := readIndex(t, path)
	if index["savedAt"] != "second" {
		t.Fatalf("savedAt was not patched: %v", index["savedAt"])
	}
	infoB, err = os.Stat(fileB)
	if err != nil {
		t.Fatal(err)
	}
	if !infoB.ModTime().Equal(oldB) {
		t.Fatal("an unchanged session file was rewritten by a patch")
	}
	bodyA := readIndex(t, fileA)
	if messages := bodyA["messages"].([]any); len(messages) != 1 || messages[0].(map[string]any)["id"] != "new" {
		t.Fatalf("changed session body not written: %v", bodyA["messages"])
	}
	got, ok := Load()
	if !ok {
		t.Fatal("missing state")
	}
	items := sessionList(got["sessions"])
	if len(items) != 2 {
		t.Fatalf("sessions after patch = %d", len(items))
	}
	if got["theme"] != "light" || got["locale"] != "zh" {
		t.Fatalf("global preferences were not patched: %v %v", got["theme"], got["locale"])
	}
	if bodyB := readIndex(t, fileB); bodyB["messages"].([]any)[0].(map[string]any)["id"] != "keep" {
		t.Fatal("unchanged session body lost")
	}

	// A tombstone removes the session through the patch path too.
	deletePatch := map[string]any{
		"patch":           true,
		"savedAt":         "third",
		"deletedSessions": map[string]any{"b": "2026-01-02T00:00:00Z"},
		"sessions":        []any{},
	}
	if err := Save(deletePatch); err != nil {
		t.Fatal(err)
	}
	got, _ = Load()
	if items := sessionList(got["sessions"]); len(items) != 1 || items[0]["id"] != "a" {
		t.Fatalf("tombstone did not remove b: %v", ids(got["sessions"]))
	}
}

func TestPatchPreservesSessionOrder(t *testing.T) {
	home := scratchHome(t)
	paths.SetWorkspace(filepath.Join(home, "alpha"), filepath.Join(home, "alpha"), "alpha")
	initial := map[string]any{
		"version": float64(1),
		"sessions": []any{
			map[string]any{"id": "a", "updatedAt": "2026-01-01T00:00:00Z", "messages": []any{}},
			map[string]any{"id": "b", "updatedAt": "2026-01-01T00:00:00Z", "messages": []any{}},
			map[string]any{"id": "c", "updatedAt": "2026-01-01T00:00:00Z", "messages": []any{}},
		},
	}
	if err := Save(initial); err != nil {
		t.Fatal(err)
	}
	// Simulate another window adding a session the patching panel has not seen.
	otherWindow := map[string]any{
		"version": float64(1),
		"sessions": []any{
			map[string]any{"id": "other", "updatedAt": "2026-01-01T00:00:00Z", "messages": []any{}},
		},
	}
	if err := Save(otherWindow); err != nil {
		t.Fatal(err)
	}
	patch := map[string]any{
		"patch":        true,
		"sessionOrder": []any{"c", "b", "a"},
		"sessions": []any{
			map[string]any{"id": "a", "updatedAt": "2026-01-01T00:00:02Z", "messages": []any{}},
		},
	}
	if err := Save(patch); err != nil {
		t.Fatal(err)
	}
	got, ok := Load()
	if !ok {
		t.Fatal("missing state")
	}
	if ordered := ids(got["sessions"]); len(ordered) != 4 || ordered[0] != "c" || ordered[1] != "b" || ordered[2] != "a" || ordered[3] != "other" {
		t.Fatalf("patch reordered sessions: %v", ordered)
	}
}
