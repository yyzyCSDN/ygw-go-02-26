package domain

import (
	"encoding/json"
	"testing"
)

func TestBackupPlanLifecycle(t *testing.T) {
	engine := NewBackupPlan()
	if err := engine.OpenSnapshot(); err != nil {
		t.Fatal(err)
	}
	if err := engine.RegisterArtifact(BackupPlanRecord{ID: "primary", Quantity: 4, Labels: map[string]string{"zone": "a"}}); err != nil {
		t.Fatal(err)
	}
	if err := engine.ScheduleArtifact("primary", 3); err != nil {
		t.Fatal(err)
	}
	if err := engine.UnscheduleArtifact("primary", 2); err != nil {
		t.Fatal(err)
	}
	if got := engine.CountChanged(); got != 5 {
		t.Fatalf("count = %d; want 5", got)
	}
	if err := engine.CloseSnapshot(); err != nil {
		t.Fatal(err)
	}
}

func TestBackupPlanPrioritiesAndExport(t *testing.T) {
	engine := NewBackupPlan()
	_ = engine.RegisterArtifact(BackupPlanRecord{ID: "low", Quantity: 1})
	_ = engine.RegisterArtifact(BackupPlanRecord{ID: "high", Quantity: 2})
	if err := engine.PrioritizeArtifact("high", 9); err != nil {
		t.Fatal(err)
	}
	values := engine.List()
	if len(values) != 2 || values[0].ID != "high" {
		t.Fatalf("unexpected order: %#v", values)
	}
	values[0].Labels = map[string]string{"changed": "yes"}
	data, err := engine.ExportPlan()
	if err != nil || !json.Valid(data) {
		t.Fatalf("invalid export: %s, %v", data, err)
	}
}

func TestBackupPlanRejectsInvalidOperations(t *testing.T) {
	engine := NewBackupPlan()
	if err := engine.RegisterArtifact(BackupPlanRecord{}); err == nil {
		t.Fatal("expected blank id error")
	}
	if err := engine.RegisterArtifact(BackupPlanRecord{ID: "one", Quantity: 1}); err != nil {
		t.Fatal(err)
	}
	if err := engine.RegisterArtifact(BackupPlanRecord{ID: "one"}); err == nil {
		t.Fatal("expected duplicate error")
	}
	if err := engine.UnscheduleArtifact("one", 2); err == nil {
		t.Fatal("expected insufficient quantity error")
	}
	if err := engine.PrioritizeArtifact("missing", 1); err == nil {
		t.Fatal("expected missing record error")
	}
}
