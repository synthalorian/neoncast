package ingest

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"neoncast/internal/models"
	"neoncast/internal/store"
)

type publisher interface {
	Publish(ctx context.Context) error
}

// Pipeline processes audio files into episodes.
type Pipeline struct {
	store       *store.Store
	contentPath string
	baseURL     string
	publisher   publisher
}

// New creates an ingest pipeline.
func New(s *store.Store, contentPath, baseURL string, pub publisher) *Pipeline {
	return &Pipeline{
		store:       s,
		contentPath: contentPath,
		baseURL:     strings.TrimRight(baseURL, "/"),
		publisher:   pub,
	}
}

// Handle processes a single audio file.
func (p *Pipeline) Handle(path string) {
	log.Printf("ingesting: %s", path)

	if err := p.process(path); err != nil {
		log.Printf("ingest failed for %s: %v", path, err)
		return
	}

	log.Printf("ingest complete: %s", path)
}

func (p *Pipeline) process(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("stat file: %w", err)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("not a regular file: %s", path)
	}

	filename := filepath.Base(path)
	ext := strings.ToLower(filepath.Ext(filename))

	// Determine MIME type
	mimeType := "audio/mpeg"
	switch ext {
	case ".m4a":
		mimeType = "audio/mp4"
	case ".ogg":
		mimeType = "audio/ogg"
	case ".wav":
		mimeType = "audio/wav"
	}

	// Copy to content directory
	if err := os.MkdirAll(p.contentPath, 0755); err != nil {
		return fmt.Errorf("create content dir: %w", err)
	}

	destPath := filepath.Join(p.contentPath, filename)

	// Skip if already ingested (check by GUID would need filename+timestamp)
	// Instead, check if file exists and has same size
	if existing, err := os.Stat(destPath); err == nil {
		if existing.Size() == info.Size() {
			log.Printf("skipping duplicate: %s", filename)
			return nil
		}
		// Different size, use a unique filename
		destPath = uniqueDestPath(p.contentPath, filename)
	}

	if err := copyFile(path, destPath); err != nil {
		return fmt.Errorf("copy file: %w", err)
	}

	// Create episode
	guid := store.GenerateGUID(filename)
	ep := models.Episode{
		Title:      store.FileToTitle(filename),
		GUID:       guid,
		PubDate:    time.Now(),
		Duration:   0, // Phase 4 will extract real duration
		FileURL:    fmt.Sprintf("%s/episodes/%s", p.baseURL, url.PathEscape(filepath.Base(destPath))),
		FileLength: info.Size(),
		FileType:   mimeType,
		Explicit:   false,
	}

	// Try to extract description from a sidecar file
	sidecarPath := strings.TrimSuffix(path, filepath.Ext(path)) + ".txt"
	if data, err := os.ReadFile(sidecarPath); err == nil {
		ep.Description = strings.TrimSpace(string(data))
	}

	// Add to store
	if err := p.store.Add(ep); err != nil {
		return fmt.Errorf("add to store: %w", err)
	}

	if err := p.store.Save(); err != nil {
		return fmt.Errorf("save store: %w", err)
	}

	p.notifyHubs()
	return nil
}

func (p *Pipeline) notifyHubs() {
	if p.publisher == nil {
		return
	}
	go p.publisher.Publish(context.Background())
}

func uniqueDestPath(dir, filename string) string {
	ext := filepath.Ext(filename)
	base := strings.TrimSuffix(filename, ext)
	candidate := filepath.Join(dir, filename)
	for i := 1; ; i++ {
		if _, err := os.Stat(candidate); os.IsNotExist(err) {
			return candidate
		}
		candidate = filepath.Join(dir, fmt.Sprintf("%s-%d%s", base, i, ext))
	}
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}

	_, copyErr := io.Copy(out, in)
	if copyErr == nil {
		copyErr = out.Sync()
	}
	closeErr := out.Close()
	if copyErr != nil {
		os.Remove(dst)
		return copyErr
	}
	if closeErr != nil {
		os.Remove(dst)
		return closeErr
	}

	return nil
}
