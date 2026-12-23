package v1

import (
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/rs/zerolog/log"
	"github.com/snehmatic/mindloop/internal/config"
	"github.com/snehmatic/mindloop/internal/nlp"
	"github.com/snehmatic/mindloop/models"
)

// --- Task Handlers ---

func (mlh *MindloopHandler) HandleTaskList(w http.ResponseWriter, r *http.Request) {
	tasks, err := mlh.task.ListTasks()
	if err != nil {
		log.Error().Err(err).Msg("Error listing tasks")
		http.Error(w, "Error fetching tasks", http.StatusInternalServerError)
		return
	}

	intents, _ := mlh.intent.ListIntents()
	intentMap := make(map[uint]string)
	for _, i := range intents {
		intentMap[i.ID] = i.Name
	}
	sessions, _ := mlh.focus.ListSessions()
	sessionMap := make(map[uint]string)
	for _, s := range sessions {
		sessionMap[s.ID] = s.Title
	}

	var taskViews []models.TaskView
	for _, t := range tasks {
		tv := models.ToTaskView(t)
		if tv.IntentID != nil {
			tv.IntentName = intentMap[*tv.IntentID]
		}
		if tv.FocusSessionID != nil {
			tv.FocusSessionTitle = sessionMap[*tv.FocusSessionID]
		}
		taskViews = append(taskViews, tv)
	}
	// Filter active intents and sessions for the association dropdowns
	var activeIntents []models.Intent
	for _, i := range intents {
		if i.Status == models.StatusActive {
			activeIntents = append(activeIntents, i)
		}
	}
	var activeSessions []models.FocusSession
	for _, s := range sessions {
		if s.Status == models.StatusActive {
			activeSessions = append(activeSessions, s)
		}
	}

	data := map[string]interface{}{
		"Title":          "Tasks",
		"Tasks":          taskViews,
		"ActiveIntents":  activeIntents,
		"ActiveSessions": activeSessions,
	}

	if success := r.URL.Query().Get("success"); success != "" {
		switch success {
		case "added", "true":
			data["SuccessMessage"] = "Action completed."
		case models.StatusDone:
			data["SuccessMessage"] = "Task completed successfully! Great job!"
		case "milestone":
			data["SuccessMessage"] = "🏆 MILESTONE REACHED! You are amazing! 🏆"
		}
	}
	if errStr := r.URL.Query().Get("error"); errStr != "" {
		data["ErrorMessage"] = errStr
	}

	mlh.renderTemplate(w, "tasks.html", data)
}

func (mlh *MindloopHandler) HandleTaskCreate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/tasks", http.StatusSeeOther)
		return
	}

	title := r.FormValue("title")
	intentIDStr := r.FormValue("intent_id")
	focusIDStr := r.FormValue("focus_id")
	dueDateStr := r.FormValue("due_date")
	source := r.FormValue("source") // allows redirecting back to /intent or /focus

	dueDate, err := nlp.ParseDueDate(dueDateStr)
	if err != nil {
		redirectUrl := "/tasks?error=" + url.QueryEscape(err.Error())
		if source != "" {
			redirectUrl = source + "?error=" + url.QueryEscape(err.Error())
		}
		http.Redirect(w, r, redirectUrl, http.StatusSeeOther)
		return
	}

	var intentID *uint
	if intentIDStr != "" {
		id, err := strconv.ParseUint(intentIDStr, 10, 32)
		if err == nil {
			uid := uint(id)
			intentID = &uid
		}
	}

	var focusID *uint
	if focusIDStr != "" {
		id, err := strconv.ParseUint(focusIDStr, 10, 32)
		if err == nil {
			uid := uint(id)
			focusID = &uid
		}
	}

	_, err = mlh.task.CreateTaskWithDueDate(title, intentID, focusID, dueDate)
	if err != nil {
		log.Error().Err(err).Msg("Error creating task")
		redirectUrl := "/tasks?error=Failed to create task"
		if source != "" {
			redirectUrl = source + "?error=Failed to create task"
		}
		http.Redirect(w, r, redirectUrl, http.StatusSeeOther)
		return
	}

	redirectUrl := "/tasks"
	if source != "" {
		redirectUrl = source
	}
	http.Redirect(w, r, redirectUrl, http.StatusSeeOther)
}

func (mlh *MindloopHandler) HandleTaskDueUpdate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/tasks", http.StatusSeeOther)
		return
	}

	idStr := r.FormValue("id")
	source := r.FormValue("source")
	baseRedirect := "/tasks"
	if source != "" {
		baseRedirect = source
	}

	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		http.Redirect(w, r, baseRedirect+"?error=Invalid task ID", http.StatusSeeOther)
		return
	}

	var dueDate *time.Time
	if r.FormValue("clear") != "true" {
		dueDate, err = nlp.ParseDueDate(r.FormValue("due_date"))
		if err != nil {
			http.Redirect(w, r, baseRedirect+"?error="+url.QueryEscape(err.Error()), http.StatusSeeOther)
			return
		}
	}

	if _, err := mlh.task.UpdateTaskDueDate(uint(id), dueDate); err != nil {
		log.Error().Err(err).Msg("Error updating task due date")
		http.Redirect(w, r, baseRedirect+"?error=Failed to update due date", http.StatusSeeOther)
		return
	}

	http.Redirect(w, r, baseRedirect, http.StatusSeeOther)
}

func (mlh *MindloopHandler) HandleTaskComplete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/tasks", http.StatusSeeOther)
		return
	}

	idStr := r.FormValue("id")
	id, _ := strconv.ParseUint(idStr, 10, 32)
	source := r.FormValue("source")

	uc := config.GetUserConfig()
	pointsVal := uc.PointsConfig.Task

	milestoneReached, err := mlh.task.CompleteTask(uint(id), pointsVal)
	if err != nil {
		log.Error().Err(err).Msg("Error completing task")
	}

	successCode := models.StatusDone
	if milestoneReached {
		successCode = "milestone"
	}

	redirectUrl := "/tasks?success=" + successCode
	if source != "" {
		redirectUrl = source + "?success=" + successCode
	}
	http.Redirect(w, r, redirectUrl, http.StatusSeeOther)
}

func (mlh *MindloopHandler) HandleTaskDelete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/tasks", http.StatusSeeOther)
		return
	}

	idStr := r.FormValue("id")
	id, _ := strconv.ParseUint(idStr, 10, 32)
	source := r.FormValue("source")

	err := mlh.task.DeleteTask(uint(id))
	if err != nil {
		log.Error().Err(err).Msg("Error deleting task")
	}

	redirectUrl := "/tasks"
	if source != "" {
		redirectUrl = source
	}
	http.Redirect(w, r, redirectUrl, http.StatusSeeOther)
}

func (mlh *MindloopHandler) HandleSubtaskCreate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/tasks", http.StatusSeeOther)
		return
	}

	taskIDStr := r.FormValue("task_id")
	title := r.FormValue("title")
	source := r.FormValue("source")

	taskID, err := strconv.ParseUint(taskIDStr, 10, 32)
	if err == nil {
		_, func_err := mlh.task.AddSubTask(uint(taskID), title)
		if func_err != nil {
			log.Error().Err(err).Msg("Error creating subtask")
		}
	}

	redirectUrl := "/tasks"
	if source != "" {
		redirectUrl = source
	}
	http.Redirect(w, r, redirectUrl, http.StatusSeeOther)
}

func (mlh *MindloopHandler) HandleSubtaskComplete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/tasks", http.StatusSeeOther)
		return
	}

	idStr := r.FormValue("id")
	id, _ := strconv.ParseUint(idStr, 10, 32)
	source := r.FormValue("source")

	uc := config.GetUserConfig()
	pointsVal := uc.PointsConfig.SubTask

	milestoneReached, err := mlh.task.CompleteSubTask(uint(id), pointsVal)
	if err != nil {
		log.Error().Err(err).Msg("Error completing subtask")
	}

	successCode := models.StatusDone
	if milestoneReached {
		successCode = "milestone"
	}

	redirectUrl := "/tasks?success=" + successCode
	if source != "" {
		redirectUrl = source + "?success=" + successCode
	}
	http.Redirect(w, r, redirectUrl, http.StatusSeeOther)
}

func (mlh *MindloopHandler) HandleSubtaskDelete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/tasks", http.StatusSeeOther)
		return
	}

	idStr := r.FormValue("id")
	id, _ := strconv.ParseUint(idStr, 10, 32)
	source := r.FormValue("source")

	err := mlh.task.DeleteSubTask(uint(id))
	if err != nil {
		log.Error().Err(err).Msg("Error deleting subtask")
	}

	redirectUrl := "/tasks"
	if source != "" {
		redirectUrl = source
	}
	http.Redirect(w, r, redirectUrl, http.StatusSeeOther)
}

func (mlh *MindloopHandler) HandleTaskReorder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}

	idStrs := r.Form["task"]
	var ids []uint
	for _, idStr := range idStrs {
		if id, err := strconv.ParseUint(idStr, 10, 32); err == nil {
			ids = append(ids, uint(id))
		}
	}

	if len(ids) > 0 {
		if err := mlh.task.ReorderTasks(ids); err != nil {
			log.Error().Err(err).Msg("Error reordering tasks")
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
	}
	w.WriteHeader(http.StatusOK)
}

func (mlh *MindloopHandler) HandleSubTaskReorder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}

	idStrs := r.Form["subtask"]
	var ids []uint
	for _, idStr := range idStrs {
		if id, err := strconv.ParseUint(idStr, 10, 32); err == nil {
			ids = append(ids, uint(id))
		}
	}

	if len(ids) > 0 {
		if err := mlh.task.ReorderSubTasks(ids); err != nil {
			log.Error().Err(err).Msg("Error reordering subtasks")
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
	}
	w.WriteHeader(http.StatusOK)
}
