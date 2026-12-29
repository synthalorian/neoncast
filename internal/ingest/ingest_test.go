package ingest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"neoncast/internal/store"
)

func TestNew(t *testing.T) {
	tmpDir := t.TempDir()
	st := store.New(tmpDir)

	p := New(st, tmpDir, "http://localhost:8080", nil)
	if p == nil {
		t.Fatal("expected pipeline, got nil")
	}
}

func TestProcessFile(t *testing.T) {
	tmpDir := t.TempDir()
	contentDir := t.TempDir()
	st := store.New(tmpDir)

	p := New(st, contentDir, "http://localhost:8080", nil)

	// Create a fake mp3 file
	srcFile := filepath.Join(tmpDir, "my-test-episode.mp3")
	content := []byte("fake mp3 content for testing")
	if err := os.WriteFile(srcFile, content, 0644); err != nil {
		t.Fatalf("create test file: %v", err)
	}

	p.Handle(srcFile)

	// Check store has the episode
	eps := st.All()
	if len(eps) != 1 {
		t.Fatalf("expected 1 episode, got %d", len(eps))
	}

	ep := eps[0]
	if ep.Title != "My Test Episode" {
		t.Errorf("expected title 'My Test Episode', got %s", ep.Title)
	}
	if ep.FileType != "audio/mpeg" {
		t.Errorf("expected audio/mpeg, got %s", ep.FileType)
	}
	if ep.FileLength != int64(len(content)) {
		t.Errorf("expected length %d, got %d", len(content), ep.FileLength)
	}
	if !strings.HasSuffix(ep.FileURL, "/my-test-episode.mp3") {
		t.Errorf("expected URL ending with /my-test-episode.mp3, got %s", ep.FileURL)
	}

	// Check file was copied
	copiedFile := filepath.Join(contentDir, "my-test-episode.mp3")
	if _, err := os.Stat(copiedFile); os.IsNotExist(err) {
		t.Error("expected file to be copied to content directory")
	}
}

func TestProcessWithSidecar(t *testing.T) {
	tmpDir := t.TempDir()
	contentDir := t.TempDir()
	st := store.New(tmpDir)

	p := New(st, contentDir, "http://localhost:8080", nil)

	// Create mp3 + sidecar description
	srcFile := filepath.Join(tmpDir, "described.mp3")
	_ = os.WriteFile(srcFile, []byte("audio"), 0644)
	_ = os.WriteFile(filepath.Join(tmpDir, "described.txt"), []byte("This is the episode description."), 0644)

	p.Handle(srcFile)

	eps := st.All()
	if len(eps) != 1 {
		t.Fatalf("expected 1 episode, got %d", len(eps))
	}

	if eps[0].Description != "This is the episode description." {
		t.Errorf("expected description from sidecar, got %q", eps[0].Description)
	}
}

func TestProcessDuplicate(t *testing.T) {
	tmpDir := t.TempDir()
	contentDir := t.TempDir()
	st := store.New(tmpDir)

	p := New(st, contentDir, "http://localhost:8080", nil)

	srcFile := filepath.Join(tmpDir, "dup.mp3")
	_ = os.WriteFile(srcFile, []byte("audio"), 0644)

	// Process twice
	p.Handle(srcFile)
	p.Handle(srcFile)

	eps := st.All()
	if len(eps) != 1 {
		t.Errorf("expected 1 episode (duplicate skipped), got %d", len(eps))
	}
}

func TestProcessM4A(t *testing.T) {
	tmpDir := t.TempDir()
	contentDir := t.TempDir()
	st := store.New(tmpDir)

	p := New(st, contentDir, "http://localhost:8080", nil)

	srcFile := filepath.Join(tmpDir, "episode.m4a")
	_ = os.WriteFile(srcFile, []byte("audio"), 0644)

	p.Handle(srcFile)

	eps := st.All()
	if len(eps) != 1 {
		t.Fatalf("expected 1 episode, got %d", len(eps))
	}

	if eps[0].FileType != "audio/mp4" {
		t.Errorf("expected audio/mp4 for m4a, got %s", eps[0].FileType)
	}
}

func TestProcessOGG(t *testing.T) {
	tmpDir := t.TempDir()
	contentDir := t.TempDir()
	st := store.New(tmpDir)

	p := New(st, contentDir, "http://localhost:8080", nil)

	srcFile := filepath.Join(tmpDir, "episode.ogg")
	_ = os.WriteFile(srcFile, []byte("audio"), 0644)

	p.Handle(srcFile)

	eps := st.All()
	if len(eps) != 1 {
		t.Fatalf("expected 1 episode, got %d", len(eps))
	}

	if eps[0].FileType != "audio/ogg" {
		t.Errorf("expected audio/ogg for ogg, got %s", eps[0].FileType)
	}
}

func TestCopyFile(t *testing.T) {
	tmpDir := t.TempDir()
	src := filepath.Join(tmpDir, "src.txt")
	dst := filepath.Join(tmpDir, "dst.txt")

	content := []byte("hello world test content")
	_ = os.WriteFile(src, content, 0644)

	if err := copyFile(src, dst); err != nil {
		t.Fatalf("copy file: %v", err)
	}

	copied, err := os.ReadFile(dst)
	if err != nil {
		t.Fatalf("read copied file: %v", err)
	}

	if string(copied) != string(content) {
		t.Errorf("copied content mismatch: got %q, want %q", copied, content)
	}
}

func TestProcessWithUppercaseExtensionSidecar(t *testing.T) {
	tests := []struct {
		ext      string
		wantMIME string
	}{
		{".MP3", "audio/mpeg"},
		{".M4A", "audio/mp4"},
		{".WAV", "audio/wav"},
	}

	for _, tt := range tests {
		t.Run(tt.ext, func(t *testing.T) {
			tmpDir := t.TempDir()
			contentDir := t.TempDir()
			st := store.New(t.TempDir())
			p := New(st, contentDir, "http://localhost:8080", nil)

			srcFile := filepath.Join(tmpDir, "My-Episode"+tt.ext)
			if err := os.WriteFile(srcFile, []byte("fake audio data"), 0644); err != nil {
				t.Fatalf("write audio: %v", err)
			}
			if err := os.WriteFile(filepath.Join(tmpDir, "My-Episode.txt"), []byte("  Sidecar description.\n"), 0644); err != nil {
				t.Fatalf("write sidecar: %v", err)
			}

			if err := p.process(srcFile); err != nil {
				t.Fatalf("process: %v", err)
			}

			eps := st.All()
			if len(eps) != 1 {
				t.Fatalf("expected 1 episode, got %d", len(eps))
			}
			if eps[0].Description != "Sidecar description." {
				t.Errorf("expected sidecar description, got %q", eps[0].Description)
			}
			if eps[0].FileType != tt.wantMIME {
				t.Errorf("expected MIME %s, got %s", tt.wantMIME, eps[0].FileType)
			}
			if eps[0].Title != "My Episode" {
				t.Errorf("expected title 'My Episode', got %q", eps[0].Title)
			}
		})
	}
}

func TestProcessRejectsNonRegularFile(t *testing.T) {
	tmpDir := t.TempDir()
	contentDir := filepath.Join(tmpDir, "content")
	st := store.New(t.TempDir())
	p := New(st, contentDir, "http://localhost:8080", nil)

	dirPath := filepath.Join(tmpDir, "fake-episode.mp3")
	if err := os.Mkdir(dirPath, 0755); err != nil {
		t.Fatalf("mkdir source dir: %v", err)
	}

	if err := p.process(dirPath); err == nil {
		t.Fatal("expected error when processing a directory")
	}
	if len(st.All()) != 0 {
		t.Fatalf("expected empty store, got %d episodes", len(st.All()))
	}
	if _, err := os.Stat(filepath.Join(contentDir, "fake-episode.mp3")); !os.IsNotExist(err) {
		t.Errorf("expected no destination file for directory, stat err = %v", err)
	}
}

func TestCopyFileErrorCleansDestination(t *testing.T) {
	srcDir := t.TempDir()
	dst := filepath.Join(t.TempDir(), "partial.mp3")

	if err := copyFile(srcDir, dst); err == nil {
		t.Fatal("expected copy error when source is a directory")
	}
	if _, err := os.Stat(dst); !os.IsNotExist(err) {
		t.Errorf("expected partial destination to be removed, stat err = %v", err)
	}
}

func TestProcessSameFilenameCollision(t *testing.T) {
	contentDir := t.TempDir()
	st := store.New(t.TempDir())
	p := New(st, contentDir, "http://localhost:8080", nil)

	payloads := map[int]string{
		100: strings.Repeat("a", 100),
		200: strings.Repeat("b", 200),
		300: strings.Repeat("c", 300),
	}
	for _, size := range []int{100, 200, 300} {
		srcDir := t.TempDir()
		src := filepath.Join(srcDir, "collision.mp3")
		if err := os.WriteFile(src, []byte(payloads[size]), 0644); err != nil {
			t.Fatalf("write source %d: %v", size, err)
		}
		if err := p.process(src); err != nil {
			t.Fatalf("process %d: %v", size, err)
		}
	}

	eps := st.All()
	if len(eps) != 3 {
		t.Fatalf("expected 3 episodes, got %d", len(eps))
	}
	seenGUID := make(map[string]bool)
	seenURL := make(map[string]bool)
	for _, ep := range eps {
		if seenGUID[ep.GUID] {
			t.Errorf("duplicate GUID %q", ep.GUID)
		}
		seenGUID[ep.GUID] = true
		if seenURL[ep.FileURL] {
			t.Errorf("duplicate FileURL %q", ep.FileURL)
		}
		seenURL[ep.FileURL] = true

		data, err := os.ReadFile(filepath.Join(contentDir, filepath.Base(ep.FileURL)))
		if err != nil {
			t.Fatalf("read stored media %s: %v", ep.FileURL, err)
		}
		want, ok := payloads[int(ep.FileLength)]
		if !ok {
			t.Fatalf("unexpected FileLength %d for %s", ep.FileLength, ep.FileURL)
		}
		if string(data) != want {
			t.Errorf("stored media content mismatch for %s (length %d)", ep.FileURL, ep.FileLength)
		}
	}
}

func TestProcessEscapesFileURL(t *testing.T) {
	tmpDir := t.TempDir()
	contentDir := t.TempDir()
	st := store.New(t.TempDir())
	p := New(st, contentDir, "http://localhost:8080/", nil)

	src := filepath.Join(tmpDir, "ep 1 #2.mp3")
	if err := os.WriteFile(src, []byte("audio"), 0644); err != nil {
		t.Fatalf("write source: %v", err)
	}
	if err := p.process(src); err != nil {
		t.Fatalf("process: %v", err)
	}

	eps := st.All()
	if len(eps) != 1 {
		t.Fatalf("expected 1 episode, got %d", len(eps))
	}
	want := "http://localhost:8080/episodes/ep%201%20%232.mp3"
	if eps[0].FileURL != want {
		t.Errorf("expected FileURL %q, got %q", want, eps[0].FileURL)
	}
}
