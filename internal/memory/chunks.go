package memory

import (
	"encoding/json"
	"regexp"
	"strings"
	"unicode/utf8"
)

const (
	DefaultChunkMaxChars = 1200
)

type CreateChunkInput struct {
	ChunkIndex    int
	ChunkText     string
	TokenEstimate *int32
	Metadata      []byte
}

type Chunk struct {
	ID                  int64           `json:"id"`
	ProjectKey          string          `json:"project_key"`
	ItemID              int64           `json:"item_id"`
	ChunkIndex          int32           `json:"chunk_index"`
	ChunkText           string          `json:"chunk_text"`
	TokenEstimate       *int32          `json:"token_estimate,omitempty"`
	EmbeddingModel      string          `json:"embedding_model,omitempty"`
	EmbeddingDimensions *int32          `json:"embedding_dimensions,omitempty"`
	EmbeddingJSON       []float32       `json:"embedding,omitempty"`
	Metadata            json.RawMessage `json:"metadata"`
	CreatedAt           string          `json:"created_at"`
}

func ChunkItem(item Item, maxChars int) []CreateChunkInput {
	if maxChars <= 0 {
		maxChars = DefaultChunkMaxChars
	}

	headerParts := []string{
		"Title: " + item.Title,
		"Type: " + item.ItemType,
	}
	if item.Platform != "" {
		headerParts = append(headerParts, "Platform: "+item.Platform)
	}
	if item.Area != "" {
		headerParts = append(headerParts, "Area: "+item.Area)
	}
	if item.Summary != "" {
		headerParts = append(headerParts, "Summary: "+item.Summary)
	}
	header := strings.Join(headerParts, "\n")

	bodyParts := splitIntoSegments(strings.TrimSpace(item.BodyMD), maxChars/2)
	chunks := make([]CreateChunkInput, 0, len(bodyParts)+1)
	if len(bodyParts) == 0 {
		text := strings.TrimSpace(header)
		if text != "" {
			chunks = append(chunks, makeChunk(0, text))
		}
		return chunks
	}

	current := header
	chunkIndex := 0
	for _, part := range bodyParts {
		candidate := current + "\n\n" + part
		if len(candidate) <= maxChars {
			current = candidate
			continue
		}

		current = strings.TrimSpace(current)
		if current != "" {
			chunks = append(chunks, makeChunk(chunkIndex, current))
			chunkIndex++
		}
		current = strings.TrimSpace(header + "\n\n" + part)
		if len(current) > maxChars {
			for _, sub := range splitLongSegment(current, maxChars) {
				chunks = append(chunks, makeChunk(chunkIndex, sub))
				chunkIndex++
			}
			current = ""
		}
	}

	current = strings.TrimSpace(current)
	if current != "" {
		chunks = append(chunks, makeChunk(chunkIndex, current))
	}

	return chunks
}

func makeChunk(index int, text string) CreateChunkInput {
	tokenEstimate := int32(len(strings.Fields(text)))
	metadata := []byte(`{"chunker":"memoryctl"}`)
	return CreateChunkInput{
		ChunkIndex:    index,
		ChunkText:     text,
		TokenEstimate: &tokenEstimate,
		Metadata:      metadata,
	}
}

func splitIntoSegments(body string, maxSegmentChars int) []string {
	body = strings.TrimSpace(body)
	if body == "" {
		return nil
	}
	parts := blankLineSplitter.Split(body, -1)
	segments := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if len(part) <= maxSegmentChars || maxSegmentChars <= 0 {
			segments = append(segments, part)
			continue
		}
		segments = append(segments, splitLongSegment(part, maxSegmentChars)...)
	}
	return segments
}

func splitLongSegment(text string, maxChars int) []string {
	if maxChars <= 0 || len(text) <= maxChars {
		return []string{text}
	}
	lines := strings.Split(text, "\n")
	segments := make([]string, 0)
	current := ""
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		candidate := line
		if current != "" {
			candidate = current + "\n" + line
		}
		if len(candidate) <= maxChars {
			current = candidate
			continue
		}
		if current != "" {
			segments = append(segments, current)
			current = ""
		}
		for _, sentence := range sentenceSplitter(line) {
			if len(sentence) <= maxChars {
				segments = append(segments, sentence)
				continue
			}
			// If a sentence is longer than maxChars, treat it as one segment to prevent byte splitting fragmentation.
			segments = append(segments, sentence)
		}
	}
	if strings.TrimSpace(current) != "" {
		segments = append(segments, current)
	}
	return segments
}

func sentenceSplitter(text string) []string {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	result := make([]string, 0)
	start := 0
	for index, r := range text {
		if r != '.' && r != '!' && r != '?' {
			continue
		}
		nextIndex := index + utf8.RuneLen(r)
		if nextIndex < len(text) {
			next, _ := utf8.DecodeRuneInString(text[nextIndex:])
			if next != ' ' && next != '\n' && next != '\t' {
				continue
			}
		}
		segment := strings.TrimSpace(text[start:nextIndex])
		if segment != "" {
			result = append(result, segment)
		}
		start = nextIndex
	}
	if start < len(text) {
		segment := strings.TrimSpace(text[start:])
		if segment != "" {
			result = append(result, segment)
		}
	}
	if len(result) == 0 {
		return []string{text}
	}
	return result
}

var (
	blankLineSplitter = regexp.MustCompile(`\n\s*\n+`)
)
