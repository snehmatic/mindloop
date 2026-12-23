// Package mobile exposes a thin, gomobile-friendly JSON bridge over Mindloop's
// existing Go core services and pure-Go SQLite database.
package mobile

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"sync"

	"github.com/snehmatic/mindloop/db"
	"github.com/snehmatic/mindloop/internal/config"
	"github.com/snehmatic/mindloop/internal/core/ai"
	"github.com/snehmatic/mindloop/internal/core/backup"
	"github.com/snehmatic/mindloop/internal/core/dump"
	"github.com/snehmatic/mindloop/internal/core/focus"
	"github.com/snehmatic/mindloop/internal/core/habit"
	"github.com/snehmatic/mindloop/internal/core/intent"
	"github.com/snehmatic/mindloop/internal/core/journal"
	"github.com/snehmatic/mindloop/internal/core/note"
	"github.com/snehmatic/mindloop/internal/core/points"
	"github.com/snehmatic/mindloop/internal/core/quest"
	"github.com/snehmatic/mindloop/internal/core/summary"
	"github.com/snehmatic/mindloop/internal/core/task"
	"github.com/snehmatic/mindloop/internal/utils"
	"gorm.io/gorm"
)

type runtime struct {
	dataDir string
	gdb     *gorm.DB
	journal *journal.Service
	note    *note.Service
	habit   *habit.Service
	focus   *focus.Service
	intent  *intent.Service
	quest   *quest.Service
	summary *summary.Service
	backup  *backup.Service
	task    *task.Service
	dump    *dump.Service
	ai      *ai.Service
}

var (
	rtMu sync.RWMutex
	rt   *runtime
)

// Init initializes Mindloop's on-device SQLite database, config, encryption key,
// and core services using dataDir as the app-private storage directory.
func Init(dataDir string, encKey string) error {
	if dataDir == "" {
		return fmt.Errorf("dataDir cannot be empty")
	}

	rtMu.Lock()
	defer rtMu.Unlock()

	if rt != nil {
		if err := closeLocked(); err != nil {
			return fmt.Errorf("close existing runtime: %w", err)
		}
	}

	config.SetDataDirOverride(dataDir)
	if encKey != "" {
		utils.SetEncryptionKey(encKey)
	}

	dbPath := filepath.Join(dataDir, "mindloop_local.db")
	gdb, err := db.LocalConnAt(dbPath)
	if err != nil {
		return fmt.Errorf("open sqlite db: %w", err)
	}

	uc := config.GetUserConfig()
	points.SetMilestoneInterval(uc.PointsConfig.MilestoneInterval)

	rt = &runtime{
		dataDir: dataDir,
		gdb:     gdb,
		journal: journal.NewService(journal.NewSQLRepository(gdb)),
		note:    note.NewService(note.NewSQLRepository(gdb)),
		habit:   habit.NewService(habit.NewSQLRepository(gdb)),
		focus:   focus.NewService(focus.NewSQLRepository(gdb)),
		intent:  intent.NewService(intent.NewSQLRepository(gdb)),
		quest:   quest.NewService(quest.NewSQLRepository(gdb)),
		summary: summary.NewService(gdb),
		backup:  backup.NewService(gdb),
		task:    task.NewService(task.NewSQLRepository(gdb)),
		dump:    dump.NewService(gdb),
		ai:      ai.NewService(gdb),
	}

	return nil
}

// Close releases the underlying SQLite connection.
func Close() error {
	rtMu.Lock()
	defer rtMu.Unlock()
	return closeLocked()
}

func closeLocked() error {
	if rt == nil {
		return nil
	}
	var err error
	if sqlDB, dbErr := rt.gdb.DB(); dbErr == nil {
		err = sqlDB.Close()
	}
	rt = nil
	return err
}

// Ping verifies that the Go bridge is loaded and reports initialization state.
func Ping() string {
	rtMu.RLock()
	initialized := rt != nil
	rtMu.RUnlock()
	return okJSON(map[string]any{
		"initialized": initialized,
		"version":     config.Version,
	}, nil)
}

// Call executes a named bridge action with a JSON payload and returns a JSON
// envelope: {"ok": bool, "data": ..., "events": [...], "error": "..."}.
func Call(action string, payloadJSON string) string {
	rtMu.RLock()
	r := rt
	rtMu.RUnlock()

	if r == nil {
		return errJSON("mindloop mobile bridge is not initialized")
	}

	if payloadJSON == "" {
		payloadJSON = "{}"
	}

	data, events, err := r.dispatch(action, []byte(payloadJSON))
	if err != nil {
		return errJSON(err.Error())
	}
	return okJSON(data, events)
}

func okJSON(data any, events []string) string {
	resp := Response{
		OK:     true,
		Data:   data,
		Events: events,
	}
	b, err := json.Marshal(resp)
	if err != nil {
		return errJSON("marshal response: " + err.Error())
	}
	return string(b)
}

func errJSON(msg string) string {
	b, _ := json.Marshal(Response{
		OK:    false,
		Error: msg,
	})
	return string(b)
}
