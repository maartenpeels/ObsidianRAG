package rag

import (
	"strings"
)

// SplitterKind defines how a text should be split when chunking.
type SplitterKind int

const (
	// SplitHeader splits on Markdown ATX headers ("# ", "## ", etc.).
	SplitHeader SplitterKind = iota
	// SplitDoubleNewline splits on double newlines.
	SplitDoubleNewline
	// SplitNewline splits on single newlines.
	SplitNewline
	// SplitSpace splits on spaces.
	SplitSpace
)

// Chunker turns long strings into smaller overlapping chunks using a sequence
// of splitters from coarse to fine granularity.
type Chunker struct {
	// MaxChunkSize is the target maximum size of each chunk (in bytes/runes).
	MaxChunkSize int
	// Overlap is the number of characters from the end of the previous chunk
	// that should be prepended to the next chunk.
	Overlap int
	// Splitters are applied in order. A splitter is used to break a large
	// piece into smaller pieces; if any piece is still too large, the next
	// splitter is tried, and so on.
	Splitters []SplitterKind
}

// NewDefaultChunker returns a chunker that starts with headers, then double
// newlines, then single newlines, and finally spaces.
func NewDefaultChunker() Chunker {
	return Chunker{
		MaxChunkSize: 1024 * 4, // 4 KiB of text is a reasonable default
		Overlap:      256,      // 256 chars of overlap
		Splitters: []SplitterKind{
			SplitHeader,
			SplitDoubleNewline,
			SplitNewline,
			SplitSpace,
		},
	}
}

// Chunk splits the given text into chunks using the configured splitters and
// overlap. It always returns at least one chunk when text is non-empty.
func (c Chunker) Chunk(text string) []string {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}

	raw := c.chunkRecursive(text, 0)
	return c.applyOverlap(raw)
}

func (c Chunker) chunkRecursive(text string, splitterIdx int) []string {
	if len(text) <= c.MaxChunkSize || splitterIdx >= len(c.Splitters) {
		// Base case: small enough or no more splitters -> return as is.
		return []string{text}
	}

	parts := applySplitter(c.Splitters[splitterIdx], text)
	var chunks []string

	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if len(part) <= c.MaxChunkSize {
			chunks = append(chunks, part)
		} else {
			// Too big even after this splitter; try the next splitter.
			sub := c.chunkRecursive(part, splitterIdx+1)
			chunks = append(chunks, sub...)
		}
	}

	// If for some reason we still have no chunks, fall back to the raw text.
	if len(chunks) == 0 {
		return []string{text}
	}
	return chunks
}

// applyOverlap prepends a suffix of the previous chunk to each subsequent
// chunk to create contextual overlap.
func (c Chunker) applyOverlap(chunks []string) []string {
	if c.Overlap <= 0 || len(chunks) <= 1 {
		return chunks
	}

	out := make([]string, 0, len(chunks))
	out = append(out, chunks[0])

	for i := 1; i < len(chunks); i++ {
		prev := chunks[i-1]
		curr := chunks[i]

		if c.Overlap >= len(prev) {
			out = append(out, prev+curr)
			continue
		}

		overlapStart := len(prev) - c.Overlap
		prefix := prev[overlapStart:]
		out = append(out, prefix+curr)
	}

	return out
}

// applySplitter splits text according to the given SplitterKind.
func applySplitter(kind SplitterKind, text string) []string {
	switch kind {
	case SplitHeader:
		return splitByHeader(text)
	case SplitDoubleNewline:
		return strings.Split(text, "\n\n")
	case SplitNewline:
		return strings.Split(text, "\n")
	case SplitSpace:
		return strings.Split(text, " ")
	default:
		return []string{text}
	}
}

// splitByHeader splits the text into sections starting at Markdown ATX headers.
// The header line itself is included in its section.
func splitByHeader(text string) []string {
	lines := strings.Split(text, "\n")
	var sections []string
	var current []string

	startNewSection := func() {
		if len(current) > 0 {
			sections = append(sections, strings.Join(current, "\n"))
			current = current[:0]
		}
	}

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "#") {
			// New header -> new section.
			startNewSection()
		}
		current = append(current, line)
	}
	startNewSection()

	if len(sections) == 0 {
		return []string{text}
	}
	return sections
}
