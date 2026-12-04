package memory

import (
	"strings"
	"testing"
)

func TestChunkItem_EmptyBody(t *testing.T) {
	item := Item{Title: "My Title", ItemType: "article"}
	chunks := ChunkItem(item, 500)
	if len(chunks) != 1 {
		t.Fatalf("expected 1 chunk, got %d", len(chunks))
	}
	if !strings.Contains(chunks[0].ChunkText, "Title: My Title") {
		t.Errorf("expected header in chunk text, got: %s", chunks[0].ChunkText)
	}
}

func TestChunkItem_ShortBodySingleChunk(t *testing.T) {
	body := "Short body that fits easily."
	item := Item{Title: "T", ItemType: "note", BodyMD: body}
	chunks := ChunkItem(item, 1000)
	if len(chunks) != 1 {
		t.Fatalf("expected 1 chunk, got %d", len(chunks))
	}
	if !strings.Contains(chunks[0].ChunkText, body) {
		t.Errorf("chunk text missing body: %s", chunks[0].ChunkText)
	}
}

func TestChunkItem_LongBodySplits(t *testing.T) {
	// Build a body guaranteed to exceed maxChars when combined with header.
	para := strings.Repeat("word ", 30) // ~150 chars per paragraph
	body := para + "\n\n" + para + "\n\n" + para
	item := Item{Title: "T", ItemType: "note", BodyMD: body}
	chunks := ChunkItem(item, 100)
	if len(chunks) < 2 {
		t.Fatalf("expected multiple chunks for long body, got %d", len(chunks))
	}
}

func TestChunkItem_IndexIncrements(t *testing.T) {
	para := strings.Repeat("x ", 40)
	body := para + "\n\n" + para + "\n\n" + para
	item := Item{Title: "T", ItemType: "note", BodyMD: body}
	chunks := ChunkItem(item, 100)
	for i, c := range chunks {
		if c.ChunkIndex != i {
			t.Errorf("chunk[%d].ChunkIndex = %d, want %d", i, c.ChunkIndex, i)
		}
	}
}

func TestChunkItem_TokenEstimateNonZero(t *testing.T) {
	item := Item{Title: "T", ItemType: "note", BodyMD: "Some words here for estimation."}
	chunks := ChunkItem(item, 500)
	if len(chunks) == 0 {
		t.Fatal("expected at least one chunk")
	}
	for _, c := range chunks {
		if c.TokenEstimate == nil || *c.TokenEstimate == 0 {
			t.Errorf("TokenEstimate should be non-zero, got %v", c.TokenEstimate)
		}
	}
}
