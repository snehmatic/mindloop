package mobile

import (
	"time"

	"github.com/snehmatic/mindloop/internal/config"
	"github.com/snehmatic/mindloop/models"
)

// Response is the uniform JSON envelope returned by Call and Ping.
type Response struct {
	OK     bool     `json:"ok"`
	Data   any      `json:"data,omitempty"`
	Events []string `json:"events,omitempty"`
	Error  string   `json:"error,omitempty"`
}

type idPayload struct {
	ID uint `json:"id"`
}

type idsPayload struct {
	IDs []uint `json:"ids"`
}

type IntentDTO struct {
	ID        uint   `json:"id"`
	Name      string `json:"name"`
	Status    string `json:"status"`
	DueDate   string `json:"due_date,omitempty"`
	EndedAt   string `json:"ended_at,omitempty"`
	CreatedAt string `json:"created_at"`
}

type QuestDTO struct {
	ID        uint   `json:"id"`
	Title     string `json:"title"`
	Status    string `json:"status"`
	Note      string `json:"note,omitempty"`
	EndedAt   string `json:"ended_at,omitempty"`
	CreatedAt string `json:"created_at"`
}

type FocusDTO struct {
	ID             uint    `json:"id"`
	Title          string  `json:"title"`
	Status         string  `json:"status"`
	DurationMin    float64 `json:"duration_min"`
	PausedDuration int     `json:"paused_duration_sec"`
	LastPausedAt   string  `json:"last_paused_at,omitempty"`
	EndTime        string  `json:"end_time,omitempty"`
	Rating         int     `json:"rating"`
	CreatedAt      string  `json:"created_at"`
}

type SubTaskDTO struct {
	ID       uint   `json:"id"`
	TaskID   uint   `json:"task_id"`
	Title    string `json:"title"`
	Status   string `json:"status"`
	Position int    `json:"position"`
}

type TaskDTO struct {
	ID                uint         `json:"id"`
	Title             string       `json:"title"`
	Status            string       `json:"status"`
	IntentID          *uint        `json:"intent_id,omitempty"`
	IntentName        string       `json:"intent_name,omitempty"`
	FocusSessionID    *uint        `json:"focus_session_id,omitempty"`
	FocusSessionTitle string       `json:"focus_session_title,omitempty"`
	Position          int          `json:"position"`
	DueDate           string       `json:"due_date,omitempty"`
	SubTasks          []SubTaskDTO `json:"sub_tasks"`
	CreatedAt         string       `json:"created_at"`
}

type HabitCardDTO struct {
	ID          uint   `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Interval    string `json:"interval"`
	TargetCount int    `json:"target_count"`
	ActualCount int    `json:"actual_count"`
	ProgressPct int    `json:"progress_pct"`
	Momentum    int    `json:"momentum"`
	EndDate     string `json:"end_date,omitempty"`
	IsEnded     bool   `json:"is_ended"`
	CreatedAt   string `json:"created_at"`
}

type HabitDetailDTO struct {
	Habit    HabitCardDTO       `json:"habit"`
	Streak   int                `json:"streak"`
	Heatmap  map[string]float64 `json:"heatmap"`
	TotalLog int                `json:"total_logs"`
}

type JournalDTO struct {
	ID        uint   `json:"id"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	Mood      string `json:"mood"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type NoteDTO struct {
	ID        uint   `json:"id"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	Labels    string `json:"labels"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type DumpDTO struct {
	ID        uint   `json:"id"`
	Content   string `json:"content"`
	CreatedAt string `json:"created_at"`
}

type DashboardDTO struct {
	UserName      string         `json:"user_name"`
	TotalPoints   int            `json:"total_points"`
	FocusMinutes  int            `json:"focus_minutes_today"`
	ActiveFocus   *FocusDTO      `json:"active_focus,omitempty"`
	CurrentIntent *IntentDTO     `json:"current_intent,omitempty"`
	CurrentQuest  *QuestDTO      `json:"current_quest,omitempty"`
	PendingTasks  []TaskDTO      `json:"pending_tasks"`
	ActiveHabits  []HabitCardDTO `json:"active_habits"`
}

type SummaryDTO struct {
	DateRange      string               `json:"date_range"`
	TotalPoints    int                  `json:"total_points"`
	Focus          models.FocusStats    `json:"focus"`
	Habits         []models.HabitStats  `json:"habits"`
	Intents        []models.IntentStats `json:"intents"`
	TasksCompleted int                  `json:"tasks_completed"`
	Labels         []string             `json:"labels"`
	DailyFocus     []float64            `json:"daily_focus"`
	DailyHabits    []int                `json:"daily_habits"`
	DailyPoints    []int                `json:"daily_points"`
	PeakHours      []int                `json:"peak_hours"`
}

type SettingsDTO struct {
	Name            string              `json:"name"`
	Mode            string              `json:"mode"`
	EditorWideWidth bool                `json:"editor_wide_width"`
	Gamification    bool                `json:"gamification"`
	PointsConfig    config.PointsConfig `json:"points_config"`
	TotalPoints     int                 `json:"total_points"`
}

type AISettingsDTO struct {
	Provider string `json:"provider"`
	Model    string `json:"model"`
	HasToken bool   `json:"has_token"`
	BaseURL  string `json:"base_url"`
}

func fmtTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

func fmtTimePtr(t *time.Time) string {
	if t == nil || t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

func fmtDatePtr(t *time.Time) string {
	if t == nil || t.IsZero() {
		return ""
	}
	return t.Format("2006-01-02")
}

func toIntentDTO(i *models.Intent) *IntentDTO {
	if i == nil {
		return nil
	}
	return &IntentDTO{
		ID:        i.ID,
		Name:      i.Name,
		Status:    i.Status,
		DueDate:   fmtDatePtr(i.DueDate),
		EndedAt:   fmtTimePtr(i.EndedAt),
		CreatedAt: fmtTime(i.CreatedAt),
	}
}

func toQuestDTO(q *models.SideQuest) *QuestDTO {
	if q == nil {
		return nil
	}
	return &QuestDTO{
		ID:        q.ID,
		Title:     q.Title,
		Status:    q.Status,
		Note:      q.Note,
		EndedAt:   fmtTimePtr(q.EndedAt),
		CreatedAt: fmtTime(q.CreatedAt),
	}
}

func toFocusDTO(f *models.FocusSession) *FocusDTO {
	if f == nil {
		return nil
	}
	dur := f.Duration
	if f.EndTime.IsZero() {
		secs := time.Since(f.CreatedAt).Seconds() - float64(f.PausedDuration)
		if f.Status == models.StatusPaused && f.LastPausedAt != nil {
			secs -= time.Since(*f.LastPausedAt).Seconds()
		}
		if secs < 0 {
			secs = 0
		}
		dur = secs / 60.0
	}
	return &FocusDTO{
		ID:             f.ID,
		Title:          f.Title,
		Status:         f.Status,
		DurationMin:    dur,
		PausedDuration: f.PausedDuration,
		LastPausedAt:   fmtTimePtr(f.LastPausedAt),
		EndTime:        fmtTime(f.EndTime),
		Rating:         f.Rating,
		CreatedAt:      fmtTime(f.CreatedAt),
	}
}

func toTaskDTO(t models.Task, intentNames map[uint]string, focusTitles map[uint]string) TaskDTO {
	subs := make([]SubTaskDTO, len(t.SubTasks))
	for i, st := range t.SubTasks {
		subs[i] = SubTaskDTO{
			ID:       st.ID,
			TaskID:   st.TaskID,
			Title:    st.Title,
			Status:   st.Status,
			Position: st.Position,
		}
	}
	dto := TaskDTO{
		ID:             t.ID,
		Title:          t.Title,
		Status:         t.Status,
		IntentID:       t.IntentID,
		FocusSessionID: t.FocusSessionID,
		Position:       t.Position,
		DueDate:        fmtDatePtr(t.DueDate),
		SubTasks:       subs,
		CreatedAt:      fmtTime(t.CreatedAt),
	}
	if t.IntentID != nil {
		dto.IntentName = intentNames[*t.IntentID]
	}
	if t.FocusSessionID != nil {
		dto.FocusSessionTitle = focusTitles[*t.FocusSessionID]
	}
	return dto
}

func toJournalDTO(j models.JournalEntry) JournalDTO {
	return JournalDTO{
		ID:        j.ID,
		Title:     j.Title,
		Content:   j.Content,
		Mood:      j.Mood,
		CreatedAt: fmtTime(j.CreatedAt),
		UpdatedAt: fmtTime(j.UpdatedAt),
	}
}

func toNoteDTO(n models.Note) NoteDTO {
	return NoteDTO{
		ID:        n.ID,
		Title:     n.Title,
		Content:   n.Content,
		Labels:    n.Labels,
		CreatedAt: fmtTime(n.CreatedAt),
		UpdatedAt: fmtTime(n.UpdatedAt),
	}
}

func toDumpDTO(d models.BrainDump) DumpDTO {
	return DumpDTO{
		ID:        d.ID,
		Content:   d.Content,
		CreatedAt: fmtTime(d.CreatedAt),
	}
}
