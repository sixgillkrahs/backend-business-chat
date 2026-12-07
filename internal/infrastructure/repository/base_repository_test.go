package repository

import (
	"database/sql"
	"reflect"
	"testing"
	"time"
)

func TestBuildScanDestinations_HandlesNullValues(t *testing.T) {
	type sample struct {
		ID          int
		Name        string
		Description string
		Active      bool
		CreatedAt   time.Time
	}

	var item sample
	val := reflect.ValueOf(&item).Elem()
	fieldIndexes := []int{0, 1, 2, 3, 4}

	dests, apply := buildScanDestinations(val, fieldIndexes)

	// Simulate pgx scanning non-NULL and NULL values
	if err := dests[0].(*sql.NullInt64).Scan(int64(7)); err != nil {
		t.Fatalf("scan id: %v", err)
	}
	if err := dests[1].(*sql.NullString).Scan("GET"); err != nil {
		t.Fatalf("scan name: %v", err)
	}
	if err := dests[2].(*sql.NullString).Scan(nil); err != nil {
		t.Fatalf("scan null description: %v", err)
	}
	if err := dests[3].(*sql.NullBool).Scan(nil); err != nil {
		t.Fatalf("scan null bool: %v", err)
	}
	now := time.Now().UTC().Truncate(time.Second)
	if err := dests[4].(*sql.NullTime).Scan(now); err != nil {
		t.Fatalf("scan created_at: %v", err)
	}

	apply()

	if item.ID != 7 {
		t.Errorf("expected ID 7, got %d", item.ID)
	}
	if item.Name != "GET" {
		t.Errorf("expected Name 'GET', got %q", item.Name)
	}
	if item.Description != "" {
		t.Errorf("expected empty Description for NULL, got %q", item.Description)
	}
	if item.Active != false {
		t.Errorf("expected false Active for NULL, got %v", item.Active)
	}
	if !item.CreatedAt.Equal(now) {
		t.Errorf("expected CreatedAt %v, got %v", now, item.CreatedAt)
	}
}
