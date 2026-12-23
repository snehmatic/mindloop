package intent_test

import (
	"errors"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/snehmatic/mindloop/internal/core/intent"
	"github.com/snehmatic/mindloop/models"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

func setupTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		NamingStrategy: schema.NamingStrategy{
			SingularTable: true,
			NoLowerCase:   true,
		},
	})
	if err != nil {
		t.Fatalf("Failed to connect to test db: %v", err)
	}

	err = db.AutoMigrate(&models.Intent{}, &models.PointTransaction{}, &models.Task{})
	if err != nil {
		t.Fatalf("Failed to migrate test db: %v", err)
	}

	return db
}

func TestIntentService(t *testing.T) {
	db := setupTestDB(t)
	s := intent.NewService(intent.NewSQLRepository(db))

	// 1. Start Intent
	i, err := s.StartIntent("Test Intent")
	if err != nil {
		t.Fatalf("Failed to start intent: %v", err)
	}
	if i.Status != models.StatusActive {
		t.Errorf("Expected status 'active', got '%s'", i.Status)
	}

	// 2. List Active Intents
	active, err := s.ListActiveIntents()
	if err != nil {
		t.Fatalf("Failed to list active intents: %v", err)
	}
	if len(active) != 1 {
		t.Errorf("Expected 1 active intent, got %d", len(active))
	}

	// 3. End Intent
	id := "1"
	ended, _, err := s.EndIntent(id, 10)
	if err != nil {
		t.Fatalf("Failed to end intent: %v", err)
	}
	if ended.Status != models.StatusDone {
		t.Errorf("Expected status 'done', got '%s'", ended.Status)
	}
	if ended.EndedAt == nil {
		t.Error("Expected EndedAt to be set")
	}

	// 4. List Active Intents (should be 0)
	active, _ = s.ListActiveIntents()
	if len(active) != 0 {
		t.Errorf("Expected 0 active intents, got %d", len(active))
	}

	// 5. List All Intents (should be 1)
	all, _ := s.ListIntents()
	if len(all) != 1 {
		t.Errorf("Expected 1 total intent, got %d", len(all))
	}

	// 6. Delete Intent
	err = s.DeleteIntent(id)
	if err != nil {
		t.Fatalf("Failed to delete intent: %v", err)
	}
	all, _ = s.ListIntents()
	if len(all) != 0 {
		t.Errorf("Expected 0 intents after deletion, got %d", len(all))
	}
}

func TestSingleOngoingIntentConstraint(t *testing.T) {
	db := setupTestDB(t)
	s := intent.NewService(intent.NewSQLRepository(db))

	first, err := s.StartIntent("First Intent")
	if err != nil {
		t.Fatalf("Failed to start first intent: %v", err)
	}

	// Cannot start another while one is active
	if _, err := s.StartIntent("Second Intent"); !errors.Is(err, intent.ErrOngoingIntentExists) {
		t.Fatalf("Expected ErrOngoingIntentExists when active intent exists, got %v", err)
	}

	// Pause first intent — still cannot start another while one is paused
	if _, err := s.PauseIntent(first.ID); err != nil {
		t.Fatalf("Failed to pause first intent: %v", err)
	}
	if _, err := s.StartIntent("Second Intent"); !errors.Is(err, intent.ErrOngoingIntentExists) {
		t.Fatalf("Expected ErrOngoingIntentExists when paused intent exists, got %v", err)
	}

	// Resuming the sole paused intent succeeds
	if _, err := s.ResumeIntent(first.ID); err != nil {
		t.Fatalf("Failed to resume paused intent: %v", err)
	}

	// Simulate legacy DB state with a second paused intent; resuming it while first is active must fail
	legacyPaused := &models.Intent{Name: "Legacy Paused", Status: models.StatusPaused}
	if err := db.Create(legacyPaused).Error; err != nil {
		t.Fatalf("Failed to seed legacy paused intent: %v", err)
	}
	if _, err := s.ResumeIntent(legacyPaused.ID); !errors.Is(err, intent.ErrOngoingIntentExists) {
		t.Fatalf("Expected ErrOngoingIntentExists when resuming with another active intent, got %v", err)
	}

	// Clean up legacy paused intent and pause first; now simulate two paused intents
	if err := db.Delete(legacyPaused).Error; err != nil {
		t.Fatalf("Failed to delete legacy paused intent: %v", err)
	}
	if _, err := s.PauseIntent(first.ID); err != nil {
		t.Fatalf("Failed to pause first intent: %v", err)
	}
	secondPaused := &models.Intent{Name: "Second Paused", Status: models.StatusPaused}
	if err := db.Create(secondPaused).Error; err != nil {
		t.Fatalf("Failed to seed second paused intent: %v", err)
	}
	if _, err := s.ResumeIntent(secondPaused.ID); !errors.Is(err, intent.ErrOngoingIntentExists) {
		t.Fatalf("Expected ErrOngoingIntentExists when resuming with another paused intent, got %v", err)
	}

	// Delete second paused intent, resume and end first; starting a new intent now succeeds
	if err := db.Delete(secondPaused).Error; err != nil {
		t.Fatalf("Failed to delete second paused intent: %v", err)
	}
	if _, err := s.ResumeIntent(first.ID); err != nil {
		t.Fatalf("Failed to resume first intent: %v", err)
	}
	if _, _, err := s.EndIntent("1", 10); err != nil {
		t.Fatalf("Failed to end first intent: %v", err)
	}
	if _, err := s.StartIntent("Next Intent"); err != nil {
		t.Fatalf("Expected starting new intent after ending previous to succeed, got %v", err)
	}
}

func TestIntentDueDateManagement(t *testing.T) {
	db := setupTestDB(t)
	s := intent.NewService(intent.NewSQLRepository(db))

	due := time.Date(2026, 12, 31, 0, 0, 0, 0, time.Local)
	created, err := s.StartIntentWithDueDate("Finish Q4 roadmap", &due)
	if err != nil {
		t.Fatalf("Failed to start intent with due date: %v", err)
	}
	if created.DueDate == nil || created.DueDate.Format("2006-01-02") != "2026-12-31" {
		t.Fatalf("Expected due date 2026-12-31, got %v", created.DueDate)
	}

	updated, err := s.SetIntentDueDate("1", nil)
	if err != nil {
		t.Fatalf("Failed to clear intent due date: %v", err)
	}
	if updated.DueDate != nil {
		t.Fatalf("Expected nil due date after clearing, got %v", updated.DueDate)
	}
}
