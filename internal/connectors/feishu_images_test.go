package connectors

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"opensidervscode/internal/agentrun"
	"opensidervscode/internal/paths"
)

func writeWorkspaceImage(t *testing.T, workspace, relative string, data []byte) string {
	t.Helper()
	full := filepath.Join(workspace, filepath.FromSlash(relative))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, data, 0o644); err != nil {
		t.Fatal(err)
	}
	return full
}

func TestPrepareFeishuMarkdownEmbedsWorkspaceImagesAndSkipsCode(t *testing.T) {
	workspace := t.TempDir()
	writeWorkspaceImage(t, workspace, "outputs/chart.png", []byte("chart"))
	writeWorkspaceImage(t, workspace, "outputs/nested/报告 final.png", []byte("report"))
	writeWorkspaceImage(t, workspace, "browser/screenshots/shot_01.jpg", []byte("shot"))
	markdown := "Intro\n" +
		"![Chart](outputs/chart.png)\n" +
		"![Space](./outputs/nested/%E6%8A%A5%E5%91%8A%20final.png)\n" +
		"![Shot](browser/screenshots/shot_01.jpg)\n" +
		"```md\n![Code](outputs/chart.png)\n```\n" +
		"Inline `![Inline](outputs/chart.png)`\n" +
		"![Chart Again](outputs/chart.png)\n" +
		"![External](https://example.com/a.png)\n" +
		"![Missing](outputs/missing.png)"
	var mu sync.Mutex
	calls := map[string]int{}
	keys := map[string]string{
		"outputs/chart.png":               "img_chart",
		"outputs/nested/报告 final.png":     "img_report",
		"browser/screenshots/shot_01.jpg": "img_shot",
	}
	out := prepareFeishuMarkdownWithUploader("profile", workspace, markdown, func(_ string, root, relative string) (string, error) {
		if root != workspace {
			t.Errorf("workspace root = %q, want %q", root, workspace)
		}
		mu.Lock()
		calls[relative]++
		mu.Unlock()
		return keys[relative], nil
	})
	for relative, want := range map[string]int{
		"outputs/chart.png":               1,
		"outputs/nested/报告 final.png":     1,
		"browser/screenshots/shot_01.jpg": 1,
	} {
		if calls[relative] != want {
			t.Fatalf("upload calls for %q = %d, want %d (all=%v)", relative, calls[relative], want, calls)
		}
	}
	for _, want := range []string{
		"![Chart](img_chart)",
		"![Space](img_report)",
		"![Shot](img_shot)",
		"![Chart Again](img_chart)",
		"```md\n![Code](outputs/chart.png)\n```",
		"Inline `![Inline](outputs/chart.png)`",
		"![External](https://example.com/a.png)",
		"Missing",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("prepared markdown missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "![Missing](outputs/missing.png)") {
		t.Fatalf("missing local image must degrade to alt text:\n%s", out)
	}
}

func TestParseWorkspaceImageReference(t *testing.T) {
	accepted := map[string]string{
		"outputs/chart.png":               "outputs/chart.png",
		"./outputs/chart.png":             "outputs/chart.png",
		"browser/screenshots/shot_01.jpg": "browser/screenshots/shot_01.jpg",
		"outputs/a%20b.png":               "outputs/a b.png",
		"outputs\\nested\\chart.png":      "outputs/nested/chart.png",
		"outputs/chart.png?x=1#frag":      "outputs/chart.png",
		"OUTPUTS/Chart.PNG":               "OUTPUTS/Chart.PNG",
	}
	for input, want := range accepted {
		got, ok := parseWorkspaceImageReference(input)
		if !ok || got != want {
			t.Fatalf("parseWorkspaceImageReference(%q) = (%q, %v), want (%q, true)", input, got, ok, want)
		}
	}
	rejected := []string{
		"../secret.png",
		"outputs/../secret.png",
		"outputs/%2e%2e/secret.png",
		"/abs/outputs/chart.png",
		"C:/outputs/chart.png",
		"file:///outputs/chart.png",
		"https://example.com/a.png",
		"//example.com/a.png",
		"other/chart.png",
		"outputs/",
		"outputs/report.md",
		"outputs/%E0%A4%A",
	}
	for _, input := range rejected {
		if got, ok := parseWorkspaceImageReference(input); ok {
			t.Fatalf("parseWorkspaceImageReference(%q) = (%q, true), want rejected", input, got)
		}
	}
}

func TestValidateFeishuImageFileRejectsUnsafeFiles(t *testing.T) {
	workspace := t.TempDir()
	valid := writeWorkspaceImage(t, workspace, "outputs/chart.png", []byte("chart"))
	realValid, err := filepath.EvalSymlinks(valid)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := validateFeishuImageFile(workspace, "outputs/chart.png"); err != nil || got != realValid {
		t.Fatalf("validate valid image = (%q, %v), want %q", got, err, realValid)
	}
	if _, err := validateFeishuImageFile(workspace, "outputs/missing.png"); err == nil {
		t.Fatal("missing image must fail validation")
	}
	if err := os.MkdirAll(filepath.Join(workspace, "outputs", "dir.png"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := validateFeishuImageFile(workspace, "outputs/dir.png"); err == nil {
		t.Fatal("directory image path must fail validation")
	}
	empty := writeWorkspaceImage(t, workspace, "outputs/empty.png", nil)
	_ = empty
	if _, err := validateFeishuImageFile(workspace, "outputs/empty.png"); err == nil {
		t.Fatal("empty image must fail validation")
	}
	large := writeWorkspaceImage(t, workspace, "outputs/large.png", []byte("x"))
	file, err := os.OpenFile(large, os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	if err := file.Truncate(maxFeishuImageBytes + 1); err != nil {
		file.Close()
		t.Fatal(err)
	}
	_ = file.Close()
	if _, err := validateFeishuImageFile(workspace, "outputs/large.png"); err == nil {
		t.Fatal("oversized image must fail validation")
	}
	outsideDir := t.TempDir()
	outside := filepath.Join(outsideDir, "outside.png")
	if err := os.WriteFile(outside, []byte("outside"), 0o644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(workspace, "outputs", "escape.png")
	if err := os.Symlink(outside, link); err == nil {
		if _, err := validateFeishuImageFile(workspace, "outputs/escape.png"); err == nil {
			t.Fatal("symlink escaping workspace must fail validation")
		}
	}
}

func TestPrepareFeishuMarkdownCapsInlineImages(t *testing.T) {
	workspace := t.TempDir()
	var markdown strings.Builder
	for i := 0; i < maxFeishuInlineImages+1; i++ {
		name := "outputs/img" + string(rune('a'+i)) + ".png"
		writeWorkspaceImage(t, workspace, name, []byte("x"))
		markdown.WriteString("![Alt" + string(rune('a'+i)) + "](" + name + ")\n")
	}
	var uploads int32
	out := prepareFeishuMarkdownWithUploader("profile", workspace, markdown.String(), func(_, _, relative string) (string, error) {
		atomic.AddInt32(&uploads, 1)
		return "img_" + filepath.Base(relative), nil
	})
	if got := atomic.LoadInt32(&uploads); got != maxFeishuInlineImages {
		t.Fatalf("uploads = %d, want %d", got, maxFeishuInlineImages)
	}
	if strings.Contains(out, "img_imgk.png") || !strings.Contains(out, "Altk") {
		t.Fatalf("image beyond cap must degrade to alt text:\n%s", out)
	}
}

func TestUploadFeishuImageUsesWorkspaceCwd(t *testing.T) {
	setupTestHome(t)
	logPath, _ := installStubLarkCLI(t)
	t.Setenv("STUB_LARK_LOG_CWD", "1")
	workspace := t.TempDir()
	writeWorkspaceImage(t, workspace, "outputs/chart.png", []byte("chart"))
	key, err := UploadFeishuImage("opensider-test", workspace, "outputs/chart.png")
	if err != nil {
		t.Fatal(err)
	}
	if key != "img_test_1" {
		t.Fatalf("image_key = %q", key)
	}
	raw, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	realWorkspace, err := filepath.EvalSymlinks(workspace)
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	for _, want := range []string{
		"im images create",
		`--data {"image_type":"message"}`,
		"--file ./outputs/chart.png",
		"--as bot",
		"cwd=" + realWorkspace,
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("upload log missing %q:\n%s", want, text)
		}
	}
}

func TestFinishTaskEmbedsWorkspaceImagesAndPreservesJournal(t *testing.T) {
	setupTestHome(t)
	logPath, _ := installStubLarkCLI(t)
	t.Setenv("STUB_LARK_LOG_CWD", "1")
	store := NewStore()
	enabled := true
	if _, err := store.SaveBuiltin(IDFeishu, map[string]string{
		"profile": "opensider-test", "appId": "cli_test", "authMode": "managed",
		"ownerOpenId": "ou_owner", "ownerName": "Owner", "authorized": "1", "permissionsOk": "1",
	}, nil, nil, &enabled); err != nil {
		t.Fatal(err)
	}
	if err := SaveFeishuState(&FeishuState{OwnerOpenID: "ou_owner", MainChatID: "oc_main", Bindings: map[string]*FeishuBinding{}}); err != nil {
		t.Fatal(err)
	}
	workspace := t.TempDir()
	paths.SetWorkspace(workspace, workspace, "workspace")
	t.Cleanup(func() { paths.SetWorkspace("", "", "") })
	writeWorkspaceImage(t, workspace, "outputs/chart.png", []byte("chart"))
	d := NewDaemon()
	task := &chatTask{Kind: "main", SessionID: FeishuMainSessionID, MessageID: "om_user_1", ReplyToMessage: true, ReplyChatID: "oc_main", UserID: "ou_owner", Cwd: workspace}
	d.finishTask(task, "opensider-test", "Result ![Chart](outputs/chart.png)", agentrun.Result{})
	raw, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	realWorkspace, err := filepath.EvalSymlinks(workspace)
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	for _, want := range []string{
		"im images create",
		"--file ./outputs/chart.png",
		"+messages-reply",
		"![Chart](img_test_1)",
		"cwd=" + realWorkspace,
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("finishTask log missing %q:\n%s", want, text)
		}
	}
	events, err := ReadJournal(FeishuMainSessionID)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, event := range events {
		if event.Role == "assistant" && strings.Contains(event.Text, "![Chart](outputs/chart.png)") {
			found = true
			if strings.Contains(event.Text, "img_test_1") {
				t.Fatalf("journal must keep original markdown: %q", event.Text)
			}
		}
	}
	if !found {
		t.Fatalf("journal missing original image markdown: %#v", events)
	}
}

func TestFinishTaskDegradesImageUploadFailure(t *testing.T) {
	setupTestHome(t)
	logPath, _ := installStubLarkCLI(t)
	t.Setenv("STUB_LARK_FAIL_IMAGE", "1")
	store := NewStore()
	enabled := true
	if _, err := store.SaveBuiltin(IDFeishu, map[string]string{
		"profile": "opensider-test", "appId": "cli_test", "authMode": "managed",
		"ownerOpenId": "ou_owner", "ownerName": "Owner", "authorized": "1", "permissionsOk": "1",
	}, nil, nil, &enabled); err != nil {
		t.Fatal(err)
	}
	if err := SaveFeishuState(&FeishuState{OwnerOpenID: "ou_owner", MainChatID: "oc_main", Bindings: map[string]*FeishuBinding{}}); err != nil {
		t.Fatal(err)
	}
	workspace := t.TempDir()
	paths.SetWorkspace(workspace, workspace, "workspace")
	t.Cleanup(func() { paths.SetWorkspace("", "", "") })
	writeWorkspaceImage(t, workspace, "outputs/chart.png", []byte("chart"))
	d := NewDaemon()
	task := &chatTask{Kind: "main", SessionID: FeishuMainSessionID, MessageID: "om_user_2", ReplyToMessage: true, ReplyChatID: "oc_main", UserID: "ou_owner", Cwd: workspace}
	d.finishTask(task, "opensider-test", "Result ![Chart](outputs/chart.png)", agentrun.Result{})
	raw, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	if !strings.Contains(text, "im images create") || !strings.Contains(text, "+messages-reply") {
		t.Fatalf("expected upload attempt and reply send:\n%s", text)
	}
	if strings.Contains(text, "![Chart](img_test_1)") {
		t.Fatalf("failed upload must not embed image key:\n%s", text)
	}
	for _, line := range strings.Split(text, "\n") {
		if strings.Contains(line, "+messages-reply") {
			if !strings.Contains(line, "Result Chart") {
				t.Fatalf("fallback alt text missing in card: %s", line)
			}
			if strings.Contains(line, "outputs/chart.png") {
				t.Fatalf("card must not contain local image path: %s", line)
			}
		}
	}
}

func TestPushPanelReplyEmbedsImagesUsingProvidedWorkspace(t *testing.T) {
	setupTestHome(t)
	logPath, _ := installStubLarkCLI(t)
	t.Setenv("STUB_LARK_LOG_CWD", "1")
	store := NewStore()
	enabled := true
	if _, err := store.SaveBuiltin(IDFeishu, map[string]string{
		"profile": "opensider-test", "appId": "cli_test", "authMode": "managed",
		"ownerOpenId": "ou_owner", "ownerName": "Owner", "authorized": "1", "permissionsOk": "1",
	}, nil, nil, &enabled); err != nil {
		t.Fatal(err)
	}
	if err := SaveFeishuState(&FeishuState{
		OwnerOpenID: "ou_owner",
		Bindings: map[string]*FeishuBinding{
			"oc_group": {ChatID: "oc_group", SessionID: "s1", Origin: "session"},
		},
	}); err != nil {
		t.Fatal(err)
	}
	workspace := t.TempDir()
	writeWorkspaceImage(t, workspace, "browser/screenshots/shot_01.jpg", []byte("shot"))
	d := NewDaemon()
	result, err := d.pushPanelReplyWithWorkspace("s1", "hi", "See ![Shot](browser/screenshots/shot_01.jpg)", workspace)
	if err != nil {
		t.Fatal(err)
	}
	if result["chatId"] != "oc_group" {
		t.Fatalf("result = %#v", result)
	}
	raw, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	realWorkspace, err := filepath.EvalSymlinks(workspace)
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	for _, want := range []string{
		"im images create",
		"--file ./browser/screenshots/shot_01.jpg",
		"![Shot](img_test_1)",
		"cwd=" + realWorkspace,
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("pushPanelReply log missing %q:\n%s", want, text)
		}
	}
}

func TestPushPanelReplyUsesBindingCwdFallback(t *testing.T) {
	setupTestHome(t)
	logPath, _ := installStubLarkCLI(t)
	store := NewStore()
	enabled := true
	if _, err := store.SaveBuiltin(IDFeishu, map[string]string{
		"profile": "opensider-test", "appId": "cli_test", "authMode": "managed",
		"ownerOpenId": "ou_owner", "ownerName": "Owner", "authorized": "1", "permissionsOk": "1",
	}, nil, nil, &enabled); err != nil {
		t.Fatal(err)
	}
	workspace := t.TempDir()
	writeWorkspaceImage(t, workspace, "outputs/chart.png", []byte("chart"))
	if err := SaveFeishuState(&FeishuState{
		OwnerOpenID: "ou_owner",
		Bindings: map[string]*FeishuBinding{
			"oc_group": {ChatID: "oc_group", SessionID: "s2", Origin: "session", Cwd: workspace},
		},
	}); err != nil {
		t.Fatal(err)
	}
	d := NewDaemon()
	if _, err := d.pushPanelReply("s2", "hi", "![Chart](outputs/chart.png)"); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "![Chart](img_test_1)") {
		t.Fatalf("binding cwd fallback did not embed image:\n%s", raw)
	}
}
