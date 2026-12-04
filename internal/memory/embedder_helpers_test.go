package memory

import (
	"math"
	"testing"
)

func TestTokenizeForEmbedding(t *testing.T) {
	tests := []struct {
		input string
		want  []string
	}{
		{"", []string{"empty"}},
		{"hello world", []string{"hello", "world"}},
		{"Hello, World!", []string{"hello", "world"}},
		{"one.two,three", []string{"one", "two", "three"}},
		{"snake_case", []string{"snake_case"}},
	}
	for _, tt := range tests {
		got := tokenizeForEmbedding(tt.input)
		if len(got) != len(tt.want) {
			t.Errorf("tokenizeForEmbedding(%q) = %v, want %v", tt.input, got, tt.want)
			continue
		}
		for i := range tt.want {
			if got[i] != tt.want[i] {
				t.Errorf("tokenizeForEmbedding(%q)[%d] = %q, want %q", tt.input, i, got[i], tt.want[i])
			}
		}
	}
}

func TestHashIndex(t *testing.T) {
	// hashIndex must return a value in [0, mod).
	for _, mod := range []int{1, 10, 100} {
		idx := hashIndex("test", mod)
		if idx < 0 || idx >= mod {
			t.Errorf("hashIndex(%q, %d) = %d, out of range [0, %d)", "test", mod, idx, mod)
		}
	}
	// Same input + mod must be deterministic.
	if hashIndex("hello", 10) != hashIndex("hello", 10) {
		t.Error("hashIndex is not deterministic")
	}
	// Different inputs should (usually) produce different results.
	if hashIndex("a", 1000) == hashIndex("b", 1000) {
		t.Error("hashIndex(\"a\", 1000) == hashIndex(\"b\", 1000): unexpectedly equal")
	}
}

func TestNormalizeVector(t *testing.T) {
	t.Run("unit vector unchanged", func(t *testing.T) {
		v := []float32{1, 0, 0}
		normalizeVector(v)
		if v[0] != 1 || v[1] != 0 || v[2] != 0 {
			t.Errorf("got %v, want [1 0 0]", v)
		}
	})

	t.Run("scales to unit length", func(t *testing.T) {
		v := []float32{3, 4} // norm = 5
		normalizeVector(v)
		const eps = 1e-6
		if math.Abs(float64(v[0])-0.6) > eps || math.Abs(float64(v[1])-0.8) > eps {
			t.Errorf("got %v, want [0.6 0.8]", v)
		}
	})

	t.Run("zero vector no panic", func(t *testing.T) {
		v := []float32{0, 0, 0}
		normalizeVector(v) // must not panic
		for _, x := range v {
			if x != 0 {
				t.Errorf("zero vector modified: %v", v)
			}
		}
	})
}
