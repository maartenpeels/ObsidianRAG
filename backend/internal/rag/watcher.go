package rag

import (
	"context"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var ignoredDirs = map[string]struct{}{
	".git":         {},
	".obsidian":    {},
	"node_modules": {},
	".pnpm-store":  {},
	".cache":       {},
	".venv":        {},
	"dist":         {},
	"build":        {},
}

// Watcher watches an Obsidian vault for Markdown file changes and keeps the
// vector store up to date.
type Watcher struct {
	store       *Store
	vaultRoot   string
	lastIndexed map[string]time.Time
}

// NewWatcher creates a new watcher for the given vault and store.
func NewWatcher(store *Store, vaultRoot string) *Watcher {
	return &Watcher{
		store:       store,
		vaultRoot:   vaultRoot,
		lastIndexed: make(map[string]time.Time),
	}
}

// Start performs an initial scan of the vault and then periodically rescans
// for changes. This is a simple implementation that avoids extra dependencies.
// It can be replaced with a fsnotify-based watcher later if needed.
func (w *Watcher) Start(ctx context.Context, interval time.Duration) error {
	// Initial full scan.
	if err := w.scanOnce(ctx); err != nil {
		return err
	}

	// Periodic rescans until context is cancelled.
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			_ = w.scanOnce(ctx)
		}
	}
}

// scanOnce walks the vault directory and upserts all Markdown files.
func (w *Watcher) scanOnce(ctx context.Context) error {
	var docs []NoteDoc

	chunker := NewDefaultChunker()

	err := filepath.WalkDir(w.vaultRoot, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if _, skip := ignoredDirs[d.Name()]; skip {
				return filepath.SkipDir
			}
			return nil
		}
		if !isMarkdown(path) {
			return nil
		}

		info, infoErr := d.Info()
		if infoErr != nil {
			log.Printf("watcher: failed to stat %s: %v", path, infoErr)
			return nil
		}

		rel, relErr := filepath.Rel(w.vaultRoot, path)
		if relErr != nil {
			rel = path
		}

		content, readErr := os.ReadFile(path)
		if readErr != nil {
			return nil
		}

		raw := string(content)
		if strings.TrimSpace(raw) == "" {
			return nil
		}

		modTime := info.ModTime()

		chunks := chunker.Chunk(raw)
		for idx, chunk := range chunks {
			chunkID := fmt.Sprintf("%s#%d", rel, idx)

			// Skip if the chunk is already in the store with the same mtime.
			if w.store.HasUpToDateNote(ctx, chunkID, modTime) {
				continue
			}

			// Also skip if we've already indexed this exact version during the
			// current process lifetime.
			if last, ok := w.lastIndexed[chunkID]; ok && !modTime.After(last) {
				continue
			}

			w.lastIndexed[chunkID] = modTime

			docs = append(docs, NoteDoc{
				ID:      chunkID,
				Content: chunk,
				Metadata: map[string]string{
					"path":  rel,
					"mtime": fmt.Sprintf("%d", modTime.Unix()),
				},
			})
		}

		return nil
	})
	if err != nil {
		return err
	}

	if len(docs) == 0 {
		return nil
	}

	return w.store.UpsertNotes(ctx, docs)
}

func isMarkdown(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	return ext == ".md" || ext == ".markdown"
}
