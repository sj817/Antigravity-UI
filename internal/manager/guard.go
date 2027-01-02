// Portions ported from 0xYusei/antigravity-model-routing-guard
// Copyright (c) 2027 0xYusei — Licensed under the MIT License.
// See patch/ModelRoutingGuard-LICENSE.txt for the full license text.

package manager

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"time"
)

const (
	guardManagedMarker  = "<!-- ag-ui:model-routing-guard -->"
	guardHookKey        = "model-routing-guard"
	guardConfigFileName = "model-routing-guard.json"
	transcriptTailBytes = 65536
	guardDefaultMatcher = "invoke_subagent|swarm|run_workflow|run_command"
)

type OrchestratorConfig struct {
	Mode                  string `json:"mode"`
	PlannerModel          string `json:"plannerModel"`
	ExecutorModel         string `json:"executorModel"`
	NeonNeonExecutorModel string `json:"neonNeonExecutorModel"`
	AllowedDisplay        string `json:"allowedDisplay"`
}

type GuardConfig struct {
	Enabled                           *bool              `json:"enabled,omitempty"`
	DefaultNeonModel                  string             `json:"defaultNeonModel"`
	DefaultNeonDisplay                string             `json:"defaultNeonDisplay"`
	AllowedNeonModels                 []string           `json:"allowedNeonModels"`
	Orchestrator                      OrchestratorConfig `json:"orchestrator"`
	AllowLightTiersForBrowserAndFlash bool               `json:"allowLightTiersForBrowserAndFlash"`
	LightTiers                        []string           `json:"lightTiers"`
	RewriteSubagentAndSwarm           bool               `json:"rewriteSubagentAndSwarm"`
	BlockUnverifiedInherit            bool               `json:"blockUnverifiedInherit"`
}

func (c GuardConfig) isEnabled() bool {
	return c.Enabled == nil || *c.Enabled
}

func (c GuardConfig) shortLabel() string {
	if !c.isEnabled() {
		return "已暂停"
	}
	if strings.Contains(strings.ToLower(c.DefaultNeonModel), "xhigh") {
		return "Neon (XHigh)"
	}
	return "Neon (High)"
}

type GuardStatus struct {
	Installed        bool   `json:"installed"`
	Enabled          bool   `json:"enabled"`
	DefaultModel     string `json:"defaultModel"`
	DefaultDisplay   string `json:"defaultDisplay"`
	OrchestratorMode string `json:"orchestratorMode"`
	Label            string `json:"label"`
}

func defaultGuardConfig() GuardConfig {
	on := true
	return GuardConfig{
		Enabled:            &on,
		DefaultNeonModel:   "gemini-4-neon-high",
		DefaultNeonDisplay: "Gemini Neon (High)",
		AllowedNeonModels: []string{
			"gemini-4-neon-high",
			"gemini-4-neon-xhigh",
			"gemini-4-neon-medium",
			"gemini-4-neon-low",
			"Gemini Neon (High)",
			"Gemini Neon (XHigh)",
			"Gemini Neon (Medium)",
			"Gemini Neon (Low)",
		},
		Orchestrator: OrchestratorConfig{
			Mode:                  "neon-hydrogen",
			PlannerModel:          "gemini-4-neon-high",
			ExecutorModel:         "gemini-4-hydrogen-high",
			NeonNeonExecutorModel: "gemini-4-neon-high",
			AllowedDisplay:        "Orchestrator (Neon)",
		},
		AllowLightTiersForBrowserAndFlash: true,
		LightTiers:                        []string{"flash", "flash_lite"},
		RewriteSubagentAndSwarm:           true,
		BlockUnverifiedInherit:            true,
	}
}

func isUnderTempDir(p string) bool {
	if p == "" {
		return false
	}
	abs, e1 := filepath.Abs(p)
	tmp, e2 := filepath.Abs(os.TempDir())
	if e1 != nil || e2 != nil {
		return false
	}
	if v, e := filepath.EvalSymlinks(abs); e == nil {
		abs = v
	}
	if v, e := filepath.EvalSymlinks(tmp); e == nil {
		tmp = v
	}
	rel, e := filepath.Rel(tmp, abs)
	if e != nil {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func geminiConfigDir(root string) string {
	if env := strings.TrimSpace(os.Getenv("AG_GEMINI_CONFIG_DIR")); env != "" {
		return filepath.Clean(env)
	}
	if root != "" && isUnderTempDir(root) {
		return filepath.Join(root, ".gemini", "config")
	}
	return filepath.Join(userHome(), ".gemini", "config")
}

func resolveHookConfigDir() string {
	if env := strings.TrimSpace(os.Getenv("AG_GEMINI_CONFIG_DIR")); env != "" {
		return filepath.Clean(env)
	}
	if exe, e := os.Executable(); e == nil {
		parent := filepath.Dir(filepath.Dir(exe))
		if exists(filepath.Join(parent, guardConfigFileName)) || exists(filepath.Join(parent, "hooks.json")) {
			return parent
		}
	}
	if cwd, e := os.Getwd(); e == nil {
		if exists(filepath.Join(cwd, guardConfigFileName)) || exists(filepath.Join(cwd, "hooks.json")) {
			return cwd
		}
	}
	return geminiConfigDir("")
}

func guardBinaryName() string {
	if runtime.GOOS == "windows" {
		return "ag-ui-guard.exe"
	}
	return "ag-ui-guard"
}

func guardBinaryPath(configDir string) string {
	return filepath.Join(configDir, "bin", guardBinaryName())
}

func guardHookCommand() string {
	if runtime.GOOS == "windows" {
		return `bin\ag-ui-guard.exe -action guard-hook`
	}
	return "./bin/ag-ui-guard -action guard-hook"
}

func parseGuardConfigBytes(b []byte) (GuardConfig, error) {
	cfg := defaultGuardConfig()
	if err := json.Unmarshal(b, &cfg); err != nil {
		return defaultGuardConfig(), err
	}
	if cfg.DefaultNeonModel == "" {
		cfg.DefaultNeonModel = "gemini-4-neon-high"
	}
	if cfg.DefaultNeonDisplay == "" {
		cfg.DefaultNeonDisplay = "Gemini Neon (High)"
	}
	if cfg.Orchestrator.AllowedDisplay == "" {
		cfg.Orchestrator.AllowedDisplay = "Orchestrator (Neon)"
	}
	if cfg.Orchestrator.Mode == "" {
		cfg.Orchestrator.Mode = "neon-hydrogen"
	}
	if cfg.Orchestrator.PlannerModel == "" {
		cfg.Orchestrator.PlannerModel = "gemini-4-neon-high"
	}
	if cfg.Orchestrator.ExecutorModel == "" {
		cfg.Orchestrator.ExecutorModel = "gemini-4-hydrogen-high"
	}
	if cfg.Orchestrator.NeonNeonExecutorModel == "" {
		cfg.Orchestrator.NeonNeonExecutorModel = "gemini-4-neon-high"
	}
	return cfg, nil
}

func loadGuardConfig(configDir string) GuardConfig {
	if custom := strings.TrimSpace(os.Getenv("AG_GUARD_CONFIG")); custom != "" {
		if b, e := os.ReadFile(custom); e == nil {
			if cfg, e2 := parseGuardConfigBytes(b); e2 == nil {
				return cfg
			}
		}
	}
	if configDir == "" {
		configDir = resolveHookConfigDir()
	}
	for _, candidate := range []string{
		filepath.Join(configDir, guardConfigFileName),
		filepath.Join(configDir, "skills", "model-routing-guard", "config.json"),
	} {
		if b, e := os.ReadFile(candidate); e == nil {
			if cfg, e2 := parseGuardConfigBytes(b); e2 == nil {
				return cfg
			}
		}
	}
	return defaultGuardConfig()
}

func writeAtomic(path string, data []byte, perm os.FileMode) error {
	if e := os.MkdirAll(filepath.Dir(path), 0755); e != nil {
		return e
	}
	f, e := os.CreateTemp(filepath.Dir(path), ".ag-ui-guard-*")
	if e != nil {
		return e
	}
	tmpName := f.Name()
	defer os.Remove(tmpName)
	if _, e = f.Write(data); e == nil {
		e = f.Sync()
	}
	closeErr := f.Close()
	if e != nil {
		return e
	}
	if closeErr != nil {
		return closeErr
	}
	if e = os.Chmod(tmpName, perm); e != nil && runtime.GOOS != "windows" {
		return e
	}
	return os.Rename(tmpName, path)
}

func saveGuardConfig(configDir string, cfg GuardConfig) error {
	b, e := json.MarshalIndent(cfg, "", "  ")
	if e != nil {
		return e
	}
	return writeAtomic(filepath.Join(configDir, guardConfigFileName), append(b, '\n'), 0644)
}

func buildGuardHookEntry(enabled bool) obj {
	cmd := guardHookCommand()
	handler := obj{
		"type":    "command",
		"command": cmd,
		"timeout": 5,
	}
	return obj{
		"enabled":       enabled,
		"SessionStart":  []any{handler},
		"PreInvocation": []any{handler},
		"PreToolUse": []any{
			obj{
				"matcher": guardDefaultMatcher,
				"hooks":   []any{handler},
			},
		},
	}
}

func syncHooksJSON(configDir string, enabled bool) error {
	hooksPath := filepath.Join(configDir, "hooks.json")
	hooksMap := obj{}
	if exists(hooksPath) {
		raw, e := readFile(hooksPath)
		if e != nil {
			return e
		}
		if len(bytes.TrimSpace(raw)) > 0 {
			if e = json.Unmarshal(raw, &hooksMap); e != nil || hooksMap == nil {
				return errors.New("现有 hooks.json 格式无效，已停止修改")
			}
		}
	}
	hooksMap[guardHookKey] = buildGuardHookEntry(enabled)
	out, e := json.MarshalIndent(hooksMap, "", "  ")
	if e != nil {
		return e
	}
	return writeAtomic(hooksPath, append(out, '\n'), 0644)
}

const guardRuleTemplate = guardManagedMarker + `
# Model Routing Guard

Prevent silent fallback to ` + "`gemini-helium-tiered-xhigh`" + ` across Antigravity model selection paths:

1. Never pass ` + "`\"pro\"`" + `, omit ` + "`model`" + ` / ` + "`Model`" + `, or rely on ` + "`\"inherit\"`" + ` unless the parent transcript's latest step is verified as ` + "`gemini-4-neon-*`" + `.
2. Pass an explicit Neon identifier matching each tool:
   - ` + "`CreateConversation`" + `, ` + "`swarm`" + `, ` + "`agentapi new-conversation`" + `: ` + "`\"gemini-4-neon-high\"`" + ` or ` + "`\"gemini-4-neon-xhigh\"`" + `.
   - ` + "`invoke_subagent`" + `: ` + "`\"Gemini Neon (High)\"`" + ` or ` + "`\"Gemini Neon (XHigh)\"`" + ` (` + "`\"flash\"`" + ` is fine for browser subagents).
   - ` + "`run_workflow`" + `: verify the parent session runs on ` + "`gemini-4-neon-*`" + ` before calling ` + "`agent()`" + `; never pass ` + "`model=\"pro\"`" + `.
   - Orchestrator: pair Neon planner (` + "`gemini-4-neon-high`" + `) with Hydrogen executor (` + "`gemini-4-hydrogen-high`" + `), or Neon + Neon when requested. Do not use ` + "`Orchestrator (Carbon)`" + ` or Helium unless asked.
3. If ` + "`transcript.jsonl`" + ` records any ` + "`gemini-helium-*`" + ` step without an explicit override (` + "`\"allow helium\"`" + `), warn the user right away and switch back to explicit Neon.
4. Respect explicit session overrides (` + "`\"allow helium\"`" + `, ` + "`\"use carbon\"`" + `, ` + "`\"use neon+neon\"`" + `, ` + "`\"reset model guard\"`" + `) only when the user writes them.
`

const guardSkillTemplate = `---
name: model-routing-guard
description: >-
  Guards Antigravity model selection paths (CreateConversation, invoke_subagent,
  swarm, run_workflow, Orchestrator handoffs, and agentapi) against silent fallback
  to gemini-helium-tiered-xhigh. Enforces explicit Gemini Neon IDs, detects live
  Helium routing in transcripts, and supports session-scoped opt-ins.
---
` + guardManagedMarker + `

# Model Routing Guard (Managed by Antigravity UI)

Ported from 0xYusei/antigravity-model-routing-guard (MIT License, Copyright (c) 2027 0xYusei).

- Lifecycle hooks are executed automatically via ` + "`hooks.json`" + ` (` + "`SessionStart`" + `, ` + "`PreInvocation`" + `, ` + "`PreToolUse`" + `).
- Configuration lives in ` + "`~/.gemini/config/model-routing-guard.json`" + `.
- Session overrides: say ` + "`\"allow helium\"`" + `, ` + "`\"use carbon\"`" + `, ` + "`\"use neon+neon\"`" + `, or ` + "`\"reset model guard\"`" + `.
`

func writeManagedDoc(path, content string) error {
	if exists(path) {
		old, e := readFile(path)
		if e != nil {
			return e
		}
		if !bytes.Contains(old, []byte(guardManagedMarker)) {
			// Respect user-created or externally cloned files without overwriting.
			return nil
		}
		if string(old) == content {
			return nil
		}
	}
	return writeAtomic(path, []byte(content), 0644)
}

func removeManagedDoc(path string) {
	b, e := readFile(path)
	if e != nil || !bytes.Contains(b, []byte(guardManagedMarker)) {
		return
	}
	_ = os.Remove(path)
}

func removeDirIfEmpty(dir string) {
	entries, e := os.ReadDir(dir)
	if e == nil && len(entries) == 0 {
		_ = os.Remove(dir)
	}
}

func installGuard(root string) error {
	configDir := geminiConfigDir(root)
	binData, e := managerFile()
	if e != nil {
		return e
	}
	if e = writeAtomic(guardBinaryPath(configDir), binData, 0755); e != nil {
		return e
	}
	cfgPath := filepath.Join(configDir, guardConfigFileName)
	cfg := loadGuardConfig(configDir)
	if !exists(cfgPath) {
		if e = saveGuardConfig(configDir, cfg); e != nil {
			return e
		}
	}
	if e = syncHooksJSON(configDir, cfg.isEnabled()); e != nil {
		return e
	}
	if e = writeManagedDoc(filepath.Join(configDir, "rules", "model-routing-guard.md"), guardRuleTemplate); e != nil {
		return e
	}
	return writeManagedDoc(filepath.Join(configDir, "skills", "model-routing-guard", "SKILL.md"), guardSkillTemplate)
}

func guardInstalled(root string) bool {
	configDir := geminiConfigDir(root)
	binData, e := managerFile()
	if e != nil {
		return false
	}
	guardBin, e := readFile(guardBinaryPath(configDir))
	if e != nil || hash(guardBin) != hash(binData) {
		return false
	}
	if !exists(filepath.Join(configDir, guardConfigFileName)) {
		return false
	}
	rawHooks, e := readFile(filepath.Join(configDir, "hooks.json"))
	if e != nil {
		return false
	}
	var hooksMap obj
	if json.Unmarshal(rawHooks, &hooksMap) != nil {
		return false
	}
	entryMap := child(hooksMap, guardHookKey)
	if entryMap == nil {
		return false
	}
	encoded, _ := json.Marshal(entryMap)
	return bytes.Contains(encoded, []byte("ag-ui-guard")) && bytes.Contains(encoded, []byte("guard-hook"))
}

func removeGuard(root string) error {
	configDir := geminiConfigDir(root)
	_ = os.Remove(guardBinaryPath(configDir))
	removeDirIfEmpty(filepath.Join(configDir, "bin"))

	removeManagedDoc(filepath.Join(configDir, "rules", "model-routing-guard.md"))
	removeDirIfEmpty(filepath.Join(configDir, "rules"))

	removeManagedDoc(filepath.Join(configDir, "skills", "model-routing-guard", "SKILL.md"))
	removeDirIfEmpty(filepath.Join(configDir, "skills", "model-routing-guard"))
	removeDirIfEmpty(filepath.Join(configDir, "skills"))

	hooksPath := filepath.Join(configDir, "hooks.json")
	if exists(hooksPath) {
		raw, e := readFile(hooksPath)
		if e != nil {
			return e
		}
		var hooksMap obj
		if json.Unmarshal(raw, &hooksMap) == nil && hooksMap != nil {
			delete(hooksMap, guardHookKey)
			if len(hooksMap) == 0 {
				_ = os.Remove(hooksPath)
			} else if out, e := json.MarshalIndent(hooksMap, "", "  "); e == nil {
				if e = writeAtomic(hooksPath, append(out, '\n'), 0644); e != nil {
					return e
				}
			}
		}
	}
	return nil
}

func guardStatus(root string) GuardStatus {
	configDir := geminiConfigDir(root)
	cfg := loadGuardConfig(configDir)
	return GuardStatus{
		Installed:        guardInstalled(root),
		Enabled:          cfg.isEnabled(),
		DefaultModel:     cfg.DefaultNeonModel,
		DefaultDisplay:   cfg.DefaultNeonDisplay,
		OrchestratorMode: cfg.Orchestrator.Mode,
		Label:            cfg.shortLabel(),
	}
}

func setGuardPreset(root, preset string) (GuardStatus, error) {
	configDir := geminiConfigDir(root)
	cfg := loadGuardConfig(configDir)
	on := true
	off := false
	switch preset {
	case "high":
		cfg.Enabled = &on
		cfg.DefaultNeonModel = "gemini-4-neon-high"
		cfg.DefaultNeonDisplay = "Gemini Neon (High)"
	case "xhigh":
		cfg.Enabled = &on
		cfg.DefaultNeonModel = "gemini-4-neon-xhigh"
		cfg.DefaultNeonDisplay = "Gemini Neon (XHigh)"
	case "off":
		cfg.Enabled = &off
	case "neon-hydrogen", "neon-neon":
		cfg.Orchestrator.Mode = preset
	default:
		return guardStatus(root), errors.New("不支持的路由守卫模式")
	}
	if e := saveGuardConfig(configDir, cfg); e != nil {
		return guardStatus(root), e
	}
	if exists(filepath.Join(configDir, "hooks.json")) {
		if e := syncHooksJSON(configDir, cfg.isEnabled()); e != nil {
			return guardStatus(root), e
		}
	}
	return guardStatus(root), nil
}

func cycleGuardMode(root string) (GuardStatus, error) {
	cur := guardStatus(root)
	next := "high"
	if cur.Enabled {
		if strings.Contains(strings.ToLower(cur.DefaultModel), "xhigh") {
			next = "off"
		} else {
			next = "xhigh"
		}
	}
	return setGuardPreset(root, next)
}

// ---------------------------------------------------------------------------
// Lifecycle Hook Engine (SessionStart, PreInvocation, PreToolUse)
// ---------------------------------------------------------------------------

type hookToolCall struct {
	ID   string         `json:"id"`
	Name string         `json:"name"`
	Args map[string]any `json:"args"`
}

type hookInput struct {
	ConversationID        string       `json:"conversationId"`
	TranscriptPath        string       `json:"transcriptPath"`
	ArtifactDirectoryPath string       `json:"artifactDirectoryPath"`
	ModelName             string       `json:"modelName"`
	LastUserInput         string       `json:"lastUserInput"`
	HookEventName         string       `json:"hookEventName"`
	InvocationNum         *int         `json:"invocationNum"`
	ToolCall              hookToolCall `json:"toolCall"`
}

type guardSessionState struct {
	AllowHelium      bool   `json:"allowHelium"`
	AllowCarbon      bool   `json:"allowCarbon"`
	OrchestratorMode string `json:"orchestratorMode,omitempty"`
	WarnedOnHelium   bool   `json:"warnedOnHelium"`
}

type hookSystemMessage struct {
	SystemMessage string            `json:"systemMessage"`
	Metadata      map[string]string `json:"metadata,omitempty"`
}

type hookInjectStep struct {
	SystemMessage *hookSystemMessage `json:"systemMessage,omitempty"`
}

type preToolUseOutput struct {
	Decision  string         `json:"decision,omitempty"`
	Reason    string         `json:"reason,omitempty"`
	Overwrite map[string]any `json:"overwrite,omitempty"`
}

var (
	reTranscriptModel  = regexp.MustCompile(`"model"\s*:\s*"([^"]+)"`)
	reTranscriptTime   = regexp.MustCompile(`"created_at"\s*:\s*"([^"]+)"`)
	reResetGuard       = regexp.MustCompile(`(?i)\b(reset\s+model\s+guard|strict\s+neon|disallow\s+helium|block\s+helium)\b|重置路由守卫|禁用\s*helium`)
	reAllowHelium      = regexp.MustCompile(`(?i)\b(allow\s+helium|use\s+helium|switch\s+to\s+helium|enable\s+helium)\b|允许\s*helium`)
	reAllowCarbon      = regexp.MustCompile(`(?i)\b(allow\s+carbon|use\s+carbon|switch\s+to\s+carbon|enable\s+carbon)\b|允许\s*carbon`)
	reOrchNeonNeon     = regexp.MustCompile(`(?i)\b(orchestrator\s+neon\+neon|use\s+neon\+neon|neon\s*\+\s*neon)\b`)
	reOrchNeonHydro    = regexp.MustCompile(`(?i)\b(orchestrator\s+neon\+hydrogen|use\s+neon\+hydrogen|neon\s*\+\s*hydrogen)\b`)
	reWorkflowModelPro = regexp.MustCompile(`(?i)\bmodel\s*=\s*["']pro["']`)
	reAgentCallStart   = regexp.MustCompile(`\bagent\s*\(`)
	reHasModelArg      = regexp.MustCompile(`\bmodel\s*=`)
	reHasInheritArg    = regexp.MustCompile(`(?i)\bmodel\s*=\s*["']inherit["']`)
	reCreateConv       = regexp.MustCompile(`(?i)ConversationService/CreateConversation`)
	reAgentAPINew      = regexp.MustCompile(`(?i)\bagentapi\s+new-conversation\b`)
	reJSONModelField   = regexp.MustCompile(`(?i)["']model["']\s*:\s*["']([^"']*)["']`)
	reCLIModelFlag     = regexp.MustCompile(`(?i)--model(?:=|\s+)["']?([^\s"']+)["']?`)
)

func isHeliumModel(s string) bool { return strings.Contains(strings.ToLower(s), "helium") }
func isCarbonModel(s string) bool { return strings.Contains(strings.ToLower(s), "carbon") }
func isNeonModel(s string) bool   { return strings.Contains(strings.ToLower(s), "neon") }

func asOptionalString(v any) (string, bool) {
	if v == nil {
		return "", false
	}
	s, ok := v.(string)
	return s, ok
}

func isDangerousAlias(v any) bool {
	if v == nil {
		return true
	}
	s, ok := v.(string)
	if !ok {
		s = fmt.Sprint(v)
	}
	s = strings.ToLower(strings.TrimSpace(s))
	return s == "" || s == "pro" || s == "auto"
}

func isInheritAlias(v any) bool {
	s, ok := v.(string)
	return ok && strings.EqualFold(strings.TrimSpace(s), "inherit")
}

func isLightTierModel(v any, cfg GuardConfig) bool {
	s, ok := v.(string)
	if !ok {
		return false
	}
	s = strings.ToLower(strings.TrimSpace(s))
	for _, t := range cfg.LightTiers {
		if strings.ToLower(strings.TrimSpace(t)) == s {
			return true
		}
	}
	return false
}

type transcriptTailInfo struct {
	latestModel     string
	latestIsNeon    bool
	latestIsHelium  bool
	heliumTailSteps int
}

func readFileTailUTF8(path string, maxBytes int64) (string, error) {
	f, e := os.Open(path)
	if e != nil {
		return "", e
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil || st.Size() <= 0 {
		return "", e
	}
	size := st.Size()
	length := size
	if length > maxBytes {
		length = maxBytes
	}
	buf := make([]byte, length)
	n, e := f.ReadAt(buf, size-length)
	if e != nil && !errors.Is(e, io.EOF) && n <= 0 {
		return "", e
	}
	return string(buf[:n]), nil
}

func inspectTranscriptTail(transcriptPath string) transcriptTailInfo {
	var info transcriptTailInfo
	if transcriptPath == "" {
		return info
	}
	tail, e := readFileTailUTF8(transcriptPath, transcriptTailBytes)
	if e != nil || tail == "" {
		return info
	}
	for _, line := range strings.Split(tail, "\n") {
		line = strings.TrimRight(line, "\r")
		if line == "" || !strings.Contains(line, `"model"`) {
			continue
		}
		m := reTranscriptModel.FindStringSubmatch(line)
		if len(m) < 2 {
			continue
		}
		modelID := m[1]
		info.latestModel = modelID
		if isHeliumModel(modelID) {
			info.heliumTailSteps++
		}
	}
	info.latestIsNeon = isNeonModel(info.latestModel)
	info.latestIsHelium = isHeliumModel(info.latestModel)
	return info
}

func guardStateFilePath(in hookInput, configDir string) string {
	base := filepath.Join(configDir, ".state")
	if in.ArtifactDirectoryPath != "" {
		base = filepath.Join(in.ArtifactDirectoryPath, "scratch")
	}
	return filepath.Join(base, ".model_routing_guard_state.json")
}

func loadGuardSessionMap(in hookInput, configDir string) map[string]*guardSessionState {
	out := map[string]*guardSessionState{}
	b, e := os.ReadFile(guardStateFilePath(in, configDir))
	if e == nil {
		_ = json.Unmarshal(b, &out)
	}
	if out == nil {
		out = map[string]*guardSessionState{}
	}
	return out
}

func saveGuardSessionMap(in hookInput, configDir string, state map[string]*guardSessionState) {
	p := guardStateFilePath(in, configDir)
	if b, e := json.MarshalIndent(state, "", "  "); e == nil {
		_ = writeAtomic(p, append(b, '\n'), 0644)
	}
}

func updateSessionOverrides(in hookInput, state map[string]*guardSessionState) *guardSessionState {
	cid := in.ConversationID
	if cid == "" {
		cid = "default"
	}
	entry := state[cid]
	if entry == nil {
		entry = &guardSessionState{}
		state[cid] = entry
	}
	msg := in.LastUserInput
	if reResetGuard.MatchString(msg) {
		entry.AllowHelium = false
		entry.AllowCarbon = false
	}
	if reAllowHelium.MatchString(msg) {
		entry.AllowHelium = true
	}
	if reAllowCarbon.MatchString(msg) {
		entry.AllowCarbon = true
	}
	if reOrchNeonNeon.MatchString(msg) {
		entry.OrchestratorMode = "neon-neon"
	} else if reOrchNeonHydro.MatchString(msg) {
		entry.OrchestratorMode = "neon-hydrogen"
	}
	return entry
}

func extractAgentCalls(source string) []string {
	locs := reAgentCallStart.FindAllStringIndex(source, -1)
	if len(locs) == 0 {
		return nil
	}
	var calls []string
	for _, loc := range locs {
		openIdx := loc[1] - 1
		depth := 0
		quote := byte(0)
		escaped := false
		endIdx := -1
		for i := openIdx; i < len(source); i++ {
			ch := source[i]
			if quote != 0 {
				if escaped {
					escaped = false
					continue
				}
				if ch == '\\' {
					escaped = true
					continue
				}
				if ch == quote {
					quote = 0
				}
				continue
			}
			if ch == '"' || ch == '\'' {
				quote = ch
				continue
			}
			if ch == '(' {
				depth++
			} else if ch == ')' {
				depth--
				if depth == 0 {
					endIdx = i + 1
					break
				}
			}
		}
		if endIdx > loc[0] {
			calls = append(calls, source[loc[0]:endIdx])
		} else if closeRel := strings.IndexByte(source[openIdx:], ')'); closeRel >= 0 {
			calls = append(calls, source[loc[0]:openIdx+closeRel+1])
		}
	}
	return calls
}

func handleInvokeSubagent(args map[string]any, cfg GuardConfig, session *guardSessionState, parentIsNeon bool) preToolUseOutput {
	rawModel := args["Model"]
	modelStr, hasStr := asOptionalString(rawModel)
	typeName, _ := asOptionalString(args["TypeName"])

	if hasStr && isHeliumModel(modelStr) && !session.AllowHelium {
		if cfg.RewriteSubagentAndSwarm {
			return preToolUseOutput{
				Decision:  "allow",
				Reason:    fmt.Sprintf(`model-routing-guard rewrote blocked Helium model %q to %q.`, modelStr, cfg.DefaultNeonDisplay),
				Overwrite: map[string]any{"Model": cfg.DefaultNeonDisplay},
			}
		}
		return preToolUseOutput{
			Decision: "deny",
			Reason:   fmt.Sprintf(`model-routing-guard blocked Helium subagent model %q. Use %q or say "allow helium".`, modelStr, cfg.DefaultNeonDisplay),
		}
	}

	if hasStr && isCarbonModel(modelStr) && !session.AllowCarbon {
		replacement := cfg.DefaultNeonDisplay
		if strings.Contains(strings.ToLower(modelStr), "orchestrator") {
			replacement = cfg.Orchestrator.AllowedDisplay
		}
		if cfg.RewriteSubagentAndSwarm {
			return preToolUseOutput{
				Decision:  "allow",
				Reason:    fmt.Sprintf(`model-routing-guard rewrote Carbon model %q to %q. Say "use carbon" to allow Carbon.`, modelStr, replacement),
				Overwrite: map[string]any{"Model": replacement},
			}
		}
		return preToolUseOutput{
			Decision: "deny",
			Reason:   fmt.Sprintf(`model-routing-guard blocked Carbon model %q. Say "use carbon" to allow it.`, modelStr),
		}
	}

	if isLightTierModel(rawModel, cfg) && cfg.AllowLightTiersForBrowserAndFlash {
		return preToolUseOutput{Decision: "allow"}
	}

	if isInheritAlias(rawModel) {
		why := `blocked unverified "inherit" (parent not verified Neon) and set`
		if !cfg.BlockUnverifiedInherit || parentIsNeon {
			why = `rewrote "inherit" to explicit`
		}
		return preToolUseOutput{
			Decision:  "allow",
			Reason:    fmt.Sprintf(`model-routing-guard %s %q.`, why, cfg.DefaultNeonDisplay),
			Overwrite: map[string]any{"Model": cfg.DefaultNeonDisplay},
		}
	}

	if isDangerousAlias(rawModel) {
		target := cfg.DefaultNeonDisplay
		if typeName == "browser" && cfg.AllowLightTiersForBrowserAndFlash && (!hasStr || modelStr == "") && rawModel == nil || (typeName == "browser" && cfg.AllowLightTiersForBrowserAndFlash && hasStr && modelStr == "") {
			target = "flash"
		}
		label := "omitted"
		if rawModel != nil {
			label = fmt.Sprint(rawModel)
		}
		return preToolUseOutput{
			Decision:  "allow",
			Reason:    fmt.Sprintf(`model-routing-guard rewrote unsafe invoke_subagent Model (%s) to %q.`, label, target),
			Overwrite: map[string]any{"Model": target},
		}
	}

	return preToolUseOutput{Decision: "allow"}
}

func handleSwarm(args map[string]any, cfg GuardConfig, session *guardSessionState, parentIsNeon bool) preToolUseOutput {
	action, _ := asOptionalString(args["action"])
	action = strings.ToLower(action)
	if action != "add" && action != "model" {
		return preToolUseOutput{Decision: "allow"}
	}

	rawModel := args["model"]
	modelStr, hasStr := asOptionalString(rawModel)

	if hasStr && isHeliumModel(modelStr) && !session.AllowHelium {
		return preToolUseOutput{
			Decision:  "allow",
			Reason:    fmt.Sprintf(`model-routing-guard rewrote blocked Helium swarm model %q to %q.`, modelStr, cfg.DefaultNeonModel),
			Overwrite: map[string]any{"model": cfg.DefaultNeonModel},
		}
	}

	if hasStr && isCarbonModel(modelStr) && !session.AllowCarbon {
		return preToolUseOutput{
			Decision:  "allow",
			Reason:    fmt.Sprintf(`model-routing-guard rewrote Carbon swarm model %q to %q. Say "use carbon" to allow Carbon.`, modelStr, cfg.DefaultNeonModel),
			Overwrite: map[string]any{"model": cfg.DefaultNeonModel},
		}
	}

	if isLightTierModel(rawModel, cfg) && cfg.AllowLightTiersForBrowserAndFlash {
		return preToolUseOutput{Decision: "allow"}
	}

	if isDangerousAlias(rawModel) || isInheritAlias(rawModel) {
		var why string
		if isInheritAlias(rawModel) {
			if parentIsNeon {
				why = `replaced "inherit" with explicit Neon ID`
			} else {
				why = `blocked unverified "inherit"`
			}
		} else {
			label := "omitted"
			if rawModel != nil {
				label = fmt.Sprint(rawModel)
			}
			why = fmt.Sprintf("replaced unsafe model (%s)", label)
		}
		return preToolUseOutput{
			Decision:  "allow",
			Reason:    fmt.Sprintf(`model-routing-guard %s -> %q.`, why, cfg.DefaultNeonModel),
			Overwrite: map[string]any{"model": cfg.DefaultNeonModel},
		}
	}

	return preToolUseOutput{Decision: "allow"}
}

func handleRunWorkflow(args map[string]any, cfg GuardConfig, session *guardSessionState, parentIsNeon bool) preToolUseOutput {
	source, _ := asOptionalString(args["Script"])
	isInline := source != ""
	scriptPath, _ := asOptionalString(args["ScriptPath"])
	if !isInline && scriptPath != "" && exists(scriptPath) {
		b, e := os.ReadFile(scriptPath)
		if e != nil {
			return preToolUseOutput{Decision: "allow"}
		}
		source = string(b)
	}
	if source == "" {
		return preToolUseOutput{Decision: "allow"}
	}

	if !session.AllowHelium && isHeliumModel(source) {
		return preToolUseOutput{
			Decision: "deny",
			Reason:   fmt.Sprintf(`model-routing-guard blocked run_workflow script referencing Helium. Replace with %q or say "allow helium".`, cfg.DefaultNeonModel),
		}
	}

	if !session.AllowCarbon && isCarbonModel(source) {
		return preToolUseOutput{
			Decision: "deny",
			Reason:   fmt.Sprintf(`model-routing-guard blocked run_workflow script referencing Carbon. Replace with %q or say "use carbon".`, cfg.DefaultNeonModel),
		}
	}

	if reWorkflowModelPro.MatchString(source) {
		if isInline {
			rewritten := reWorkflowModelPro.ReplaceAllString(source, fmt.Sprintf(`model="%s"`, cfg.DefaultNeonModel))
			return preToolUseOutput{
				Decision:  "allow",
				Reason:    fmt.Sprintf(`model-routing-guard rewrote model="pro" in run_workflow Script to model="%s".`, cfg.DefaultNeonModel),
				Overwrite: map[string]any{"Script": rewritten},
			}
		}
		return preToolUseOutput{
			Decision: "deny",
			Reason:   fmt.Sprintf(`model-routing-guard blocked model="pro" in %s. Replace with model="%s".`, scriptPath, cfg.DefaultNeonModel),
		}
	}

	for _, call := range extractAgentCalls(source) {
		hasModel := reHasModelArg.MatchString(call)
		hasInherit := reHasInheritArg.MatchString(call)
		if (!hasModel || hasInherit) && !parentIsNeon {
			kind := "omitted model"
			if hasInherit {
				kind = `model="inherit"`
			}
			return preToolUseOutput{
				Decision: "deny",
				Reason: fmt.Sprintf(
					`model-routing-guard blocked run_workflow agent() call with %s because the parent session is not verified Neon. Switch the parent session to %s or pass an explicit Neon model.`,
					kind, cfg.DefaultNeonModel,
				),
			}
		}
	}

	return preToolUseOutput{Decision: "allow"}
}

func handleRunCommand(args map[string]any, cfg GuardConfig, session *guardSessionState) preToolUseOutput {
	cmd, _ := asOptionalString(args["CommandLine"])
	if cmd == "" {
		return preToolUseOutput{Decision: "allow"}
	}

	isCreateConv := reCreateConv.MatchString(cmd)
	isAgentAPI := reAgentAPINew.MatchString(cmd)
	if !isCreateConv && !isAgentAPI {
		return preToolUseOutput{Decision: "allow"}
	}

	if !session.AllowHelium && isHeliumModel(cmd) {
		return preToolUseOutput{
			Decision: "deny",
			Reason:   fmt.Sprintf(`model-routing-guard blocked Helium model in CreateConversation / agentapi command. Pass %q or say "allow helium".`, cfg.DefaultNeonModel),
		}
	}

	if !session.AllowCarbon && isCarbonModel(cmd) {
		return preToolUseOutput{
			Decision: "deny",
			Reason:   fmt.Sprintf(`model-routing-guard blocked Carbon model in CreateConversation / agentapi command. Pass %q or say "use carbon".`, cfg.DefaultNeonModel),
		}
	}

	if isCreateConv {
		m := reJSONModelField.FindStringSubmatch(cmd)
		if len(m) < 2 {
			return preToolUseOutput{
				Decision: "deny",
				Reason:   fmt.Sprintf(`model-routing-guard blocked CreateConversation without an explicit "model" field. Add "model": %q.`, cfg.DefaultNeonModel),
			}
		}
		val := strings.TrimSpace(m[1])
		if isDangerousAlias(val) || isInheritAlias(val) {
			return preToolUseOutput{
				Decision: "deny",
				Reason:   fmt.Sprintf(`model-routing-guard blocked unsafe CreateConversation model %q. Pass explicit %q (or "gemini-4-neon-xhigh").`, val, cfg.DefaultNeonModel),
			}
		}
	}

	if isAgentAPI {
		m := reCLIModelFlag.FindStringSubmatch(cmd)
		if len(m) < 2 {
			return preToolUseOutput{
				Decision: "deny",
				Reason:   fmt.Sprintf(`model-routing-guard blocked "agentapi new-conversation" without --model. Pass --model=%s (or --model=flash_lite for lightweight jobs).`, cfg.DefaultNeonModel),
			}
		}
		val := strings.TrimSpace(m[1])
		if isDangerousAlias(val) || isInheritAlias(val) {
			return preToolUseOutput{
				Decision: "deny",
				Reason:   fmt.Sprintf(`model-routing-guard blocked unsafe --model=%s in agentapi new-conversation. Use --model=%s.`, val, cfg.DefaultNeonModel),
			}
		}
	}

	return preToolUseOutput{Decision: "allow"}
}

func evalGuardHook(raw []byte, cfg GuardConfig, configDir string) ([]byte, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return []byte("{}"), nil
	}
	var in hookInput
	if err := json.Unmarshal(trimmed, &in); err != nil {
		return []byte("{}"), nil
	}
	if !cfg.isEnabled() {
		if in.HookEventName == "PreToolUse" {
			return json.Marshal(preToolUseOutput{Decision: "allow"})
		}
		return []byte("{}"), nil
	}

	switch in.HookEventName {
	case "PreToolUse":
		state := loadGuardSessionMap(in, configDir)
		session := updateSessionOverrides(in, state)
		saveGuardSessionMap(in, configDir, state)

		txInfo := inspectTranscriptTail(in.TranscriptPath)
		parentIsNeon := isNeonModel(in.ModelName)
		if txInfo.latestModel != "" {
			parentIsNeon = txInfo.latestIsNeon
		}

		toolName := strings.ToLower(in.ToolCall.Name)
		args := in.ToolCall.Args
		if args == nil {
			args = map[string]any{}
		}

		var out preToolUseOutput
		switch toolName {
		case "invoke_subagent":
			out = handleInvokeSubagent(args, cfg, session, parentIsNeon)
		case "swarm":
			out = handleSwarm(args, cfg, session, parentIsNeon)
		case "run_workflow":
			out = handleRunWorkflow(args, cfg, session, parentIsNeon)
		case "run_command":
			out = handleRunCommand(args, cfg, session)
		default:
			modelKey := ""
			if _, ok := args["model"]; ok {
				modelKey = "model"
			} else if _, ok := args["Model"]; ok {
				modelKey = "Model"
			}
			out = preToolUseOutput{Decision: "allow"}
			if modelKey != "" {
				val := args[modelKey]
				if s, ok := asOptionalString(val); ok && isHeliumModel(s) && !session.AllowHelium {
					out = preToolUseOutput{
						Decision: "deny",
						Reason:   fmt.Sprintf(`model-routing-guard blocked Helium model %q on tool %q. Use %q or say "allow helium".`, s, toolName, cfg.DefaultNeonModel),
					}
				} else if isDangerousAlias(val) {
					label := "omitted"
					if val != nil {
						label = fmt.Sprint(val)
					}
					out = preToolUseOutput{
						Decision:  "allow",
						Reason:    fmt.Sprintf(`model-routing-guard rewrote unsafe %q (%s) on %q to %q.`, modelKey, label, toolName, cfg.DefaultNeonModel),
						Overwrite: map[string]any{modelKey: cfg.DefaultNeonModel},
					}
				}
			}
		}
		return json.Marshal(out)

	case "PreInvocation", "SessionStart":
		isPreInvocation := in.HookEventName == "PreInvocation"
		state := loadGuardSessionMap(in, configDir)
		session := updateSessionOverrides(in, state)

		if isPreInvocation && in.InvocationNum != nil && *in.InvocationNum > 0 {
			saveGuardSessionMap(in, configDir, state)
			return []byte("{}"), nil
		}

		txInfo := inspectTranscriptTail(in.TranscriptPath)
		currentModel := txInfo.latestModel
		if currentModel == "" {
			currentModel = in.ModelName
		}
		heliumActive := isHeliumModel(currentModel) || txInfo.latestIsHelium
		if !heliumActive {
			session.WarnedOnHelium = false
			saveGuardSessionMap(in, configDir, state)
			return []byte("{}"), nil
		}

		if session.AllowHelium || session.WarnedOnHelium {
			saveGuardSessionMap(in, configDir, state)
			return []byte("{}"), nil
		}

		session.WarnedOnHelium = true
		saveGuardSessionMap(in, configDir, state)

		steps := []hookInjectStep{
			{
				SystemMessage: &hookSystemMessage{
					SystemMessage: fmt.Sprintf(
						`[model-routing-guard] WARNING: Helium routing detected (%s). Warn the user immediately and switch back to explicit %s (or gemini-4-neon-xhigh). Never pass "pro", omitted model, or unverified "inherit". The user can say "allow helium" to permit Helium for this session.`,
						currentModel, cfg.DefaultNeonModel,
					),
					Metadata: map[string]string{
						"user_markdown": fmt.Sprintf(
							"> [!CAUTION]\n> **model-routing-guard:** Helium routing detected (`%s`). Switch back to `%s` (or say `allow helium` to permit it for this session).",
							currentModel, cfg.DefaultNeonModel,
						),
					},
				},
			},
		}
		if isPreInvocation {
			return json.Marshal(struct {
				InjectSteps         []hookInjectStep `json:"injectSteps"`
				TerminationBehavior string           `json:"terminationBehavior"`
			}{
				InjectSteps:         steps,
				TerminationBehavior: "",
			})
		}
		return json.Marshal(struct {
			InjectSteps []hookInjectStep `json:"injectSteps"`
		}{
			InjectSteps: steps,
		})
	}

	return []byte("{}"), nil
}

func runGuardHook() {
	raw, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Println("{}")
		return
	}
	configDir := resolveHookConfigDir()
	cfg := loadGuardConfig(configDir)
	out, err := evalGuardHook(raw, cfg, configDir)
	if err != nil || len(out) == 0 {
		fmt.Println("{}")
		return
	}
	os.Stdout.Write(append(out, '\n'))
}

// ---------------------------------------------------------------------------
// Read-Only Transcript Audit (Port of scripts/scan-transcripts.mjs)
// ---------------------------------------------------------------------------

type ScanOptions struct {
	OnlyHelium     bool
	AsJSON         bool
	FullIDs        bool
	ConversationID string
	CustomRoot     string
	Since          string
}

type ConversationScanSummary struct {
	ID              string         `json:"id"`
	TotalModelSteps int            `json:"totalModelSteps"`
	HeliumSteps     int            `json:"heliumSteps"`
	HeliumPct       float64        `json:"heliumPct"`
	LatestModel     string         `json:"latestModel"`
	FirstHeliumAt   *string        `json:"firstHeliumAt"`
	LastHeliumAt    *string        `json:"lastHeliumAt"`
	Models          map[string]int `json:"models"`
}

type ScanTotals struct {
	ConversationsScanned    int `json:"conversationsScanned"`
	ConversationsWithHelium int `json:"conversationsWithHelium"`
	TotalModelSteps         int `json:"totalModelSteps"`
	TotalHeliumSteps        int `json:"totalHeliumSteps"`
}

type ScanReport struct {
	Totals        ScanTotals                `json:"totals"`
	Conversations []ConversationScanSummary `json:"conversations"`
}

func parseSinceTime(raw string) (time.Time, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return time.Time{}, false
	}
	for _, layout := range []string{time.RFC3339Nano, time.RFC3339, "2006-01-02"} {
		if t, err := time.Parse(layout, raw); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

func discoverBrainDirs(customRoot string) []string {
	if customRoot != "" {
		if exists(customRoot) {
			return []string{customRoot}
		}
		return nil
	}
	home := userHome()
	var dirs []string
	for _, sub := range []string{"antigravity", "antigravity-cli", "antigravity-ide"} {
		d := filepath.Join(home, ".gemini", sub, "brain")
		if exists(d) {
			dirs = append(dirs, d)
		}
	}
	return dirs
}

func scanTranscriptFile(convID, filePath string, since time.Time, hasSince, fullIDs bool) (ConversationScanSummary, error) {
	b, err := os.ReadFile(filePath)
	if err != nil {
		return ConversationScanSummary{}, err
	}
	counts := map[string]int{}
	totalSteps := 0
	heliumSteps := 0
	var firstHelium, lastHelium *string
	latestModel := ""

	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimRight(line, "\r")
		if line == "" || !strings.Contains(line, `"model"`) {
			continue
		}
		var tsStr string
		if tm := reTranscriptTime.FindStringSubmatch(line); len(tm) >= 2 {
			tsStr = tm[1]
		}
		if hasSince && tsStr != "" {
			if ts, ok := parseSinceTime(tsStr); ok && ts.Before(since) {
				continue
			}
		}
		m := reTranscriptModel.FindStringSubmatch(line)
		if len(m) < 2 {
			continue
		}
		model := m[1]
		totalSteps++
		latestModel = model
		counts[model]++
		if isHeliumModel(model) {
			heliumSteps++
			if tsStr != "" {
				v := tsStr
				if firstHelium == nil {
					firstHelium = &v
				}
				lastHelium = &v
			}
		}
	}

	id := convID
	if !fullIDs && len(id) > 8 {
		id = id[:8]
	}
	pct := 0.0
	if totalSteps > 0 {
		pct = float64(int((float64(heliumSteps)/float64(totalSteps))*1000+0.5)) / 10
	}
	return ConversationScanSummary{
		ID:              id,
		TotalModelSteps: totalSteps,
		HeliumSteps:     heliumSteps,
		HeliumPct:       pct,
		LatestModel:     latestModel,
		FirstHeliumAt:   firstHelium,
		LastHeliumAt:    lastHelium,
		Models:          counts,
	}, nil
}

func scanTranscripts(opts ScanOptions) (ScanReport, string) {
	since, hasSince := parseSinceTime(opts.Since)
	results := []ConversationScanSummary{}

	for _, brainDir := range discoverBrainDirs(opts.CustomRoot) {
		entries, err := os.ReadDir(brainDir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}
			name := entry.Name()
			if opts.ConversationID != "" && name != opts.ConversationID && !strings.HasPrefix(name, opts.ConversationID) {
				continue
			}
			txPath := filepath.Join(brainDir, name, ".system_generated", "logs", "transcript.jsonl")
			if !exists(txPath) {
				continue
			}
			summary, err := scanTranscriptFile(name, txPath, since, hasSince, opts.FullIDs)
			if err != nil || summary.TotalModelSteps == 0 {
				continue
			}
			if opts.OnlyHelium && summary.HeliumSteps == 0 {
				continue
			}
			results = append(results, summary)
		}
	}

	sort.Slice(results, func(i, j int) bool {
		if results[i].HeliumSteps != results[j].HeliumSteps {
			return results[i].HeliumSteps > results[j].HeliumSteps
		}
		return results[i].TotalModelSteps > results[j].TotalModelSteps
	})

	totals := ScanTotals{ConversationsScanned: len(results)}
	for _, r := range results {
		if r.HeliumSteps > 0 {
			totals.ConversationsWithHelium++
		}
		totals.TotalModelSteps += r.TotalModelSteps
		totals.TotalHeliumSteps += r.HeliumSteps
	}
	report := ScanReport{Totals: totals, Conversations: results}

	if opts.AsJSON {
		b, _ := json.MarshalIndent(report, "", "  ")
		return report, string(b) + "\n"
	}

	var sb strings.Builder
	sb.WriteString("=== model-routing-guard: read-only transcript audit ===\n")
	fmt.Fprintf(
		&sb,
		"Scanned %d conversation(s) | Helium exposed: %d | Helium steps: %d / %d\n\n",
		totals.ConversationsScanned,
		totals.ConversationsWithHelium,
		totals.TotalHeliumSteps,
		totals.TotalModelSteps,
	)
	for _, r := range results {
		flag := "[CLEAN] "
		if r.HeliumSteps > 0 {
			flag = "[HELIUM]"
		}
		var heliumKeys []string
		for k := range r.Models {
			if isHeliumModel(k) {
				heliumKeys = append(heliumKeys, k)
			}
		}
		sort.Strings(heliumKeys)
		var heliumParts []string
		for _, k := range heliumKeys {
			heliumParts = append(heliumParts, fmt.Sprintf("%s:%d", k, r.Models[k]))
		}
		extra := ""
		if len(heliumParts) > 0 {
			extra = " | " + strings.Join(heliumParts, ", ")
		}
		fmt.Fprintf(
			&sb,
			"%s %s | latest=%s | helium=%d/%d (%.1f%%)%s\n",
			flag, r.ID, r.LatestModel, r.HeliumSteps, r.TotalModelSteps, r.HeliumPct, extra,
		)
	}
	return report, sb.String()
}

func parseScanOptions(args []string) ScanOptions {
	var opts ScanOptions
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--only-helium":
			opts.OnlyHelium = true
		case "--json":
			opts.AsJSON = true
		case "--full-ids":
			opts.FullIDs = true
		case "--conversation":
			if i+1 < len(args) {
				i++
				opts.ConversationID = args[i]
			}
		case "--root":
			if i+1 < len(args) {
				i++
				opts.CustomRoot = args[i]
			}
		case "--since":
			if i+1 < len(args) {
				i++
				opts.Since = args[i]
			}
		}
	}
	return opts
}
