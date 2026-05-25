package store

import (
	"errors"
	"path/filepath"
	"testing"
)

func TestStoreCRUD(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	notes, err := s.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(notes) != 0 {
		t.Fatalf("expected empty list, got %d", len(notes))
	}

	created, err := s.Create("title", "body")
	if err != nil {
		t.Fatal(err)
	}
	if created.ID != 1 || created.Title != "title" || created.Body != "body" {
		t.Fatalf("unexpected note: %+v", created)
	}

	got, err := s.Get(1)
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "title" {
		t.Fatalf("get: %+v", got)
	}

	updated, err := s.Update(1, "new", "text")
	if err != nil {
		t.Fatal(err)
	}
	if updated.Title != "new" || updated.Body != "text" {
		t.Fatalf("update: %+v", updated)
	}

	if err := s.Delete(1); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Get(1); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected not found, got %v", err)
	}
}
