package nlp_test

import (
	"testing"
	"time"

	"github.com/snehmatic/mindloop/internal/nlp"
)

func TestParseDueDate(t *testing.T) {
	if got, err := nlp.ParseDueDate("   "); err != nil || got != nil {
		t.Fatalf("expected nil, nil for empty input; got %v, %v", got, err)
	}

	got, err := nlp.ParseDueDate("2026-12-31")
	if err != nil || got == nil {
		t.Fatalf("expected valid ISO date, got %v, %v", got, err)
	}
	if got.Format("2006-01-02") != "2026-12-31" {
		t.Fatalf("expected 2026-12-31, got %s", got.Format("2006-01-02"))
	}

	got, err = nlp.ParseDueDate("tomorrow")
	if err != nil || got == nil {
		t.Fatalf("expected valid natural date for 'tomorrow', got %v, %v", got, err)
	}
	expected := time.Now().AddDate(0, 0, 1).Format("2006-01-02")
	if got.Format("2006-01-02") != expected {
		t.Fatalf("expected %s for 'tomorrow', got %s", expected, got.Format("2006-01-02"))
	}

	if _, err := nlp.ParseDueDate("not-a-real-date-xyz"); err == nil {
		t.Fatal("expected error for invalid date input")
	}
}
