package memory

import (
	"testing"
)

// Mock implementation details are assumed based on the requirements.
// In a real scenario, this test file would depend on the actual implementation of NewEmbedder and Embedder.

func TestNewEmbedder(t *testing.T) {
	// Test Case 1: Empty provider string returns an Embedder whose Name() is "hash-1536" and Dimensions() is 1536
	t.Run("EmptyProvider", func(t *testing.T) {
		embedder, err := NewEmbedder("", "", "")
		if err != nil {
			t.Fatalf("Expected no error for empty provider, got error: %v", err)
		}
		if embedder.Name() != "hash-1536" {
			t.Errorf("Expected Name() to be \"hash-1536\", got %s", embedder.Name())
		}
		if embedder.Dimensions() != 1536 {
			t.Errorf("Expected Dimensions() to be 1536, got %d", embedder.Dimensions())
		}
	})

	// Test Case 2: provider "hash" with a custom model name returns an Embedder whose Name() matches the custom name
	t.Run("CustomModelName", func(t *testing.T) {
		customName := "my-custom-model"
		provider := "hash"
		embedder, err := NewEmbedder(provider, "", customName)
		if err != nil {
			t.Fatalf("Expected no error for valid provider, got error: %v", err)
		}
		if embedder.Name() != customName {
			t.Errorf("Expected Name() to be \"%s\", got %s", customName, embedder.Name())
		}
	})

	// Test Case 3: an unknown provider string returns a non-nil error
	t.Run("UnknownProvider", func(t *testing.T) {
		provider := "unknown_provider"
		_, err := NewEmbedder(provider, "", "")
		if err == nil {
			t.Fatal("Expected an error for unknown provider, got nil")
		}
	})
}
