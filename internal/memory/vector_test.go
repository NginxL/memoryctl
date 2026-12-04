package memory

import (
	"math"
	"testing"
)

// TestCosineSimilarity tests the cosineSimilarity function.
func TestCosineSimilarity(t *testing.T) {
	tests := []struct {
		name     string
		vecA     []float32
		vecB     []float32
		expected float64
	}{
		{
			name:     "identical vectors",
			vecA:     []float32{1.0, 2.0, 3.0},
			vecB:     []float32{1.0, 2.0, 3.0},
			expected: 1.0,
		},
		{
			name:     "orthogonal vectors",
			vecA:     []float32{1.0, 0.0},
			vecB:     []float32{0.0, 1.0},
			expected: 0.0,
		},
		{
			name:     "mismatched length (A shorter)",
			vecA:     []float32{1.0, 2.0},
			vecB:     []float32{1.0, 2.0, 3.0},
			expected: 0.0, // Should return 0 for mismatched lengths
		},
		{
			name:     "empty vectors",
			vecA:     []float32{},
			vecB:     []float32{},
			expected: 0.0, // Should return 0 for empty vectors
		},
		{
			name:     "one zero vector",
			vecA:     []float32{1.0, 0.0},
			vecB:     []float32{0.0, 0.0},
			expected: 0.0, // Norm B is 0, should return 0
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := cosineSimilarity(tt.vecA, tt.vecB)
			if math.Abs(got-tt.expected) > 1e-6 {
				t.Errorf("cosineSimilarity(%v, %v) = %v, want %v", tt.vecA, tt.vecB, got, tt.expected)
			}
		})
	}
}

// TestVectorLiteral tests the vectorLiteral function.
func TestVectorLiteral(t *testing.T) {
	tests := []struct {
		name     string
		input    []float32
		expected string
	}{
		{
			name:     "standard vector",
			input:    []float32{1.0, 2.5, -3.0},
			expected: "[1.000000,2.500000,-3.000000]",
		},
		{
			name:     "empty vector",
			input:    []float32{},
			expected: "[]",
		},
		{
			name:     "single element vector",
			input:    []float32{42.0},
			expected: "[42.000000]",
		},
		{
			name:     "zero vector",
			input:    []float32{0.0, 0.0},
			expected: "[0.000000,0.000000]",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := vectorLiteral(tt.input)
			if got != tt.expected {
				t.Errorf("vectorLiteral(%v) = %q, want %q", tt.input, got, tt.expected)
			}
		})
	}
}

// TestParseEmbeddingJSON tests the parseEmbeddingJSON function.
func TestParseEmbeddingJSON(t *testing.T) {
	tests := []struct {
		name      string
		input     []byte
		expected  []float32
		expectNil bool // If true, expects nil result for empty/null input
	}{
		{
			name:     "valid JSON",
			input:    []byte(`[1.0, 2.5, -3.0]`),
			expected: []float32{1.0, 2.5, -3.0},
		},
		{
			name:      "empty byte slice",
			input:     []byte{},
			expected:  nil,
			expectNil: true,
		},
		{
			name:      "null string",
			input:     []byte("null"),
			expected:  nil,
			expectNil: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseEmbeddingJSON(tt.input)
			if tt.expectNil {
				if err != nil {
					t.Fatalf("parseEmbeddingJSON(%q) returned error unexpectedly: %v", string(tt.input), err)
				}
				if got != nil {
					t.Errorf("parseEmbeddingJSON(%q) = %v, want nil", tt.input, got)
				}
			} else {
				if err != nil {
					t.Fatalf("parseEmbeddingJSON(%q) returned error unexpectedly: %v", string(tt.input), err)
				}
				if len(got) != len(tt.expected) {
					t.Errorf("parseEmbeddingJSON(%q) returned length %d, want %d", string(tt.input), len(got), len(tt.expected))
				}
				for i := range got {
					if math.Abs(float64(got[i])-float64(tt.expected[i])) > 1e-6 {
						t.Errorf("parseEmbeddingJSON(%q) = %v, want %v", tt.input, got, tt.expected)
					}
				}
			}
		})
	}
}
