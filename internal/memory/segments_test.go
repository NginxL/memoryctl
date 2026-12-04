package memory

import (
	"testing"
)

func TestSplitIntoSegments(t *testing.T) {
	// Test Case 1: Empty body returns nil
	t.Run("EmptyBody", func(t *testing.T) {
		segments := splitIntoSegments("", 100)
		if segments != nil {
			t.Errorf("splitIntoSegments(\"\") returned %v, want nil", segments)
		}
	})

	// Test Case 2: Short body under limit returns one segment
	t.Run("ShortBodyUnderLimit", func(t *testing.T) {
		body := "This is a short text."
		maxChars := 100
		segments := splitIntoSegments(body, maxChars)
		if len(segments) != 1 || segments[0] != body {
			t.Errorf("splitIntoSegments(\"%s\", %d) returned %v, want [%s]", body, maxChars, segments, body)
		}
	})

	// Test Case 3: Two paragraphs separated by a blank line return two segments
	t.Run("TwoParagraphs", func(t *testing.T) {
		body := "First paragraph.\n\nSecond paragraph."
		maxChars := 1000 // Large enough limit to ensure splitting logic is tested, but short enough for this case
		segments := splitIntoSegments(body, maxChars)
		if len(segments) != 2 {
			t.Errorf("splitIntoSegments(\"Two paragraphs\", %d) returned %d segments, want 2", maxChars, len(segments))
		}
	})

	// Test Case 4: Body with multiple non-empty lines (testing splitLongSegment behavior within splitIntoSegments)
	t.Run("MultipleLines", func(t *testing.T) {
		body := "Line one.\n\nLine two."
		maxChars := 10 // Small limit to force splitting on lines if they are long enough, or just test basic segmenting
		segments := splitIntoSegments(body, maxChars)
		// Based on implementation logic, it should handle the blank line correctly. If both lines are short, it should return two.
		if len(segments) != 2 {
			t.Errorf("splitIntoSegments(\"Line one.\n\nLine two.\", %d) returned %d segments, want 2", maxChars, len(segments))
		}
	})

	// Test Case 5: Body with only whitespace and newlines (should result in no segments if trimmed)
	t.Run("OnlyWhitespace", func(t *testing.T) {
		body := " \n\n  "
		maxChars := 100
		segments := splitIntoSegments(body, maxChars)
		if len(segments) != 0 {
			t.Errorf("splitIntoSegments(\"Whitespace\", %d) returned %d segments, want 0", maxChars, len(segments))
		}
	})
}

func TestSplitLongSegment(t *testing.T) {
	// Test Case 1: Text shorter than maxChars returns one element
	t.Run("ShorterThanMaxChars", func(t *testing.T) {
		text := "Short text."
		maxChars := 200
		segments := splitLongSegment(text, maxChars)
		if len(segments) != 1 || segments[0] != text {
			t.Errorf("splitLongSegment(\"%s\", %d) returned %v, want [%s]", text, maxChars, segments, text)
		}
	})

	// Test Case 2: Text exactly at maxChars (should return one element based on implementation logic: len(text) <= maxChars returns []string{text})
	t.Run("ExactlyMaxChars", func(t *testing.T) {
		text := "abcdefghijkl" // 12 chars
		maxChars := 12
		segments := splitLongSegment(text, maxChars)
		if len(segments) != 1 || segments[0] != text {
			t.Errorf("splitLongSegment(\"%s\", %d) returned %v, want [%s]", text, maxChars, segments, text)
		}
	})

	// Test Case 3: Long text splitting at line boundaries (simulating multi-line content)
	t.Run("LongTextSplittingLines", func(t *testing.T) {
		longText := "Line one.\nLine two is longer than maxChars.\nLine three."
		maxChars := 15 // Small limit to force splits
		segments := splitLongSegment(longText, maxChars)

		// Expected behavior: it should split based on lines and then sentences within lines. This test verifies splitting occurs.
		if len(segments) < 2 {
			t.Errorf("splitLongSegment(\"Multi-line text\", %d) returned %d segments, expected at least 2", maxChars, len(segments))
		}
	})

	// Test Case 4: Text with no punctuation (testing sentence splitting fallback)
	t.Run("NoPunctuation", func(t *testing.T) {
		text := "word one word two word three"
		maxChars := 10 // Should split into small chunks based on character count if no sentences are found
		segments := splitLongSegment(text, maxChars)
		// Since sentenceSplitter returns []string{text} if no punctuation is found, this tests the fallback.
		if len(segments) != 1 || segments[0] != text {
			t.Errorf("splitLongSegment(\"%s\", %d) returned %v, want [%s]", text, maxChars, segments, text)
		}
	})
}
