package mobile

import (
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/snehmatic/mindloop/internal/config"
	"github.com/snehmatic/mindloop/internal/utils"
)

type testEnvelope struct {
	OK     bool            `json:"ok"`
	Data   json.RawMessage `json:"data"`
	Events []string        `json:"events"`
	Error  string          `json:"error"`
}

func callOK(t *testing.T, action, payload string) testEnvelope {
	t.Helper()
	raw := Call(action, payload)
	var env testEnvelope
	if err := json.Unmarshal([]byte(raw), &env); err != nil {
		t.Fatalf("%s: unmarshal envelope: %v (raw=%s)", action, err, raw)
	}
	if !env.OK {
		t.Fatalf("%s: expected ok=true, got error=%q (raw=%s)", action, env.Error, raw)
	}
	return env
}

func initTestBridge(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := Init(dir, "test-mobile-encryption-key-32byt"); err != nil {
		t.Fatalf("Init failed: %v", err)
	}
	t.Cleanup(func() {
		_ = Close()
		config.SetDataDirOverride("")
		utils.SetEncryptionKey("")
	})
	return dir
}

func TestBridgeLifecycleAndEndToEndFlows(t *testing.T) {
	dir := initTestBridge(t)

	// Ping confirms initialization
	var ping testEnvelope
	if err := json.Unmarshal([]byte(Ping()), &ping); err != nil || !ping.OK {
		t.Fatalf("unexpected ping response: %+v err=%v", ping, err)
	}

	// Settings
	callOK(t, "settings.update", `{"name":"Alex","gamification":true}`)
	var settings SettingsDTO
	if err := json.Unmarshal(callOK(t, "settings.get", "").Data, &settings); err != nil {
		t.Fatalf("unmarshal settings: %v", err)
	}
	if settings.Name != "Alex" || !settings.Gamification {
		t.Fatalf("unexpected settings: %+v", settings)
	}

	// Intent & Side Quest (pauses & resumes intent)
	var intent IntentDTO
	if err := json.Unmarshal(callOK(t, "intent.set", `{"name":"Ship Mindloop Android"}`).Data, &intent); err != nil {
		t.Fatalf("unmarshal intent: %v", err)
	}
	if intent.ID == 0 || intent.Status != "active" {
		t.Fatalf("unexpected intent: %+v", intent)
	}

	var quest QuestDTO
	if err := json.Unmarshal(callOK(t, "quest.start", `{"title":"Answer urgent ping"}`).Data, &quest); err != nil {
		t.Fatalf("unmarshal quest: %v", err)
	}
	var intentState struct {
		CurrentIntent *IntentDTO `json:"current_intent"`
		CurrentQuest  *QuestDTO  `json:"current_quest"`
	}
	if err := json.Unmarshal(callOK(t, "intent.get", "").Data, &intentState); err != nil {
		t.Fatalf("unmarshal intent.get: %v", err)
	}
	if intentState.CurrentIntent == nil || intentState.CurrentIntent.Status != "paused" {
		t.Fatalf("expected intent to be paused during quest, got %+v", intentState.CurrentIntent)
	}
	stopQuestEnv := callOK(t, "quest.stop", `{"id":`+itoa(quest.ID)+`,"note":"Done"}`)
	if !hasEvent(stopQuestEnv.Events, "confetti") {
		t.Fatalf("expected confetti event on quest stop, got %v", stopQuestEnv.Events)
	}
	if err := json.Unmarshal(callOK(t, "intent.get", "").Data, &intentState); err != nil {
		t.Fatalf("unmarshal intent.get after quest: %v", err)
	}
	if intentState.CurrentIntent == nil || intentState.CurrentIntent.Status != "active" {
		t.Fatalf("expected intent resumed after quest stop, got %+v", intentState.CurrentIntent)
	}

	// Focus start / pause / resume / stop
	var session FocusDTO
	if err := json.Unmarshal(callOK(t, "focus.start", `{"title":"Build bridge"}`).Data, &session); err != nil {
		t.Fatalf("unmarshal focus start: %v", err)
	}
	if err := json.Unmarshal(callOK(t, "focus.pause", `{"id":`+itoa(session.ID)+`}`).Data, &session); err != nil {
		t.Fatalf("unmarshal focus pause: %v", err)
	}
	if session.Status != "paused" {
		t.Fatalf("expected paused status, got %s", session.Status)
	}
	if err := json.Unmarshal(callOK(t, "focus.resume", `{"id":`+itoa(session.ID)+`}`).Data, &session); err != nil {
		t.Fatalf("unmarshal focus resume: %v", err)
	}
	if session.Status != "active" {
		t.Fatalf("expected active status, got %s", session.Status)
	}
	stopFocusEnv := callOK(t, "focus.stop", `{"id":`+itoa(session.ID)+`}`)
	if !hasEvent(stopFocusEnv.Events, "confetti") {
		t.Fatalf("expected confetti on focus stop, got %v", stopFocusEnv.Events)
	}

	// Task & SubTask
	var task TaskDTO
	if err := json.Unmarshal(callOK(t, "task.create", `{"title":"Write Compose theme","intent_id":`+itoa(intent.ID)+`}`).Data, &task); err != nil {
		t.Fatalf("unmarshal task: %v", err)
	}
	var st SubTaskDTO
	if err := json.Unmarshal(callOK(t, "subtask.create", `{"task_id":`+itoa(task.ID)+`,"title":"Add Teal palette"}`).Data, &st); err != nil {
		t.Fatalf("unmarshal subtask: %v", err)
	}
	callOK(t, "subtask.complete", `{"id":`+itoa(st.ID)+`}`)
	callOK(t, "task.complete", `{"id":`+itoa(task.ID)+`}`)

	// Habit create / log / detail / unlog
	var habit HabitCardDTO
	if err := json.Unmarshal(callOK(t, "habit.create", `{"title":"Walk 20 min","interval":"daily","target_count":1}`).Data, &habit); err != nil {
		t.Fatalf("unmarshal habit: %v", err)
	}
	logEnv := callOK(t, "habit.log", `{"id":`+itoa(habit.ID)+`}`)
	if !hasEvent(logEnv.Events, "confetti") {
		t.Fatalf("expected confetti on habit completion, got %v", logEnv.Events)
	}
	var detail HabitDetailDTO
	if err := json.Unmarshal(callOK(t, "habit.getDetail", `{"id":`+itoa(habit.ID)+`}`).Data, &detail); err != nil {
		t.Fatalf("unmarshal habit detail: %v", err)
	}
	if detail.Streak != 1 || detail.Habit.ActualCount != 1 || detail.Habit.ProgressPct != 100 {
		t.Fatalf("unexpected habit detail: %+v", detail)
	}
	callOK(t, "habit.unlog", `{"id":`+itoa(habit.ID)+`}`)

	// Journal & Note & Dump
	callOK(t, "journal.create", `{"title":"Day 1","content":"Solid progress","mood":"happy"}`)
	var note NoteDTO
	if err := json.Unmarshal(callOK(t, "note.create", `{"title":"Idea","content":"Try Glance widgets","labels":"android,idea"}`).Data, &note); err != nil {
		t.Fatalf("unmarshal note: %v", err)
	}
	dumpEnv := callOK(t, "dump.create", `{"content":"Buy USB cable"}`)
	if !hasEvent(dumpEnv.Events, "confetti") {
		t.Fatalf("expected confetti on quick dump, got %v", dumpEnv.Events)
	}
	var dumps []DumpDTO
	if err := json.Unmarshal(callOK(t, "dump.list", "").Data, &dumps); err != nil || len(dumps) != 1 {
		t.Fatalf("expected 1 dump, got %+v err=%v", dumps, err)
	}

	// Dashboard & Summary
	var dash DashboardDTO
	if err := json.Unmarshal(callOK(t, "dashboard.get", "").Data, &dash); err != nil {
		t.Fatalf("unmarshal dashboard: %v", err)
	}
	if dash.UserName != "Alex" || dash.TotalPoints <= 0 || dash.CurrentIntent == nil {
		t.Fatalf("unexpected dashboard: %+v", dash)
	}
	var sum SummaryDTO
	if err := json.Unmarshal(callOK(t, "summary.get", "").Data, &sum); err != nil {
		t.Fatalf("unmarshal summary: %v", err)
	}
	if len(sum.PeakHours) != 24 || sum.TasksCompleted != 1 {
		t.Fatalf("unexpected summary: %+v", sum)
	}

	// AI Settings (encrypted with override key)
	callOK(t, "ai.settings.save", `{"provider":"gemini","model":"gemini-2.5-flash","token":"secret-abc","base_url":""}`)
	var aiCfg AISettingsDTO
	if err := json.Unmarshal(callOK(t, "ai.settings.get", "").Data, &aiCfg); err != nil {
		t.Fatalf("unmarshal ai settings: %v", err)
	}
	if aiCfg.Provider != "gemini" || !aiCfg.HasToken {
		t.Fatalf("unexpected ai settings: %+v", aiCfg)
	}

	// Backup Export -> CleanSlate -> Backup Import
	backupPath := filepath.Join(dir, "backup.json")
	callOK(t, "backup.export", `{"path":"`+backupPath+`"}`)
	callOK(t, "cleanslate", `{"type":"all"}`)
	var emptyDumps []DumpDTO
	if err := json.Unmarshal(callOK(t, "dump.list", "").Data, &emptyDumps); err != nil || len(emptyDumps) != 0 {
		t.Fatalf("expected 0 dumps after cleanslate, got %+v", emptyDumps)
	}
	callOK(t, "backup.import", `{"path":"`+backupPath+`"}`)
	var restoredDumps []DumpDTO
	if err := json.Unmarshal(callOK(t, "dump.list", "").Data, &restoredDumps); err != nil || len(restoredDumps) != 1 {
		t.Fatalf("expected 1 dump after restore, got %+v", restoredDumps)
	}

	// Unknown action returns ok=false envelope
	rawErr := Call("nope.unknown", "{}")
	var errEnv testEnvelope
	if err := json.Unmarshal([]byte(rawErr), &errEnv); err != nil || errEnv.OK || errEnv.Error == "" {
		t.Fatalf("expected error envelope for unknown action, got %s", rawErr)
	}
}

func TestCallBeforeInitReturnsErrorEnvelope(t *testing.T) {
	_ = Close()
	raw := Call("dashboard.get", "{}")
	var env testEnvelope
	if err := json.Unmarshal([]byte(raw), &env); err != nil || env.OK {
		t.Fatalf("expected ok=false before init, got %s", raw)
	}
}

func hasEvent(events []string, target string) bool {
	for _, e := range events {
		if e == target {
			return true
		}
	}
	return false
}

func itoa(v uint) string {
	b, _ := json.Marshal(v)
	return string(b)
}
