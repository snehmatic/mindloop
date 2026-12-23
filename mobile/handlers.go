package mobile

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/snehmatic/mindloop/internal/config"
	"github.com/snehmatic/mindloop/internal/core/motivation"
	"github.com/snehmatic/mindloop/internal/core/points"
	"github.com/snehmatic/mindloop/internal/utils"
	"github.com/snehmatic/mindloop/models"
	"gorm.io/gorm"
)

func (r *runtime) dispatch(action string, payload []byte) (any, []string, error) {
	switch action {
	case "dashboard.get":
		return r.getDashboard()

	// Intents
	case "intent.get":
		return r.getIntent()
	case "intent.set":
		return r.setIntent(payload)
	case "intent.update":
		return r.updateIntent(payload)
	case "intent.complete":
		return r.completeIntent(payload)
	case "intent.resume":
		return r.resumeIntent(payload)
	case "intent.delete":
		return r.deleteIntent(payload)
	case "intent.history":
		return r.listIntents()

	// Side Quests
	case "quest.start":
		return r.startQuest(payload)
	case "quest.stop":
		return r.stopQuest(payload)
	case "quest.delete":
		return r.deleteQuest(payload)
	case "quest.list":
		return r.listQuests()

	// Quote
	case "quote.get":
		q, err := motivation.FetchRandomQuote()
		return q, nil, err

	// Focus
	case "focus.getActive":
		return r.getActiveFocus()
	case "focus.start":
		return r.startFocus(payload)
	case "focus.pause":
		return r.pauseFocus(payload)
	case "focus.resume":
		return r.resumeFocus(payload)
	case "focus.stop":
		return r.stopFocus(payload)
	case "focus.update":
		return r.updateFocus(payload)
	case "focus.delete":
		return r.deleteFocus(payload)
	case "focus.list":
		return r.listFocus()

	// Tasks & Subtasks
	case "task.list":
		return r.listTasks()
	case "task.create":
		return r.createTask(payload)
	case "task.complete":
		return r.completeTask(payload)
	case "task.delete":
		return r.deleteTask(payload)
	case "task.reorder":
		return r.reorderTasks(payload)
	case "subtask.create":
		return r.createSubTask(payload)
	case "subtask.complete":
		return r.completeSubTask(payload)
	case "subtask.delete":
		return r.deleteSubTask(payload)
	case "subtask.reorder":
		return r.reorderSubTasks(payload)

	// Habits
	case "habit.list":
		return r.listHabits()
	case "habit.getDetail":
		return r.getHabitDetail(payload)
	case "habit.create":
		return r.createHabit(payload)
	case "habit.update":
		return r.updateHabit(payload)
	case "habit.log":
		return r.logHabit(payload)
	case "habit.unlog":
		return r.unlogHabit(payload)
	case "habit.delete":
		return r.deleteHabit(payload)

	// Journal
	case "journal.list":
		return r.listJournal()
	case "journal.get":
		return r.getJournal(payload)
	case "journal.create":
		return r.createJournal(payload)
	case "journal.update":
		return r.updateJournal(payload)
	case "journal.delete":
		return r.deleteJournal(payload)

	// Notes
	case "note.list":
		return r.listNotes()
	case "note.get":
		return r.getNote(payload)
	case "note.create":
		return r.createNote(payload)
	case "note.update":
		return r.updateNote(payload)
	case "note.delete":
		return r.deleteNote(payload)

	// Quick Dump
	case "dump.create":
		return r.createDump(payload)
	case "dump.list":
		return r.listDumps()
	case "dump.delete":
		return r.deleteDump(payload)

	// Summary
	case "summary.get":
		return r.getSummary(payload)

	// AI
	case "ai.settings.get":
		return r.getAISettings()
	case "ai.settings.save":
		return r.saveAISettings(payload)
	case "ai.models.list":
		modelsList, err := r.ai.ListModels()
		return map[string]any{"models": modelsList}, nil, err
	case "ai.test":
		return r.testAIConnection(payload)
	case "ai.chunk":
		return r.aiChunk(payload)
	case "ai.journal.generate":
		return r.generateAIJournal(payload)

	// Settings & Maintenance
	case "settings.get":
		return r.getSettings()
	case "settings.update":
		return r.updateSettings(payload)
	case "recalibrate":
		return r.recalibrate()
	case "cleanslate":
		return r.cleanSlate(payload)
	case "backup.export":
		return r.backupExport(payload)
	case "backup.import":
		return r.backupImport(payload)

	default:
		return nil, nil, fmt.Errorf("unknown action: %s", action)
	}
}

func completionEvents(milestone bool) []string {
	if milestone {
		return []string{"confetti", "milestone"}
	}
	return []string{"confetti"}
}

func (r *runtime) pointsConfig() (bool, config.PointsConfig) {
	uc := config.GetUserConfig()
	return uc.FeatureFlags.Gamification, uc.PointsConfig
}

func (r *runtime) awardValue(val int) int {
	enabled, _ := r.pointsConfig()
	if !enabled {
		return 0
	}
	return val
}

func (r *runtime) lookupMaps() (map[uint]string, map[uint]string) {
	intentNames := make(map[uint]string)
	if intents, err := r.intent.ListIntents(); err == nil {
		for _, i := range intents {
			intentNames[i.ID] = i.Name
		}
	}
	focusTitles := make(map[uint]string)
	if sessions, err := r.focus.ListSessions(); err == nil {
		for _, s := range sessions {
			focusTitles[s.ID] = s.Title
		}
	}
	return intentNames, focusTitles
}

// --- Dashboard ---

func (r *runtime) getDashboard() (any, []string, error) {
	uc := config.GetUserConfig()
	totalPts, _ := points.GetTotalPoints(r.gdb)

	activeFocus, _ := r.focus.GetActiveSession()
	currentIntent, _ := r.intent.GetOngoingIntent()
	currentQuest, _ := r.quest.GetActiveQuest()

	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	todayEnd := todayStart.Add(24*time.Hour - time.Nanosecond)
	focusStats, _ := r.summary.GetFocusStats(todayStart, todayEnd)
	focusMins := int(focusStats.RawDuration)
	if activeFocus != nil {
		activeDTO := toFocusDTO(activeFocus)
		focusMins += int(activeDTO.DurationMin)
	}

	intentNames, focusTitles := r.lookupMaps()
	allTasks, _ := r.task.ListTasks()
	pending := make([]TaskDTO, 0)
	for _, t := range allTasks {
		if t.Status != models.StatusCompleted {
			pending = append(pending, toTaskDTO(t, intentNames, focusTitles))
		}
	}

	habits, _ := r.buildHabitCards(false)

	return DashboardDTO{
		UserName:      uc.Name,
		TotalPoints:   totalPts,
		FocusMinutes:  focusMins,
		ActiveFocus:   toFocusDTO(activeFocus),
		CurrentIntent: toIntentDTO(currentIntent),
		CurrentQuest:  toQuestDTO(currentQuest),
		PendingTasks:  pending,
		ActiveHabits:  habits,
	}, nil, nil
}

// --- Intents & Quests ---

func (r *runtime) getIntent() (any, []string, error) {
	currentIntent, _ := r.intent.GetOngoingIntent()
	currentQuest, _ := r.quest.GetActiveQuest()

	var linkedTasks []TaskDTO
	if currentIntent != nil {
		intentNames, focusTitles := r.lookupMaps()
		tasks, _ := r.task.GetTasksByIntent(currentIntent.ID)
		linkedTasks = make([]TaskDTO, 0, len(tasks))
		for _, t := range tasks {
			linkedTasks = append(linkedTasks, toTaskDTO(t, intentNames, focusTitles))
		}
	}

	return map[string]any{
		"current_intent": toIntentDTO(currentIntent),
		"current_quest":  toQuestDTO(currentQuest),
		"tasks":          linkedTasks,
	}, nil, nil
}

func (r *runtime) setIntent(payload []byte) (any, []string, error) {
	var req struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(payload, &req); err != nil {
		return nil, nil, err
	}
	created, err := r.intent.StartIntent(strings.TrimSpace(req.Name))
	if err != nil {
		return nil, nil, err
	}
	return toIntentDTO(created), nil, nil
}

func (r *runtime) updateIntent(payload []byte) (any, []string, error) {
	var req struct {
		ID   uint   `json:"id"`
		Name string `json:"name"`
	}
	if err := json.Unmarshal(payload, &req); err != nil {
		return nil, nil, err
	}
	i, err := r.intent.GetIntent(strconv.FormatUint(uint64(req.ID), 10))
	if err != nil {
		return nil, nil, err
	}
	if strings.TrimSpace(req.Name) == "" {
		return nil, nil, fmt.Errorf("intent name cannot be empty")
	}
	i.Name = strings.TrimSpace(req.Name)
	if err := r.intent.UpdateIntent(i); err != nil {
		return nil, nil, err
	}
	return toIntentDTO(i), nil, nil
}

func (r *runtime) completeIntent(payload []byte) (any, []string, error) {
	var req idPayload
	if err := json.Unmarshal(payload, &req); err != nil {
		return nil, nil, err
	}
	_, pc := r.pointsConfig()
	i, milestone, err := r.intent.EndIntent(strconv.FormatUint(uint64(req.ID), 10), r.awardValue(pc.Intent))
	if err != nil {
		return nil, nil, err
	}
	return toIntentDTO(i), completionEvents(milestone), nil
}

func (r *runtime) resumeIntent(payload []byte) (any, []string, error) {
	var req idPayload
	if err := json.Unmarshal(payload, &req); err != nil {
		return nil, nil, err
	}
	i, err := r.intent.ResumeIntent(req.ID)
	if err != nil {
		return nil, nil, err
	}
	return toIntentDTO(i), nil, nil
}

func (r *runtime) deleteIntent(payload []byte) (any, []string, error) {
	var req idPayload
	if err := json.Unmarshal(payload, &req); err != nil {
		return nil, nil, err
	}
	if err := r.intent.DeleteIntent(strconv.FormatUint(uint64(req.ID), 10)); err != nil {
		return nil, nil, err
	}
	return map[string]bool{"deleted": true}, nil, nil
}

func (r *runtime) listIntents() (any, []string, error) {
	intents, err := r.intent.ListIntents()
	if err != nil {
		return nil, nil, err
	}
	out := make([]IntentDTO, 0, len(intents))
	for i := range intents {
		out = append(out, *toIntentDTO(&intents[i]))
	}
	return out, nil, nil
}

func (r *runtime) startQuest(payload []byte) (any, []string, error) {
	var req struct {
		Title string `json:"title"`
	}
	if err := json.Unmarshal(payload, &req); err != nil {
		return nil, nil, err
	}
	q, err := r.quest.StartQuest(strings.TrimSpace(req.Title))
	if err != nil {
		return nil, nil, err
	}
	if ongoing, _ := r.intent.GetOngoingIntent(); ongoing != nil && ongoing.Status == models.StatusActive {
		_, _ = r.intent.PauseIntent(ongoing.ID)
	}
	return toQuestDTO(q), nil, nil
}

func (r *runtime) stopQuest(payload []byte) (any, []string, error) {
	var req struct {
		ID   uint   `json:"id"`
		Note string `json:"note"`
	}
	if err := json.Unmarshal(payload, &req); err != nil {
		return nil, nil, err
	}
	_, pc := r.pointsConfig()
	q, milestone, err := r.quest.StopQuest(req.ID, req.Note, r.awardValue(pc.Quest))
	if err != nil {
		return nil, nil, err
	}
	if ongoing, _ := r.intent.GetOngoingIntent(); ongoing != nil && ongoing.Status == models.StatusPaused {
		_, _ = r.intent.ResumeIntent(ongoing.ID)
	}
	return toQuestDTO(q), completionEvents(milestone), nil
}

func (r *runtime) deleteQuest(payload []byte) (any, []string, error) {
	var req idPayload
	if err := json.Unmarshal(payload, &req); err != nil {
		return nil, nil, err
	}
	if err := r.quest.DeleteQuest(req.ID); err != nil {
		return nil, nil, err
	}
	return map[string]bool{"deleted": true}, nil, nil
}

func (r *runtime) listQuests() (any, []string, error) {
	quests, err := r.quest.ListQuests()
	if err != nil {
		return nil, nil, err
	}
	out := make([]QuestDTO, 0, len(quests))
	for i := range quests {
		out = append(out, *toQuestDTO(&quests[i]))
	}
	return out, nil, nil
}

// --- Focus ---

func (r *runtime) getActiveFocus() (any, []string, error) {
	session, err := r.focus.GetActiveSession()
	if err != nil {
		return nil, nil, err
	}
	if session == nil {
		return map[string]any{"session": nil, "tasks": []TaskDTO{}}, nil, nil
	}
	intentNames, focusTitles := r.lookupMaps()
	tasks, _ := r.task.GetTasksByFocusSession(session.ID)
	dtos := make([]TaskDTO, 0, len(tasks))
	for _, t := range tasks {
		dtos = append(dtos, toTaskDTO(t, intentNames, focusTitles))
	}
	return map[string]any{"session": toFocusDTO(session), "tasks": dtos}, nil, nil
}

func (r *runtime) startFocus(payload []byte) (any, []string, error) {
	var req struct {
		Title string `json:"title"`
	}
	if err := json.Unmarshal(payload, &req); err != nil {
		return nil, nil, err
	}
	session, err := r.focus.StartSession(strings.TrimSpace(req.Title))
	if err != nil {
		return nil, nil, err
	}
	return toFocusDTO(session), nil, nil
}

func (r *runtime) pauseFocus(payload []byte) (any, []string, error) {
	var req idPayload
	if err := json.Unmarshal(payload, &req); err != nil {
		return nil, nil, err
	}
	session, err := r.focus.PauseSession(req.ID)
	if err != nil {
		return nil, nil, err
	}
	return toFocusDTO(session), nil, nil
}

func (r *runtime) resumeFocus(payload []byte) (any, []string, error) {
	var req idPayload
	if err := json.Unmarshal(payload, &req); err != nil {
		return nil, nil, err
	}
	session, err := r.focus.ResumeSession(req.ID)
	if err != nil {
		return nil, nil, err
	}
	return toFocusDTO(session), nil, nil
}

func (r *runtime) stopFocus(payload []byte) (any, []string, error) {
	var req idPayload
	if err := json.Unmarshal(payload, &req); err != nil {
		return nil, nil, err
	}
	_, pc := r.pointsConfig()
	session, milestone, err := r.focus.EndSession(int(req.ID), r.awardValue(pc.Focus))
	if err != nil {
		return nil, nil, err
	}
	return toFocusDTO(session), completionEvents(milestone), nil
}

func (r *runtime) updateFocus(payload []byte) (any, []string, error) {
	var req struct {
		ID     uint   `json:"id"`
		Title  string `json:"title"`
		Rating *int   `json:"rating"`
	}
	if err := json.Unmarshal(payload, &req); err != nil {
		return nil, nil, err
	}
	session, err := r.focus.GetSession(int(req.ID))
	if err != nil {
		return nil, nil, err
	}
	if strings.TrimSpace(req.Title) != "" {
		session.Title = strings.TrimSpace(req.Title)
	}
	if req.Rating != nil {
		session.Rating = *req.Rating
	}
	if err := r.focus.UpdateSession(session); err != nil {
		return nil, nil, err
	}
	return toFocusDTO(session), nil, nil
}

func (r *runtime) deleteFocus(payload []byte) (any, []string, error) {
	var req idPayload
	if err := json.Unmarshal(payload, &req); err != nil {
		return nil, nil, err
	}
	if err := r.focus.DeleteSession(int(req.ID)); err != nil {
		return nil, nil, err
	}
	return map[string]bool{"deleted": true}, nil, nil
}

func (r *runtime) listFocus() (any, []string, error) {
	sessions, err := r.focus.ListSessions()
	if err != nil {
		return nil, nil, err
	}
	out := make([]FocusDTO, 0, len(sessions))
	for i := range sessions {
		out = append(out, *toFocusDTO(&sessions[i]))
	}
	return out, nil, nil
}

// --- Tasks & Subtasks ---

func (r *runtime) listTasks() (any, []string, error) {
	tasks, err := r.task.ListTasks()
	if err != nil {
		return nil, nil, err
	}
	intentNames, focusTitles := r.lookupMaps()
	out := make([]TaskDTO, 0, len(tasks))
	for _, t := range tasks {
		out = append(out, toTaskDTO(t, intentNames, focusTitles))
	}
	return out, nil, nil
}

func (r *runtime) createTask(payload []byte) (any, []string, error) {
	var req struct {
		Title          string `json:"title"`
		IntentID       *uint  `json:"intent_id"`
		FocusSessionID *uint  `json:"focus_session_id"`
	}
	if err := json.Unmarshal(payload, &req); err != nil {
		return nil, nil, err
	}
	if strings.TrimSpace(req.Title) == "" {
		return nil, nil, fmt.Errorf("task title cannot be empty")
	}
	t, err := r.task.CreateTask(strings.TrimSpace(req.Title), req.IntentID, req.FocusSessionID)
	if err != nil {
		return nil, nil, err
	}
	intentNames, focusTitles := r.lookupMaps()
	return toTaskDTO(*t, intentNames, focusTitles), nil, nil
}

func (r *runtime) completeTask(payload []byte) (any, []string, error) {
	var req idPayload
	if err := json.Unmarshal(payload, &req); err != nil {
		return nil, nil, err
	}
	_, pc := r.pointsConfig()
	milestone, err := r.task.CompleteTask(req.ID, r.awardValue(pc.Task))
	if err != nil {
		return nil, nil, err
	}
	return map[string]bool{"completed": true}, completionEvents(milestone), nil
}

func (r *runtime) deleteTask(payload []byte) (any, []string, error) {
	var req idPayload
	if err := json.Unmarshal(payload, &req); err != nil {
		return nil, nil, err
	}
	if err := r.task.DeleteTask(req.ID); err != nil {
		return nil, nil, err
	}
	return map[string]bool{"deleted": true}, nil, nil
}

func (r *runtime) reorderTasks(payload []byte) (any, []string, error) {
	var req idsPayload
	if err := json.Unmarshal(payload, &req); err != nil {
		return nil, nil, err
	}
	if err := r.task.ReorderTasks(req.IDs); err != nil {
		return nil, nil, err
	}
	return map[string]bool{"reordered": true}, nil, nil
}

func (r *runtime) createSubTask(payload []byte) (any, []string, error) {
	var req struct {
		TaskID uint   `json:"task_id"`
		Title  string `json:"title"`
	}
	if err := json.Unmarshal(payload, &req); err != nil {
		return nil, nil, err
	}
	if strings.TrimSpace(req.Title) == "" {
		return nil, nil, fmt.Errorf("subtask title cannot be empty")
	}
	st, err := r.task.AddSubTask(req.TaskID, strings.TrimSpace(req.Title))
	if err != nil {
		return nil, nil, err
	}
	return SubTaskDTO{
		ID:       st.ID,
		TaskID:   st.TaskID,
		Title:    st.Title,
		Status:   st.Status,
		Position: st.Position,
	}, nil, nil
}

func (r *runtime) completeSubTask(payload []byte) (any, []string, error) {
	var req idPayload
	if err := json.Unmarshal(payload, &req); err != nil {
		return nil, nil, err
	}
	_, pc := r.pointsConfig()
	milestone, err := r.task.CompleteSubTask(req.ID, r.awardValue(pc.SubTask))
	if err != nil {
		return nil, nil, err
	}
	return map[string]bool{"completed": true}, completionEvents(milestone), nil
}

func (r *runtime) deleteSubTask(payload []byte) (any, []string, error) {
	var req idPayload
	if err := json.Unmarshal(payload, &req); err != nil {
		return nil, nil, err
	}
	if err := r.task.DeleteSubTask(req.ID); err != nil {
		return nil, nil, err
	}
	return map[string]bool{"deleted": true}, nil, nil
}

func (r *runtime) reorderSubTasks(payload []byte) (any, []string, error) {
	var req idsPayload
	if err := json.Unmarshal(payload, &req); err != nil {
		return nil, nil, err
	}
	if err := r.task.ReorderSubTasks(req.IDs); err != nil {
		return nil, nil, err
	}
	return map[string]bool{"reordered": true}, nil, nil
}

// --- Habits ---

func (r *runtime) buildHabitCard(h models.Habit, logs []models.HabitLog, momentum int) HabitCardDTO {
	now := time.Now()
	actual := 0
	for _, l := range logs {
		isCurrent := false
		if h.Interval == models.Daily {
			if l.CreatedAt.Truncate(24 * time.Hour).Equal(now.Truncate(24 * time.Hour)) {
				isCurrent = true
			}
		} else {
			y1, w1 := l.CreatedAt.ISOWeek()
			y2, w2 := now.ISOWeek()
			if y1 == y2 && w1 == w2 {
				isCurrent = true
			}
		}
		if isCurrent {
			actual = l.ActualCount
			break
		}
	}

	pct := 0
	if h.TargetCount > 0 {
		pct = (actual * 100) / h.TargetCount
	}
	if pct > 100 {
		pct = 100
	}

	endDate := ""
	isEnded := false
	if h.EndDate != nil {
		endDate = h.EndDate.Format("2006-01-02")
		isEnded = h.EndDate.Before(now)
	}

	return HabitCardDTO{
		ID:          h.ID,
		Title:       h.Title,
		Description: h.Description,
		Interval:    string(h.Interval),
		TargetCount: h.TargetCount,
		ActualCount: actual,
		ProgressPct: pct,
		Momentum:    momentum,
		EndDate:     endDate,
		IsEnded:     isEnded,
		CreatedAt:   fmtTime(h.CreatedAt),
	}
}

func (r *runtime) buildHabitCards(includeEnded bool) ([]HabitCardDTO, error) {
	habits, err := r.habit.ListHabits("")
	if err != nil {
		return nil, err
	}
	if includeEnded {
		ended, err := r.habit.ListEndedHabits()
		if err == nil {
			habits = append(habits, ended...)
		}
	}

	momentums, _ := r.habit.CalculateMomentums(habits)
	out := make([]HabitCardDTO, 0, len(habits))
	for _, h := range habits {
		logs, _ := r.habit.ListLogsForHabit(h.ID)
		out = append(out, r.buildHabitCard(h, logs, momentums[h.ID]))
	}
	return out, nil
}

func (r *runtime) listHabits() (any, []string, error) {
	cards, err := r.buildHabitCards(true)
	if err != nil {
		return nil, nil, err
	}
	return cards, nil, nil
}

func computeStreak(h models.Habit, logs []models.HabitLog) int {
	completed := make(map[string]bool)
	for _, l := range logs {
		if l.ActualCount >= l.TargetCount {
			completed[l.CreatedAt.Format("2006-01-02")] = true
		}
	}

	streak := 0
	day := time.Now().Truncate(24 * time.Hour)
	if h.Interval != models.Daily {
		return 0
	}
	if !completed[day.Format("2006-01-02")] {
		day = day.AddDate(0, 0, -1)
	}
	for completed[day.Format("2006-01-02")] {
		streak++
		day = day.AddDate(0, 0, -1)
	}
	return streak
}

func (r *runtime) getHabitDetail(payload []byte) (any, []string, error) {
	var req idPayload
	if err := json.Unmarshal(payload, &req); err != nil {
		return nil, nil, err
	}
	h, err := r.habit.GetHabit(strconv.FormatUint(uint64(req.ID), 10))
	if err != nil {
		return nil, nil, err
	}
	logs, err := r.habit.ListLogsForHabit(h.ID)
	if err != nil {
		return nil, nil, err
	}
	momentum := r.habit.CalculateMomentumFromLogs(h, logs)
	heatmap := make(map[string]float64)
	for _, l := range logs {
		dateStr := l.CreatedAt.Format("2006-01-02")
		ratio := 0.0
		if l.TargetCount > 0 {
			ratio = float64(l.ActualCount) / float64(l.TargetCount)
		}
		if ratio > 1 {
			ratio = 1
		}
		heatmap[dateStr] = ratio
	}

	return HabitDetailDTO{
		Habit:    r.buildHabitCard(*h, logs, momentum),
		Streak:   computeStreak(*h, logs),
		Heatmap:  heatmap,
		TotalLog: len(logs),
	}, nil, nil
}

func parseOptionalDate(s string) (*time.Time, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, nil
	}
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return nil, fmt.Errorf("invalid date %q (expected YYYY-MM-DD)", s)
	}
	return &t, nil
}

func (r *runtime) createHabit(payload []byte) (any, []string, error) {
	var req struct {
		Title       string `json:"title"`
		Description string `json:"description"`
		Interval    string `json:"interval"`
		TargetCount int    `json:"target_count"`
		EndDate     string `json:"end_date"`
	}
	if err := json.Unmarshal(payload, &req); err != nil {
		return nil, nil, err
	}
	endDate, err := parseOptionalDate(req.EndDate)
	if err != nil {
		return nil, nil, err
	}
	h := &models.Habit{
		Title:       strings.TrimSpace(req.Title),
		Description: strings.TrimSpace(req.Description),
		Interval:    models.IntervalType(req.Interval),
		TargetCount: req.TargetCount,
		EndDate:     endDate,
	}
	h.SetDefaults()
	if err := r.habit.CreateHabit(h); err != nil {
		return nil, nil, err
	}
	return r.buildHabitCard(*h, nil, 0), nil, nil
}

func (r *runtime) updateHabit(payload []byte) (any, []string, error) {
	var req struct {
		ID          uint   `json:"id"`
		Title       string `json:"title"`
		Description string `json:"description"`
		Interval    string `json:"interval"`
		TargetCount int    `json:"target_count"`
		EndDate     string `json:"end_date"`
	}
	if err := json.Unmarshal(payload, &req); err != nil {
		return nil, nil, err
	}
	h, err := r.habit.GetHabit(strconv.FormatUint(uint64(req.ID), 10))
	if err != nil {
		return nil, nil, err
	}
	if strings.TrimSpace(req.Title) != "" {
		h.Title = strings.TrimSpace(req.Title)
	}
	if req.Description != "" {
		h.Description = strings.TrimSpace(req.Description)
	}
	if req.Interval != "" {
		h.Interval = models.IntervalType(req.Interval)
	}
	if req.TargetCount > 0 {
		h.TargetCount = req.TargetCount
	}
	endDate, err := parseOptionalDate(req.EndDate)
	if err != nil {
		return nil, nil, err
	}
	h.EndDate = endDate

	if err := r.habit.UpdateHabit(h); err != nil {
		return nil, nil, err
	}
	logs, _ := r.habit.ListLogsForHabit(h.ID)
	momentum := r.habit.CalculateMomentumFromLogs(h, logs)
	return r.buildHabitCard(*h, logs, momentum), nil, nil
}

func (r *runtime) logHabit(payload []byte) (any, []string, error) {
	var req idPayload
	if err := json.Unmarshal(payload, &req); err != nil {
		return nil, nil, err
	}
	_, pc := r.pointsConfig()
	h, logEntry, milestone, err := r.habit.LogHabit(strconv.FormatUint(uint64(req.ID), 10), r.awardValue(pc.Habit))
	if err != nil {
		return nil, nil, err
	}
	logs, _ := r.habit.ListLogsForHabit(h.ID)
	momentum := r.habit.CalculateMomentumFromLogs(h, logs)
	var events []string
	if logEntry != nil && logEntry.ActualCount >= h.TargetCount {
		events = completionEvents(milestone)
	}
	return r.buildHabitCard(*h, logs, momentum), events, nil
}

func (r *runtime) unlogHabit(payload []byte) (any, []string, error) {
	var req idPayload
	if err := json.Unmarshal(payload, &req); err != nil {
		return nil, nil, err
	}
	h, err := r.habit.UnlogHabit(strconv.FormatUint(uint64(req.ID), 10))
	if err != nil {
		return nil, nil, err
	}
	logs, _ := r.habit.ListLogsForHabit(h.ID)
	momentum := r.habit.CalculateMomentumFromLogs(h, logs)
	return r.buildHabitCard(*h, logs, momentum), nil, nil
}

func (r *runtime) deleteHabit(payload []byte) (any, []string, error) {
	var req idPayload
	if err := json.Unmarshal(payload, &req); err != nil {
		return nil, nil, err
	}
	if err := r.habit.DeleteHabit(strconv.FormatUint(uint64(req.ID), 10)); err != nil {
		return nil, nil, err
	}
	return map[string]bool{"deleted": true}, nil, nil
}

// --- Journal ---

func (r *runtime) listJournal() (any, []string, error) {
	entries, err := r.journal.ListEntries()
	if err != nil {
		return nil, nil, err
	}
	out := make([]JournalDTO, 0, len(entries))
	for _, e := range entries {
		out = append(out, toJournalDTO(e))
	}
	return out, nil, nil
}

func (r *runtime) getJournal(payload []byte) (any, []string, error) {
	var req idPayload
	if err := json.Unmarshal(payload, &req); err != nil {
		return nil, nil, err
	}
	e, err := r.journal.GetEntry(strconv.FormatUint(uint64(req.ID), 10))
	if err != nil {
		return nil, nil, err
	}
	return toJournalDTO(e), nil, nil
}

func (r *runtime) createJournal(payload []byte) (any, []string, error) {
	var req struct {
		Title   string `json:"title"`
		Content string `json:"content"`
		Mood    string `json:"mood"`
	}
	if err := json.Unmarshal(payload, &req); err != nil {
		return nil, nil, err
	}
	_, pc := r.pointsConfig()
	milestone, err := r.journal.CreateEntry(strings.TrimSpace(req.Title), req.Content, req.Mood, r.awardValue(pc.Journal))
	if err != nil {
		return nil, nil, err
	}
	return map[string]bool{"created": true}, completionEvents(milestone), nil
}

func (r *runtime) updateJournal(payload []byte) (any, []string, error) {
	var req struct {
		ID      uint   `json:"id"`
		Title   string `json:"title"`
		Content string `json:"content"`
		Mood    string `json:"mood"`
	}
	if err := json.Unmarshal(payload, &req); err != nil {
		return nil, nil, err
	}
	e, err := r.journal.GetEntry(strconv.FormatUint(uint64(req.ID), 10))
	if err != nil {
		return nil, nil, err
	}
	if strings.TrimSpace(req.Title) != "" {
		e.Title = strings.TrimSpace(req.Title)
	}
	if req.Content != "" {
		e.Content = req.Content
	}
	if req.Mood != "" {
		e.Mood = req.Mood
	}
	if err := r.journal.UpdateEntry(&e); err != nil {
		return nil, nil, err
	}
	return toJournalDTO(e), nil, nil
}

func (r *runtime) deleteJournal(payload []byte) (any, []string, error) {
	var req idPayload
	if err := json.Unmarshal(payload, &req); err != nil {
		return nil, nil, err
	}
	if err := r.journal.DeleteEntry(strconv.FormatUint(uint64(req.ID), 10)); err != nil {
		return nil, nil, err
	}
	return map[string]bool{"deleted": true}, nil, nil
}

// --- Notes ---

func (r *runtime) listNotes() (any, []string, error) {
	notes, err := r.note.ListNotes()
	if err != nil {
		return nil, nil, err
	}
	out := make([]NoteDTO, 0, len(notes))
	for _, n := range notes {
		out = append(out, toNoteDTO(n))
	}
	return out, nil, nil
}

func (r *runtime) getNote(payload []byte) (any, []string, error) {
	var req idPayload
	if err := json.Unmarshal(payload, &req); err != nil {
		return nil, nil, err
	}
	n, err := r.note.GetNote(int(req.ID))
	if err != nil {
		return nil, nil, err
	}
	return toNoteDTO(*n), nil, nil
}

func (r *runtime) createNote(payload []byte) (any, []string, error) {
	var req struct {
		Title   string `json:"title"`
		Content string `json:"content"`
		Labels  string `json:"labels"`
	}
	if err := json.Unmarshal(payload, &req); err != nil {
		return nil, nil, err
	}
	n, err := r.note.CreateNote(strings.TrimSpace(req.Title), req.Content, strings.TrimSpace(req.Labels))
	if err != nil {
		return nil, nil, err
	}
	return toNoteDTO(*n), nil, nil
}

func (r *runtime) updateNote(payload []byte) (any, []string, error) {
	var req struct {
		ID      uint   `json:"id"`
		Title   string `json:"title"`
		Content string `json:"content"`
		Labels  string `json:"labels"`
	}
	if err := json.Unmarshal(payload, &req); err != nil {
		return nil, nil, err
	}
	n, err := r.note.UpdateNote(int(req.ID), strings.TrimSpace(req.Title), req.Content, strings.TrimSpace(req.Labels))
	if err != nil {
		return nil, nil, err
	}
	return toNoteDTO(*n), nil, nil
}

func (r *runtime) deleteNote(payload []byte) (any, []string, error) {
	var req idPayload
	if err := json.Unmarshal(payload, &req); err != nil {
		return nil, nil, err
	}
	if err := r.note.DeleteNote(int(req.ID)); err != nil {
		return nil, nil, err
	}
	return map[string]bool{"deleted": true}, nil, nil
}

// --- Quick Dump ---

func (r *runtime) createDump(payload []byte) (any, []string, error) {
	var req struct {
		Content string `json:"content"`
	}
	if err := json.Unmarshal(payload, &req); err != nil {
		return nil, nil, err
	}
	bd, err := r.dump.CreateDump(strings.TrimSpace(req.Content))
	if err != nil {
		return nil, nil, err
	}
	return toDumpDTO(*bd), []string{"confetti"}, nil
}

func (r *runtime) listDumps() (any, []string, error) {
	dumps, err := r.dump.ListDumps()
	if err != nil {
		return nil, nil, err
	}
	out := make([]DumpDTO, 0, len(dumps))
	for _, d := range dumps {
		out = append(out, toDumpDTO(d))
	}
	return out, nil, nil
}

func (r *runtime) deleteDump(payload []byte) (any, []string, error) {
	var req idPayload
	if err := json.Unmarshal(payload, &req); err != nil {
		return nil, nil, err
	}
	if err := r.dump.DeleteDump(req.ID); err != nil {
		return nil, nil, err
	}
	return map[string]bool{"deleted": true}, nil, nil
}

// --- Summary ---

func (r *runtime) getSummary(payload []byte) (any, []string, error) {
	var req struct {
		Start string `json:"start"`
		End   string `json:"end"`
	}
	if err := json.Unmarshal(payload, &req); err != nil {
		return nil, nil, err
	}

	var start, end time.Time
	var err error
	if req.Start != "" && req.End != "" {
		start, err = time.Parse("2006-01-02", req.Start)
		if err != nil {
			return nil, nil, fmt.Errorf("invalid start date: %w", err)
		}
		end, err = time.Parse("2006-01-02", req.End)
		if err != nil {
			return nil, nil, fmt.Errorf("invalid end date: %w", err)
		}
		end = end.Add(24*time.Hour - time.Nanosecond)
	} else {
		now := time.Now()
		end = time.Date(now.Year(), now.Month(), now.Day(), 23, 59, 59, 999999999, now.Location())
		start = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).AddDate(0, 0, -6)
	}

	report, err := r.summary.GenerateSummary(start, end)
	if err != nil {
		return nil, nil, err
	}

	dailyFocus, labels, err := r.summary.GetFocusSeries(start, end)
	if err != nil {
		return nil, nil, err
	}
	dailyHabits, err := r.summary.GetHabitSeries(start, end)
	if err != nil {
		return nil, nil, err
	}
	dailyPoints, err := r.summary.GetPointSeries(start, end)
	if err != nil {
		return nil, nil, err
	}

	peakHours := make([]int, 24)
	for h, count := range report.PeakHours {
		if h >= 0 && h < 24 {
			peakHours[h] = count
		}
	}

	return SummaryDTO{
		DateRange:      report.DateRange,
		TotalPoints:    report.Points.TotalPoints,
		Focus:          report.Focus,
		Habits:         report.Habits,
		Intents:        report.Intents,
		TasksCompleted: report.TasksCompleted,
		Labels:         labels,
		DailyFocus:     dailyFocus,
		DailyHabits:    dailyHabits,
		DailyPoints:    dailyPoints,
		PeakHours:      peakHours,
	}, nil, nil
}

// --- AI ---

func (r *runtime) getAISettings() (any, []string, error) {
	provider, model, token, baseURL, err := r.ai.GetSettings()
	if err != nil {
		return nil, nil, err
	}
	return AISettingsDTO{
		Provider: provider,
		Model:    model,
		HasToken: token != "",
		BaseURL:  baseURL,
	}, nil, nil
}

func (r *runtime) saveAISettings(payload []byte) (any, []string, error) {
	var req struct {
		Provider string `json:"provider"`
		Model    string `json:"model"`
		Token    string `json:"token"`
		BaseURL  string `json:"base_url"`
	}
	if err := json.Unmarshal(payload, &req); err != nil {
		return nil, nil, err
	}
	if err := r.ai.SaveSettings(req.Provider, req.Model, req.Token, req.BaseURL); err != nil {
		return nil, nil, err
	}
	return r.getAISettings()
}

func (r *runtime) testAIConnection(payload []byte) (any, []string, error) {
	var req struct {
		Provider string `json:"provider"`
		Model    string `json:"model"`
		Token    string `json:"token"`
		BaseURL  string `json:"base_url"`
	}
	if err := json.Unmarshal(payload, &req); err != nil {
		return nil, nil, err
	}
	if req.Token == "" || req.BaseURL == "" {
		_, _, savedToken, savedBaseURL, _ := r.ai.GetSettings()
		if req.Token == "" {
			req.Token = savedToken
		}
		if req.BaseURL == "" {
			req.BaseURL = savedBaseURL
		}
	}
	if err := r.ai.TestConnection(req.Provider, req.Model, req.Token, req.BaseURL); err != nil {
		return nil, nil, err
	}
	return map[string]string{"message": "Connection successful!"}, nil, nil
}

func (r *runtime) aiChunk(payload []byte) (any, []string, error) {
	var req struct {
		Type string `json:"type"`
		ID   uint   `json:"id"`
	}
	if err := json.Unmarshal(payload, &req); err != nil {
		return nil, nil, err
	}

	var itemName string
	switch req.Type {
	case "intent":
		i, err := r.intent.GetIntent(strconv.FormatUint(uint64(req.ID), 10))
		if err != nil || i == nil {
			return nil, nil, fmt.Errorf("intent not found")
		}
		itemName = i.Name
	case "task":
		t, err := r.task.GetTask(req.ID)
		if err != nil || t == nil {
			return nil, nil, fmt.Errorf("task not found")
		}
		itemName = t.Title
	default:
		return nil, nil, fmt.Errorf("invalid chunk type: %s", req.Type)
	}

	res, err := r.ai.GenerateChunker(itemName)
	if err != nil {
		return nil, nil, err
	}

	reExtract := regexp.MustCompile(`\[\s*(?s:.*)\s*\]`)
	match := reExtract.FindString(res)
	if match == "" {
		return nil, nil, fmt.Errorf("failed to extract JSON array from AI response")
	}

	var steps []string
	if err := json.Unmarshal([]byte(match), &steps); err != nil {
		return nil, nil, err
	}

	created := make([]string, 0, len(steps))
	for _, step := range steps {
		switch req.Type {
		case "intent":
			uid := req.ID
			if t, err := r.task.CreateTask(step, &uid, nil); err == nil {
				created = append(created, t.Title)
			}
		case "task":
			if st, err := r.task.AddSubTask(req.ID, step); err == nil {
				created = append(created, st.Title)
			}
		}
	}
	return map[string]any{"created": created}, nil, nil
}

func (r *runtime) generateAIJournal(payload []byte) (any, []string, error) {
	var req struct {
		Period string `json:"period"`
	}
	if err := json.Unmarshal(payload, &req); err != nil {
		return nil, nil, err
	}
	period := req.Period
	if period == "" {
		period = "daily"
	}
	start, end := utils.GetDateRange(period)
	report, err := r.summary.GenerateSummary(start, end)
	if err != nil {
		return nil, nil, err
	}
	text, err := r.ai.GenerateJournal(report)
	if err != nil {
		return nil, nil, err
	}
	return map[string]string{
		"title":   "AI Summary: " + report.DateRange,
		"content": text,
	}, nil, nil
}

// --- Settings & Maintenance ---

func (r *runtime) getSettings() (any, []string, error) {
	uc := config.GetUserConfig()
	totalPts, _ := points.GetTotalPoints(r.gdb)
	return SettingsDTO{
		Name:            uc.Name,
		Mode:            uc.Mode,
		EditorWideWidth: uc.EditorWideWidth,
		Gamification:    uc.FeatureFlags.Gamification,
		PointsConfig:    uc.PointsConfig,
		TotalPoints:     totalPts,
	}, nil, nil
}

func (r *runtime) updateSettings(payload []byte) (any, []string, error) {
	var req struct {
		Name            *string              `json:"name"`
		EditorWideWidth *bool                `json:"editor_wide_width"`
		Gamification    *bool                `json:"gamification"`
		PointsConfig    *config.PointsConfig `json:"points_config"`
	}
	if err := json.Unmarshal(payload, &req); err != nil {
		return nil, nil, err
	}

	if err := config.UpdateUserConfig(func(uc *config.UserConfig) error {
		if req.Name != nil {
			uc.Name = strings.TrimSpace(*req.Name)
		}
		if req.EditorWideWidth != nil {
			uc.EditorWideWidth = *req.EditorWideWidth
		}
		if req.Gamification != nil {
			uc.FeatureFlags.Gamification = *req.Gamification
		}
		if req.PointsConfig != nil {
			uc.PointsConfig = *req.PointsConfig
			uc.PointsConfig.MilestoneInterval = points.NormalizeMilestoneInterval(uc.PointsConfig.MilestoneInterval)
		}
		uc.SetDefaults()
		points.SetMilestoneInterval(uc.PointsConfig.MilestoneInterval)
		return nil
	}); err != nil {
		return nil, nil, err
	}

	return r.getSettings()
}

func (r *runtime) recalibrate() (any, []string, error) {
	if err := r.task.RecalibrateTasks(); err != nil {
		return nil, nil, err
	}
	if err := r.habit.RecalibrateAll(); err != nil {
		return nil, nil, err
	}
	return map[string]bool{"recalibrated": true}, nil, nil
}

func (r *runtime) cleanSlate(payload []byte) (any, []string, error) {
	var req struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(payload, &req); err != nil {
		return nil, nil, err
	}
	switch req.Type {
	case "intent":
		if err := r.intent.DeleteAll(); err != nil {
			return nil, nil, err
		}
	case "focus":
		if err := r.focus.DeleteAll(); err != nil {
			return nil, nil, err
		}
	case "habits":
		if err := r.habit.DeleteAll(); err != nil {
			return nil, nil, err
		}
	case "journal":
		if err := r.journal.DeleteAll(); err != nil {
			return nil, nil, err
		}
	case "notes":
		if err := r.note.DeleteAll(); err != nil {
			return nil, nil, err
		}
	case "dumps":
		if err := r.dump.DeleteAll(); err != nil {
			return nil, nil, err
		}
	case "all":
		if err := r.intent.DeleteAll(); err != nil {
			return nil, nil, err
		}
		if err := r.focus.DeleteAll(); err != nil {
			return nil, nil, err
		}
		if err := r.habit.DeleteAll(); err != nil {
			return nil, nil, err
		}
		if err := r.journal.DeleteAll(); err != nil {
			return nil, nil, err
		}
		if err := r.note.DeleteAll(); err != nil {
			return nil, nil, err
		}
		if err := r.dump.DeleteAll(); err != nil {
			return nil, nil, err
		}
		for _, m := range []any{&models.SideQuest{}, &models.SubTask{}, &models.Task{}, &models.PointTransaction{}} {
			if err := r.gdb.Session(&gorm.Session{AllowGlobalUpdate: true}).Delete(m).Error; err != nil {
				return nil, nil, err
			}
		}
	default:
		return nil, nil, fmt.Errorf("unknown cleanslate type: %s", req.Type)
	}
	return map[string]bool{"cleared": true}, nil, nil
}

func (r *runtime) backupExport(payload []byte) (any, []string, error) {
	var req struct {
		Path string `json:"path"`
	}
	if err := json.Unmarshal(payload, &req); err != nil {
		return nil, nil, err
	}
	if strings.TrimSpace(req.Path) == "" {
		return nil, nil, fmt.Errorf("path cannot be empty")
	}
	if err := r.backup.Export(req.Path); err != nil {
		return nil, nil, err
	}
	return map[string]string{"path": req.Path}, nil, nil
}

func (r *runtime) backupImport(payload []byte) (any, []string, error) {
	var req struct {
		Path string `json:"path"`
	}
	if err := json.Unmarshal(payload, &req); err != nil {
		return nil, nil, err
	}
	if strings.TrimSpace(req.Path) == "" {
		return nil, nil, fmt.Errorf("path cannot be empty")
	}
	if err := r.backup.Import(req.Path); err != nil {
		return nil, nil, err
	}
	return map[string]bool{"imported": true}, nil, nil
}
