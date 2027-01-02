package connectors

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func writeRawFeishuState(t *testing.T, state *FeishuState) {
	t.Helper()
	raw, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(feishuStatePath()), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(feishuStatePath(), raw, 0o600); err != nil {
		t.Fatal(err)
	}
}

func waitJournal(t *testing.T, sessionID string, count int) []JournalEvent {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for {
		events, err := ReadJournal(sessionID)
		if err == nil && len(events) >= count {
			return events
		}
		if time.Now().After(deadline) {
			t.Fatalf("journal %s has %d events, want %d: %#v", sessionID, len(events), count, events)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestPanelConversationRunsWithoutFeishu(t *testing.T) {
	setupTestHome(t)
	disableAllAgentsForTest(t)
	d := NewDaemon()

	result, err := d.submitPanelConversation(PanelConversationRequest{
		SessionID: "local-panel",
		MessageID: "u1",
		Text:      "hello panel",
		History: []JournalEvent{
			{Type: "message", ID: "h1", Role: "user", Text: "earlier question"},
			{Type: "message", ID: "h1-assistant", Role: "assistant", Text: "earlier answer"},
		},
	})
	if err != nil {
		t.Fatalf("panel conversation rejected without Feishu: %v", err)
	}
	if result["queued"] != false {
		t.Fatalf("first prompt should start immediately: %v", result)
	}
	events := waitJournal(t, "local-panel", 4)
	ids := map[string]string{}
	for _, event := range events {
		if event.Type == "message" {
			ids[event.ID] = event.Source
		}
	}
	for _, want := range []string{"h1", "h1-assistant", "u1", "u1-assistant"} {
		if _, ok := ids[want]; !ok {
			t.Fatalf("journal missing %q: %#v", want, events)
		}
	}
	if ids["u1"] != "plugin" || ids["u1-assistant"] != "plugin" {
		t.Fatalf("panel messages must be marked plugin-sourced: %#v", ids)
	}
}

func TestPanelConversationRevisionAndReset(t *testing.T) {
	setupTestHome(t)
	disableAllAgentsForTest(t)
	d := NewDaemon()

	if _, err := d.submitPanelConversation(PanelConversationRequest{SessionID: "local-rev", MessageID: "u1", Text: "one", Revision: 0}); err != nil {
		t.Fatal(err)
	}
	waitJournal(t, "local-rev", 2)
	// Wrong revision is rejected with the authoritative revision check.
	if _, err := d.submitPanelConversation(PanelConversationRequest{SessionID: "local-rev", MessageID: "u2", Text: "two", Revision: 5}); err == nil || !strings.Contains(err.Error(), "history changed") {
		t.Fatalf("stale revision accepted: %v", err)
	}
	// Reset bumps the revision once and replaces the branch.
	reset, err := d.submitPanelConversation(PanelConversationRequest{SessionID: "local-rev", Reset: true, MessageID: "", Revision: 0, History: []JournalEvent{{Type: "message", ID: "keep", Role: "user", Text: "kept"}}})
	if err != nil {
		t.Fatal(err)
	}
	if reset["revision"] != int64(1) {
		t.Fatalf("reset revision=%v", reset["revision"])
	}
	events, err := ReadJournal("local-rev")
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 || events[0].ID != "keep" {
		t.Fatalf("reset did not replace branch: %#v", events)
	}
	if _, err := d.submitPanelConversation(PanelConversationRequest{SessionID: "local-rev", MessageID: "u3", Text: "three", Revision: 1}); err != nil {
		t.Fatalf("post-reset prompt rejected: %v", err)
	}
}

func TestPanelConversationCancelDropsQueue(t *testing.T) {
	setupTestHome(t)
	d := NewDaemon()
	ctx, active := d.beginActiveTaskFor("local-cancel", "local-cancel", "m-active", d.ctx)
	q := d.queueFor("local-cancel")
	q.mu.Lock()
	q.running = true
	q.items = []*chatTask{{Kind: "panel", ChatID: "local-cancel", SessionID: "local-cancel", MessageID: "m-queued"}}
	q.mu.Unlock()
	cancelled := false
	go func() {
		<-ctx.Done()
		cancelled = true
		d.endActiveTask("local-cancel", active)
	}()

	result := d.cancelConversation("local-cancel", "", nil, 2000)
	if result["cancelled"] != true || result["droppedQueued"] != 1 {
		t.Fatalf("cancel result: %v", result)
	}
	deadline := time.Now().Add(2 * time.Second)
	for !cancelled && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if !cancelled {
		t.Fatal("panel active task was not cancelled")
	}
}

func TestPanelConversationDuplicateDeliveryIsIdempotent(t *testing.T) {
	setupTestHome(t)
	disableAllAgentsForTest(t)
	d := NewDaemon()
	// Hold the queue so the first task stays queued while the duplicate arrives.
	q := d.queueFor("local-dup")
	q.mu.Lock()
	q.running = true
	q.mu.Unlock()
	req := PanelConversationRequest{SessionID: "local-dup", MessageID: "dup-1", Text: "hello"}
	first, err := d.submitPanelConversation(req)
	if err != nil {
		t.Fatal(err)
	}
	if first["queued"] != true {
		t.Fatalf("first prompt should queue behind the busy turn: %v", first)
	}
	second, err := d.submitPanelConversation(req)
	if err != nil {
		t.Fatal(err)
	}
	if second["duplicate"] != true {
		t.Fatalf("duplicate delivery was not recognised: %v", second)
	}
	q.mu.Lock()
	items := len(q.items)
	q.running = false
	q.items = nil
	q.mu.Unlock()
	if items != 1 {
		t.Fatalf("duplicate queued %d tasks, want 1", items)
	}
}

func TestPanelChannelPromptDoesNotJournalUserMessage(t *testing.T) {
	setupTestHome(t)
	disableAllAgentsForTest(t)
	d := NewDaemon()
	if err := AppendJournal("local-channel", JournalEvent{Type: "message", ID: "u1", Role: "user", Text: "earlier"}); err != nil {
		t.Fatal(err)
	}
	if err := AppendJournal("local-channel", JournalEvent{Type: "message", ID: "u1-assistant", Role: "assistant", Text: "answer"}); err != nil {
		t.Fatal(err)
	}
	if _, err := d.submitPanelConversation(PanelConversationRequest{
		SessionID: "local-channel", MessageID: "nudge-1", Text: "continue", Channel: true,
	}); err != nil {
		t.Fatal(err)
	}
	events := waitJournal(t, "local-channel", 3)
	for _, event := range events {
		if event.ID == "nudge-1" {
			t.Fatalf("channel prompt leaked into the journal: %#v", events)
		}
	}
	if events[len(events)-1].ID != "nudge-1-assistant" {
		t.Fatalf("channel turn did not journal its reply: %#v", events)
	}
}

func TestEffectiveConversationRevisionNormalizesLegacyBinding(t *testing.T) {
	setupTestHome(t)
	writeRawFeishuState(t, &FeishuState{
		MainHistoryRevision: 2,
		PanelRevisions:      map[string]int64{"bound": 5, "panel": 3, "external-session": 4, "newer": 2},
		Bindings: map[string]*FeishuBinding{
			"chat-bound":    {ChatID: "chat-bound", SessionID: "bound", Origin: "session"},
			"chat-external": {ChatID: "chat-external", SessionID: "external-session", Origin: "external"},
			"chat-newer":    {ChatID: "chat-newer", SessionID: "newer", Origin: "bridge", HistoryRevision: 7},
		},
	})
	state, err := LoadFeishuState()
	if err != nil {
		t.Fatal(err)
	}
	if got := BindingByChat(state, "chat-bound").HistoryRevision; got != 5 {
		t.Fatalf("legacy binding revision = %d, want 5", got)
	}
	if got := BindingByChat(state, "chat-external").HistoryRevision; got != 0 {
		t.Fatalf("external binding revision = %d, want untouched 0", got)
	}
	if got := BindingByChat(state, "chat-newer").HistoryRevision; got != 7 {
		t.Fatalf("newer binding revision = %d, want 7", got)
	}
	if state.PanelRevisions["bound"] != 5 || state.MainHistoryRevision != 2 {
		t.Fatalf("normalization dropped existing revisions: %#v", state)
	}
	want := map[string]int64{
		FeishuMainSessionID: 2,
		"bound":             5,
		"panel":             3,
		"external-session":  0,
		"newer":             7,
	}
	for sessionID, expected := range want {
		if got := EffectiveConversationRevision(state, sessionID); got != expected {
			t.Fatalf("effective revision for %s = %d, want %d", sessionID, got, expected)
		}
	}
	if err := SaveFeishuState(state); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(feishuStatePath())
	if err != nil {
		t.Fatal(err)
	}
	var saved FeishuState
	if err := json.Unmarshal(raw, &saved); err != nil {
		t.Fatal(err)
	}
	if saved.Bindings["chat-bound"].HistoryRevision != 5 || saved.PanelRevisions["bound"] != 5 {
		t.Fatalf("normalized revision was not persisted: %#v", saved)
	}
	reloaded, err := LoadFeishuState()
	if err != nil {
		t.Fatal(err)
	}
	if err := SaveFeishuState(reloaded); err != nil {
		t.Fatal(err)
	}
	rawAgain, err := os.ReadFile(feishuStatePath())
	if err != nil {
		t.Fatal(err)
	}
	if string(rawAgain) != string(raw) {
		t.Fatalf("normalization is not idempotent:\nfirst=%s\nsecond=%s", raw, rawAgain)
	}
}

func TestPanelConversationSendAfterLegacyBindingRevisionMismatch(t *testing.T) {
	setupTestHome(t)
	disableAllAgentsForTest(t)
	d := NewDaemon()
	for i := int64(0); i < 5; i++ {
		result, err := d.submitPanelConversation(PanelConversationRequest{
			SessionID: "legacy-rev",
			Reset:     true,
			Revision:  i,
			History:   []JournalEvent{{Type: "message", ID: "seed", Role: "user", Text: "kept"}},
		})
		if err != nil {
			t.Fatalf("reset %d: %v", i, err)
		}
		if result["revision"] != i+1 {
			t.Fatalf("reset %d revision = %v", i, result["revision"])
		}
	}
	state, err := LoadFeishuState()
	if err != nil {
		t.Fatal(err)
	}
	if state.PanelRevisions["legacy-rev"] != 5 {
		t.Fatalf("panel revision = %d, want 5", state.PanelRevisions["legacy-rev"])
	}
	// Simulate a binding created by an older build after the panel branch had reset to 5.
	state.Bindings["chat-legacy"] = &FeishuBinding{ChatID: "chat-legacy", SessionID: "legacy-rev", Origin: "session", Name: "Legacy", MemberCount: 1}
	writeRawFeishuState(t, state)

	if _, err := d.submitPanelConversation(PanelConversationRequest{SessionID: "legacy-rev", MessageID: "u-wrong", Text: "wrong", Revision: 4}); err == nil || !strings.Contains(err.Error(), "history changed") {
		t.Fatalf("wrong revision accepted: %v", err)
	}
	q := d.queueFor("chat-legacy")
	q.mu.Lock()
	q.running = true
	q.mu.Unlock()
	result, err := d.submitPanelConversation(PanelConversationRequest{SessionID: "legacy-rev", MessageID: "u-send", Text: "after binding", Revision: 5})
	if err != nil {
		t.Fatalf("panel send after legacy binding rejected: %v", err)
	}
	if result["revision"] != int64(5) || result["queued"] != true {
		t.Fatalf("unexpected send result: %#v", result)
	}
	if got := d.conversationRevision("legacy-rev"); got != 5 {
		t.Fatalf("conversation revision = %d, want 5", got)
	}
	events, err := ReadJournal("legacy-rev")
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 || events[0].ID != "seed" {
		t.Fatalf("panel history was lost after binding: %#v", events)
	}
	q.mu.Lock()
	q.running = false
	q.items = nil
	q.mu.Unlock()
	reset, err := d.submitPanelConversation(PanelConversationRequest{
		SessionID: "legacy-rev",
		Reset:     true,
		Revision:  5,
		History:   []JournalEvent{{Type: "message", ID: "seed-2", Role: "user", Text: "new branch"}},
	})
	if err != nil {
		t.Fatalf("post-binding reset rejected: %v", err)
	}
	if reset["revision"] != int64(6) {
		t.Fatalf("reset revision = %v, want 6", reset["revision"])
	}
	reloaded, err := LoadFeishuState()
	if err != nil {
		t.Fatal(err)
	}
	if got := BindingByChat(reloaded, "chat-legacy").HistoryRevision; got != 6 {
		t.Fatalf("persisted binding revision = %d, want 6", got)
	}
	if reloaded.PanelRevisions["legacy-rev"] != 5 {
		t.Fatalf("panel revision should be preserved, got %d", reloaded.PanelRevisions["legacy-rev"])
	}
	if got := EffectiveConversationRevision(reloaded, "legacy-rev"); got != 6 {
		t.Fatalf("effective revision after reset = %d, want 6", got)
	}
}
