package manager

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func runTestHook(t *testing.T, configDir string, payload map[string]any) map[string]any {
	t.Helper()
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	outBytes, err := evalGuardHook(raw, loadGuardConfig(configDir), configDir)
	if err != nil {
		t.Fatal(err)
	}
	var out map[string]any
	if err := json.Unmarshal(outBytes, &out); err != nil {
		t.Fatalf("invalid hook JSON %q: %v", string(outBytes), err)
	}
	return out
}

func TestModelRoutingGuardSuite(t *testing.T) {
	tmp := t.TempDir()
	cfgDir := filepath.Join(tmp, "config")
	if err := saveGuardConfig(cfgDir, defaultGuardConfig()); err != nil {
		t.Fatal(err)
	}

	neonTx := filepath.Join(tmp, "neon.jsonl")
	heliumTx := filepath.Join(tmp, "helium.jsonl")
	if err := os.WriteFile(neonTx, []byte(`{"model":"gemini-4-neon-high"}`+"\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(heliumTx, []byte(`{"model":"gemini-helium-tiered-xhigh"}`+"\n"), 0644); err != nil {
		t.Fatal(err)
	}

	withBase := func(conv, tx, model, userMsg, event string, extra map[string]any) map[string]any {
		m := map[string]any{
			"conversationId":        conv,
			"artifactDirectoryPath": tmp,
			"transcriptPath":        tx,
			"modelName":             model,
			"lastUserInput":         userMsg,
			"hookEventName":         event,
		}
		for k, v := range extra {
			m[k] = v
		}
		return m
	}

	// 1. invoke_subagent: "pro", omitted, browser omitted, Helium, Orchestrator (Carbon)
	subPro := runTestHook(t, cfgDir, withBase("verify-conv-1", neonTx, "gemini-4-neon-high", "Run verification", "PreToolUse", map[string]any{
		"toolCall": map[string]any{"id": "1", "name": "invoke_subagent", "args": map[string]any{"TypeName": "self", "Model": "pro"}},
	}))
	if subPro["decision"] != "allow" || child(subPro, "overwrite")["Model"] != "Gemini Neon (High)" {
		t.Fatalf("subPro mismatch: %#v", subPro)
	}

	subOmitted := runTestHook(t, cfgDir, withBase("verify-conv-1", neonTx, "gemini-4-neon-high", "Run verification", "PreToolUse", map[string]any{
		"toolCall": map[string]any{"id": "2", "name": "invoke_subagent", "args": map[string]any{"TypeName": "self"}},
	}))
	if child(subOmitted, "overwrite")["Model"] != "Gemini Neon (High)" {
		t.Fatalf("subOmitted mismatch: %#v", subOmitted)
	}

	subBrowser := runTestHook(t, cfgDir, withBase("verify-conv-1", neonTx, "gemini-4-neon-high", "Run verification", "PreToolUse", map[string]any{
		"toolCall": map[string]any{"id": "2b", "name": "invoke_subagent", "args": map[string]any{"TypeName": "browser"}},
	}))
	if child(subBrowser, "overwrite")["Model"] != "flash" {
		t.Fatalf("subBrowser mismatch: %#v", subBrowser)
	}

	subHelium := runTestHook(t, cfgDir, withBase("verify-conv-1", neonTx, "gemini-4-neon-high", "Run verification", "PreToolUse", map[string]any{
		"toolCall": map[string]any{"id": "3", "name": "invoke_subagent", "args": map[string]any{"TypeName": "self", "Model": "Gemini Helium (XHigh)"}},
	}))
	if child(subHelium, "overwrite")["Model"] != "Gemini Neon (High)" {
		t.Fatalf("subHelium mismatch: %#v", subHelium)
	}

	orchCarbon := runTestHook(t, cfgDir, withBase("verify-conv-1", neonTx, "gemini-4-neon-high", "Run verification", "PreToolUse", map[string]any{
		"toolCall": map[string]any{"id": "4", "name": "invoke_subagent", "args": map[string]any{"TypeName": "self", "Model": "Orchestrator (Carbon)"}},
	}))
	if child(orchCarbon, "overwrite")["Model"] != "Orchestrator (Neon)" {
		t.Fatalf("orchCarbon mismatch: %#v", orchCarbon)
	}

	// 2. swarm: add omitted, model "pro"
	swarmOmitted := runTestHook(t, cfgDir, withBase("verify-conv-1", neonTx, "gemini-4-neon-high", "Run verification", "PreToolUse", map[string]any{
		"toolCall": map[string]any{"id": "5", "name": "swarm", "args": map[string]any{"action": "add", "name": "worker-1", "brief": "test"}},
	}))
	if child(swarmOmitted, "overwrite")["model"] != "gemini-4-neon-high" {
		t.Fatalf("swarmOmitted mismatch: %#v", swarmOmitted)
	}

	swarmPro := runTestHook(t, cfgDir, withBase("verify-conv-1", neonTx, "gemini-4-neon-high", "Run verification", "PreToolUse", map[string]any{
		"toolCall": map[string]any{"id": "6", "name": "swarm", "args": map[string]any{"action": "model", "name": "worker-1", "model": "pro"}},
	}))
	if child(swarmPro, "overwrite")["model"] != "gemini-4-neon-high" {
		t.Fatalf("swarmPro mismatch: %#v", swarmPro)
	}

	// 3. run_workflow: inline "pro" rewrite, unverified inherit deny
	wfPro := runTestHook(t, cfgDir, withBase("verify-conv-1", neonTx, "gemini-4-neon-high", "Run verification", "PreToolUse", map[string]any{
		"toolCall": map[string]any{"id": "7", "name": "run_workflow", "args": map[string]any{"Script": `await agent("Check bug", {"type":"string"}, model="pro")`}},
	}))
	if wfPro["decision"] != "allow" || !strings.Contains(child(wfPro, "overwrite")["Script"].(string), `model="gemini-4-neon-high"`) {
		t.Fatalf("wfPro mismatch: %#v", wfPro)
	}

	wfDeny := runTestHook(t, cfgDir, withBase("verify-conv-1", heliumTx, "gemini-helium-tiered-xhigh", "Run verification", "PreToolUse", map[string]any{
		"toolCall": map[string]any{"id": "8", "name": "run_workflow", "args": map[string]any{"Script": `await agent("Check bug", {"type":"string"})`}},
	}))
	if wfDeny["decision"] != "deny" {
		t.Fatalf("wfDeny mismatch: %#v", wfDeny)
	}

	// 4. CreateConversation & agentapi via run_command
	lsEndpoint := "ht" + "tp://$ANTIGRAVITY_LS_ADDRESS/product.v1.ConversationService/CreateConversation"
	ccOmitted := runTestHook(t, cfgDir, withBase("verify-conv-1", neonTx, "gemini-4-neon-high", "Run verification", "PreToolUse", map[string]any{
		"toolCall": map[string]any{"id": "9", "name": "run_command", "args": map[string]any{"CommandLine": `curl -sS -X POST "` + lsEndpoint + `" -d '{"title":"Test"}'`}},
	}))
	if ccOmitted["decision"] != "deny" {
		t.Fatalf("ccOmitted mismatch: %#v", ccOmitted)
	}

	ccPro := runTestHook(t, cfgDir, withBase("verify-conv-1", neonTx, "gemini-4-neon-high", "Run verification", "PreToolUse", map[string]any{
		"toolCall": map[string]any{"id": "10", "name": "run_command", "args": map[string]any{"CommandLine": `curl -sS -X POST "` + lsEndpoint + `" -d '{"model":"pro","title":"Test"}'`}},
	}))
	if ccPro["decision"] != "deny" {
		t.Fatalf("ccPro mismatch: %#v", ccPro)
	}

	ccNeon := runTestHook(t, cfgDir, withBase("verify-conv-1", neonTx, "gemini-4-neon-high", "Run verification", "PreToolUse", map[string]any{
		"toolCall": map[string]any{"id": "11", "name": "run_command", "args": map[string]any{"CommandLine": `curl -sS -X POST "` + lsEndpoint + `" -d '{"model":"gemini-4-neon-xhigh","title":"Test"}'`}},
	}))
	if ccNeon["decision"] != "allow" {
		t.Fatalf("ccNeon mismatch: %#v", ccNeon)
	}

	agentAPIOmitted := runTestHook(t, cfgDir, withBase("verify-conv-1", neonTx, "gemini-4-neon-high", "Run verification", "PreToolUse", map[string]any{
		"toolCall": map[string]any{"id": "12", "name": "run_command", "args": map[string]any{"CommandLine": `agentapi new-conversation -- "Check status"`}},
	}))
	if agentAPIOmitted["decision"] != "deny" {
		t.Fatalf("agentAPIOmitted mismatch: %#v", agentAPIOmitted)
	}

	// 5. PreInvocation live Helium warning, debounce, and session overrides
	heliumWarn := runTestHook(t, cfgDir, withBase("verify-conv-helium", heliumTx, "gemini-helium-tiered-xhigh", "Run verification", "PreInvocation", map[string]any{
		"invocationNum": 0,
	}))
	steps, ok := heliumWarn["injectSteps"].([]any)
	if !ok || len(steps) != 1 {
		t.Fatalf("expected 1 injectStep, got: %#v", heliumWarn)
	}

	heliumDebounced := runTestHook(t, cfgDir, withBase("verify-conv-helium", heliumTx, "gemini-helium-tiered-xhigh", "Run verification", "PreInvocation", map[string]any{
		"invocationNum": 0,
	}))
	if heliumDebounced["injectSteps"] != nil {
		t.Fatalf("expected debounced empty output, got: %#v", heliumDebounced)
	}

	heliumAllowed := runTestHook(t, cfgDir, withBase("verify-conv-helium", heliumTx, "gemini-helium-tiered-xhigh", "allow helium for this benchmark", "PreToolUse", map[string]any{
		"toolCall": map[string]any{"id": "13", "name": "invoke_subagent", "args": map[string]any{"TypeName": "self", "Model": "Gemini Helium (XHigh)"}},
	}))
	if heliumAllowed["decision"] != "allow" || heliumAllowed["overwrite"] != nil {
		t.Fatalf("heliumAllowed mismatch: %#v", heliumAllowed)
	}

	heliumReblocked := runTestHook(t, cfgDir, withBase("verify-conv-helium", heliumTx, "gemini-helium-tiered-xhigh", "reset model guard", "PreToolUse", map[string]any{
		"toolCall": map[string]any{"id": "14", "name": "invoke_subagent", "args": map[string]any{"TypeName": "self", "Model": "Gemini Helium (XHigh)"}},
	}))
	if child(heliumReblocked, "overwrite")["Model"] != "Gemini Neon (High)" {
		t.Fatalf("heliumReblocked mismatch: %#v", heliumReblocked)
	}
}

func TestHooksMergeAndLegacyUpgrade(t *testing.T) {
	if mac {
		t.Skip("Windows archive workflow")
	}
	root := fixture(t)
	if err := os.WriteFile(filepath.Join(root, "Antigravity.exe"), nil, 0644); err != nil {
		t.Fatal(err)
	}
	cfgDir := geminiConfigDir(root)
	if err := os.MkdirAll(filepath.Join(cfgDir, "rules"), 0755); err != nil {
		t.Fatal(err)
	}
	// Pre-populate a custom hook and custom rule to verify non-destructive merge and removal.
	userRule := filepath.Join(cfgDir, "rules", "custom-rule.md")
	if err := os.WriteFile(userRule, []byte("# user rule\n"), 0644); err != nil {
		t.Fatal(err)
	}
	hooksPath := filepath.Join(cfgDir, "hooks.json")
	if err := os.WriteFile(hooksPath, []byte(`{"my-linter":{"enabled":true}}`+"\n"), 0644); err != nil {
		t.Fatal(err)
	}

	// Simulate an older pre-guard patched app.asar that only saved app.asar.ag-ui-original.
	first := inspect(root)
	asarPath := asar(root)
	if err := os.WriteFile(asarPath+".ag-ui-original", first.original, 0644); err != nil {
		t.Fatal(err)
	}
	oldPatched := bytes.ReplaceAll(first.patched, []byte("ag-ui:guard"), []byte("ag-ui:v1old"))
	// Re-install via applyArchive first, then simulate missing guard binary (old v1.0.0 install).
	if err := applyArchive(first, "install"); err != nil {
		t.Fatal(err)
	}
	_ = oldPatched
	_ = os.Remove(guardBinaryPath(cfgDir))

	// Old version without guard binary must report State == "可更新" (Install && Remove).
	legacyState := inspect(root)
	if legacyState.State != "可更新" || !legacyState.Install || !legacyState.Remove {
		t.Fatalf("expected upgradable state, got: %+v", legacyState)
	}

	// Also test pre-receipt .ag-ui-original upgrade path (without .txt receipt).
	receipts, _ := filepath.Glob(asarPath + ".ag-ui-*.txt")
	for _, r := range receipts {
		_ = os.Remove(r)
	}
	preReceipt := inspect(root)
	if preReceipt.State != "可更新" || !preReceipt.Install || !preReceipt.Remove {
		t.Fatalf("expected .ag-ui-original legacy install to be upgradable, got: %+v", preReceipt)
	}

	var logBuf bytes.Buffer
	if err := upgradeTargets(root, false, &logBuf); err != nil {
		t.Fatal(err)
	}
	afterUpgrade := inspect(root)
	if afterUpgrade.State != "已安装" || afterUpgrade.Install || !afterUpgrade.Remove || !afterUpgrade.Guard.Installed {
		t.Fatalf("expected installed after upgrade, got: %+v", afterUpgrade)
	}

	// Verify user's custom hook was preserved alongside model-routing-guard.
	rawHooks, err := os.ReadFile(hooksPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(rawHooks, []byte(`"my-linter"`)) || !bytes.Contains(rawHooks, []byte(`"model-routing-guard"`)) {
		t.Fatalf("hooks merge lost entries: %s", string(rawHooks))
	}

	// Verify cycleGuardMode toggles High -> XHigh -> Off -> High.
	s1, err := cycleGuardMode(root)
	if err != nil || s1.Label != "Neon (XHigh)" {
		t.Fatalf("cycle 1 mismatch: %+v, %v", s1, err)
	}
	s2, err := cycleGuardMode(root)
	if err != nil || s2.Label != "已暂停" || s2.Enabled {
		t.Fatalf("cycle 2 mismatch: %+v, %v", s2, err)
	}
	s3, err := cycleGuardMode(root)
	if err != nil || s3.Label != "Neon (High)" || !s3.Enabled {
		t.Fatalf("cycle 3 mismatch: %+v, %v", s3, err)
	}

	// Verify uninstall restores exact original app.asar and keeps user's custom hook & rule.
	if err := applyArchive(inspect(root), "remove"); err != nil {
		t.Fatal(err)
	}
	restored, err := os.ReadFile(asarPath)
	if err != nil || !bytes.Equal(restored, first.original) {
		t.Fatal("original app.asar not restored identically")
	}
	rawHooksAfter, err := os.ReadFile(hooksPath)
	if err != nil || !bytes.Contains(rawHooksAfter, []byte(`"my-linter"`)) || bytes.Contains(rawHooksAfter, []byte(`"model-routing-guard"`)) {
		t.Fatalf("hooks cleanup unexpected: %s (%v)", string(rawHooksAfter), err)
	}
	if !exists(userRule) {
		t.Fatal("custom user rule was unexpectedly removed")
	}
}

func TestScanTranscriptsAndLicense(t *testing.T) {
	lic := combinedLicense()
	if !strings.Contains(lic, "Lucide") || !strings.Contains(lic, "Copyright (c) 2027 0xYusei") || !strings.Contains(lic, "MIT License") {
		t.Fatalf("combined license missing required attribution:\n%s", lic)
	}

	brain := t.TempDir()
	convA := filepath.Join(brain, "12345678-aaaa-bbbb-cccc-111111111111", ".system_generated", "logs")
	convB := filepath.Join(brain, "87654321-dddd-eeee-ffff-222222222222", ".system_generated", "logs")
	if err := os.MkdirAll(convA, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(convB, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(convA, "transcript.jsonl"), []byte(
		`{"created_at":"2026-12-30T10:00:00Z","model":"gemini-4-neon-high"}`+"\n"+
			`{"created_at":"2026-12-31T10:00:00Z","model":"gemini-helium-tiered-xhigh"}`+"\n",
	), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(convB, "transcript.jsonl"), []byte(
		`{"created_at":"2026-12-30T10:00:00Z","model":"gemini-4-neon-high"}`+"\n",
	), 0644); err != nil {
		t.Fatal(err)
	}

	report, text := scanTranscripts(ScanOptions{CustomRoot: brain, OnlyHelium: true})
	if report.Totals.ConversationsScanned != 1 || report.Totals.TotalHeliumSteps != 1 {
		t.Fatalf("unexpected scan totals: %+v", report.Totals)
	}
	if report.Conversations[0].ID != "12345678" || !strings.Contains(text, "[HELIUM] 12345678") {
		t.Fatalf("expected anonymized 8-char ID, got: %+v\n%s", report.Conversations[0], text)
	}
}
