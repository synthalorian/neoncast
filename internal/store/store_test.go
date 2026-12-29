package store

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"neoncast/internal/models"
)

func TestNew(t *testing.T) {
	tmpDir := t.TempDir()
	s := New(tmpDir)

	if s == nil {
		t.Fatal("expected store, got nil")
	}
	if s.path != filepath.Join(tmpDir, "episodes.json") {
		t.Errorf("expected path %s, got %s", filepath.Join(tmpDir, "episodes.json"), s.path)
	}
}

func TestLoadEmpty(t *testing.T) {
	tmpDir := t.TempDir()
	s := New(tmpDir)

	if err := s.Load(); err != nil {
		t.Fatalf("expected no error for empty store, got %v", err)
	}

	if len(s.All()) != 0 {
		t.Errorf("expected 0 episodes, got %d", len(s.All()))
	}
}

func TestAddAndSave(t *testing.T) {
	tmpDir := t.TempDir()
	s := New(tmpDir)

	ep := models.Episode{
		Title:   "Test Episode",
		GUID:    "test-001",
		PubDate: time.Now(),
	}

	if err := s.Add(ep); err != nil {
		t.Fatalf("add episode: %v", err)
	}

	if err := s.Save(); err != nil {
		t.Fatalf("save store: %v", err)
	}

	// Verify file was created
	if _, err := os.Stat(s.path); os.IsNotExist(err) {
		t.Fatal("expected store file to exist")
	}

	// Reload and verify
	s2 := New(tmpDir)
	if err := s2.Load(); err != nil {
		t.Fatalf("load store: %v", err)
	}

	eps := s2.All()
	if len(eps) != 1 {
		t.Fatalf("expected 1 episode, got %d", len(eps))
	}
	if eps[0].GUID != "test-001" {
		t.Errorf("expected GUID test-001, got %s", eps[0].GUID)
	}
	if eps[0].Title != "Test Episode" {
		t.Errorf("expected title 'Test Episode', got %s", eps[0].Title)
	}
}

func TestAddDuplicate(t *testing.T) {
	tmpDir := t.TempDir()
	s := New(tmpDir)

	ep := models.Episode{GUID: "dup-001", Title: "First"}
	if err := s.Add(ep); err != nil {
		t.Fatalf("add first: %v", err)
	}

	if err := s.Add(ep); err == nil {
		t.Fatal("expected error for duplicate GUID, got nil")
	}
}

func TestUpdate(t *testing.T) {
	tmpDir := t.TempDir()
	s := New(tmpDir)

	ep := models.Episode{GUID: "update-001", Title: "Original"}
	_ = s.Add(ep)

	updated := models.Episode{GUID: "update-001", Title: "Updated"}
	if err := s.Update(updated); err != nil {
		t.Fatalf("update: %v", err)
	}

	eps := s.All()
	if len(eps) != 1 || eps[0].Title != "Updated" {
		t.Errorf("expected title 'Updated', got %s", eps[0].Title)
	}
}

func TestUpdateNotFound(t *testing.T) {
	tmpDir := t.TempDir()
	s := New(tmpDir)

	if err := s.Update(models.Episode{GUID: "missing"}); err == nil {
		t.Fatal("expected error for missing episode")
	}
}

func TestDelete(t *testing.T) {
	tmpDir := t.TempDir()
	s := New(tmpDir)

	_ = s.Add(models.Episode{GUID: "del-001"})
	_ = s.Add(models.Episode{GUID: "del-002"})

	if err := s.Delete("del-001"); err != nil {
		t.Fatalf("delete: %v", err)
	}

	if len(s.All()) != 1 {
		t.Errorf("expected 1 episode, got %d", len(s.All()))
	}
	if s.Has("del-001") {
		t.Error("expected del-001 to be removed")
	}
}

func TestDeleteNotFound(t *testing.T) {
	tmpDir := t.TempDir()
	s := New(tmpDir)

	if err := s.Delete("missing"); err == nil {
		t.Fatal("expected error for missing episode")
	}
}

func TestSortByDateDesc(t *testing.T) {
	tmpDir := t.TempDir()
	s := New(tmpDir)

	now := time.Now()
	_ = s.Add(models.Episode{GUID: "oldest", PubDate: now.Add(-2 * time.Hour)})
	_ = s.Add(models.Episode{GUID: "newest", PubDate: now})
	_ = s.Add(models.Episode{GUID: "middle", PubDate: now.Add(-1 * time.Hour)})

	eps := s.All()
	if len(eps) != 3 {
		t.Fatalf("expected 3 episodes, got %d", len(eps))
	}

	if eps[0].GUID != "newest" {
		t.Errorf("expected newest first, got %s", eps[0].GUID)
	}
	if eps[1].GUID != "middle" {
		t.Errorf("expected middle second, got %s", eps[1].GUID)
	}
	if eps[2].GUID != "oldest" {
		t.Errorf("expected oldest third, got %s", eps[2].GUID)
	}
}

func TestFileToTitle(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"my-episode.mp3", "My Episode"},
		{"hello_world.m4a", "Hello World"},
		{"UPPER-CASE.ogg", "Upper Case"},
		{"mixed-file_name.wav", "Mixed File Name"},
		{"noext", "Noext"},
	}

	for _, tt := range tests {
		got := FileToTitle(tt.input)
		if got != tt.expected {
			t.Errorf("FileToTitle(%q) = %q, want %q", tt.input, got, tt.expected)
		}
	}
}

func TestGenerateGUID(t *testing.T) {
	guid1 := GenerateGUID("test.mp3")
	if guid1 == "" {
		t.Error("expected non-empty GUID")
	}

	if !strings.Contains(guid1, "test-") {
		t.Errorf("expected GUID to contain 'test-', got %s", guid1)
	}
}

func TestLoadSortsByDateDesc(t *testing.T) {
	tmpDir := t.TempDir()
	eps := []models.Episode{
		{GUID: "oldest", PubDate: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)},
		{GUID: "newest", PubDate: time.Date(2024, 3, 1, 0, 0, 0, 0, time.UTC)},
		{GUID: "middle", PubDate: time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC)},
	}
	data, err := json.Marshal(eps)
	if err != nil {
		t.Fatalf("marshal episodes: %v", err)
	}
	if err := os.WriteFile(filepath.Join(tmpDir, "episodes.json"), data, 0644); err != nil {
		t.Fatalf("write store file: %v", err)
	}

	s := New(tmpDir)
	if err := s.Load(); err != nil {
		t.Fatalf("load store: %v", err)
	}

	got := s.All()
	if len(got) != 3 {
		t.Fatalf("expected 3 episodes, got %d", len(got))
	}
	wantOrder := []string{"newest", "middle", "oldest"}
	for i, want := range wantOrder {
		if got[i].GUID != want {
			t.Errorf("position %d: expected %s, got %s", i, want, got[i].GUID)
		}
	}
}

func TestGenerateGUIDUnique(t *testing.T) {
	seen := make(map[string]bool)
	names := []string{"episode.mp3", "episode.wav", "episode.m4a"}
	for i := 0; i < 1000; i++ {
		for _, name := range names {
			guid := GenerateGUID(name)
			if guid == "" {
				t.Fatal("expected non-empty GUID")
			}
			if seen[guid] {
				t.Fatalf("duplicate GUID generated: %s", guid)
			}
			seen[guid] = true
		}
	}
}

func TestConcurrentSaveDoesNotWriteCorruptJSON(t *testing.T) {
	tmpDir := t.TempDir()

	sBig := New(tmpDir)
	sSmall := New(tmpDir)
	for i := 0; i < 1000; i++ {
		ep := models.Episode{
			GUID:        fmt.Sprintf("big-%d", i),
			Description: strings.Repeat("a", 1024),
			PubDate:     time.Now(),
		}
		if err := sBig.Add(ep); err != nil {
			t.Fatalf("add big episode: %v", err)
		}
	}
	if err := sSmall.Add(models.Episode{GUID: "small", PubDate: time.Now()}); err != nil {
		t.Fatalf("add small episode: %v", err)
	}
	if err := sBig.Save(); err != nil {
		t.Fatalf("initial save: %v", err)
	}

	stopReaders := make(chan struct{})
	readerDone := make(chan error, 1)
	go func() {
		for {
			select {
			case <-stopReaders:
				readerDone <- nil
				return
			default:
			}
			data, err := os.ReadFile(sBig.path)
			if err == nil && !json.Valid(data) {
				readerDone <- fmt.Errorf("read invalid JSON of length %d during concurrent Save", len(data))
				return
			}
		}
	}()

	var wg sync.WaitGroup
	saveErrs := make(chan error, 4)
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := 0; i < 30; i++ {
			if err := sBig.Save(); err != nil {
				saveErrs <- err
				return
			}
		}
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < 60; i++ {
			if err := sSmall.Save(); err != nil {
				saveErrs <- err
				return
			}
		}
	}()
	wg.Wait()
	close(stopReaders)
	readerErr := <-readerDone
	close(saveErrs)
	for err := range saveErrs {
		if err != nil {
			t.Fatalf("save failed: %v", err)
		}
	}
	if readerErr != nil {
		t.Fatalf("reader observed corruption: %v", readerErr)
	}

	finalData, err := os.ReadFile(sBig.path)
	if err != nil {
		t.Fatalf("read final store: %v", err)
	}
	if !json.Valid(finalData) {
		t.Fatal("final store file is not valid JSON")
	}

	entries, err := os.ReadDir(tmpDir)
	if err != nil {
		t.Fatalf("read dir: %v", err)
	}
	for _, entry := range entries {
		if entry.Name() != "episodes.json" {
			t.Errorf("unexpected leftover file in store dir: %s", entry.Name())
		}
	}
}
