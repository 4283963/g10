package extractor

import (
	"testing"
	"time"
)

func TestExtractorConstraints(t *testing.T) {
	if ExtractorTimeout != 600*time.Second {
		t.Errorf("Expected 600s timeout, got %v", ExtractorTimeout)
	}
	if MaxOutputSize != 512*1024*1024 {
		t.Errorf("Expected 512MB max output, got %d", MaxOutputSize)
	}
	if MaxConcurrentExtractors != 4 {
		t.Errorf("Expected 4 max concurrent extractors, got %d", MaxConcurrentExtractors)
	}
}

func TestTruncateString(t *testing.T) {
	tests := []struct {
		input  string
		maxLen int
		want   string
	}{
		{"short", 10, "short"},
		{"this_is_a_very_long_string", 10, "this_is_a_..."},
		{"", 10, ""},
		{"exact12345", 10, "exact12345"},
	}

	for _, tt := range tests {
		got := truncateString(tt.input, tt.maxLen)
		if got != tt.want {
			t.Errorf("truncateString(%q, %d) = %q, want %q", tt.input, tt.maxLen, got, tt.want)
		}
	}
}

func TestFindExtractorBinary(t *testing.T) {
	path := findExtractorBinary()
	if path == "" {
		t.Error("Expected non-empty path")
	}
	t.Logf("Found extractor at: %s", path)
}

func TestNewExtractorClient(t *testing.T) {
	client := NewExtractorClient()
	if client == nil {
		t.Fatal("Expected non-nil client")
	}
	if client.extractorPath == "" {
		t.Error("Expected non-empty extractor path")
	}
}

func TestConcurrencyControl(t *testing.T) {
	extractorMutex.Lock()
	if activeExtractors < 0 || activeExtractors > MaxConcurrentExtractors {
		t.Errorf("Invalid activeExtractors count: %d", activeExtractors)
	}
	extractorMutex.Unlock()
}
