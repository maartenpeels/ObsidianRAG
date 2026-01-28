package rag

import (
	"context"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	chromem "github.com/philippgille/chromem-go"
)

// NoteDoc represents a single Obsidian note (or chunk) stored in the vector DB.
type NoteDoc struct {
	ID       string
	Content  string
	Metadata map[string]string
}

// Store wraps a chromem-go DB and collection for a single Obsidian vault.
type Store struct {
	db        *chromem.DB
	col       *chromem.Collection
	vaultRoot string
}

// NewStore creates (or loads) a chromem-go DB with an associated collection
// for the given vault. embFn is the embedding function used for both documents
// and queries.
func NewStore(vaultRoot string, embFn chromem.EmbeddingFunc, persistDir string) (*Store, error) {
	var (
		db  *chromem.DB
		err error
	)
	if persistDir != "" {
		db, err = chromem.NewPersistentDB(persistDir, true)
		if err != nil {
			return nil, err
		}
	} else {
		db = chromem.NewDB()
	}

	collectionName := collectionNameForVault(vaultRoot)

	col, err := db.GetOrCreateCollection(collectionName, nil, embFn)
	if err != nil {
		return nil, err
	}

	return &Store{
		db:        db,
		col:       col,
		vaultRoot: vaultRoot,
	}, nil
}

// collectionNameForVault derives a stable collection name from the vault path.
func collectionNameForVault(vaultRoot string) string {
	// Keep it simple for now: last directory name of the vault.
	// This is only used locally, so collisions are unlikely.
	return "obsidian-" + filepath.Base(vaultRoot)
}

// UpsertNotes adds or updates the given notes in the collection.
func (s *Store) UpsertNotes(ctx context.Context, docs []NoteDoc) error {
	if len(docs) == 0 {
		return nil
	}

	chromeDocs := make([]chromem.Document, 0, len(docs))
	for _, d := range docs {
		chromeDocs = append(chromeDocs, chromem.Document{
			ID:       d.ID,
			Content:  d.Content,
			Metadata: d.Metadata,
		})
	}

	// Use all available CPUs for parallel embedding and indexing.
	return s.col.AddDocuments(ctx, chromeDocs, runtime.NumCPU())
}

// HasUpToDateNote reports whether the collection already contains a document
// for the given ID whose recorded modification time matches the given modTime.
// It uses the "mtime" field stored in the document metadata (as Unix seconds).
func (s *Store) HasUpToDateNote(ctx context.Context, id string, modTime time.Time) bool {
	doc, err := s.col.GetByID(ctx, id)
	if err != nil {
		return false
	}
	mtStr, ok := doc.Metadata["mtime"]
	if !ok {
		return false
	}
	mtSec, err := strconv.ParseInt(mtStr, 10, 64)
	if err != nil {
		return false
	}

	return mtSec == modTime.Unix()
}

// QuerySimilar returns the topK most similar notes for the given query text.
func (s *Store) QuerySimilar(ctx context.Context, query string, topK int) ([]NoteDoc, error) {
	if strings.TrimSpace(query) == "" || topK <= 0 {
		return nil, nil
	}

	results, err := s.col.Query(ctx, query, topK, nil, nil)
	if err != nil {
		return nil, err
	}

	out := make([]NoteDoc, 0, len(results))
	for _, r := range results {
		out = append(out, NoteDoc{
			ID:       r.ID,
			Content:  r.Content,
			Metadata: r.Metadata,
		})
	}
	return out, nil
}
