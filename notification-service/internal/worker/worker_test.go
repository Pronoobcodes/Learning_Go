package worker

import (
	"testing"
	"time"
)

func TestCalculateRetryDelay(t *testing.T) {
	tests := []struct {
		attempts int32
		expected time.Duration
	}{
		{attempts: 1, expected: 10 * time.Second},
		{attempts: 2, expected: 20 * time.Second},
		{attempts: 3, expected: 40 * time.Second},
	}

	for _, tt := range tests {
		t.Run(string(rune('0'+tt.attempts)), func(t *testing.T) {
			actual := calculateRetryDelay(tt.attempts)

			if actual != tt.expected {
				t.Errorf(
					"expected %v, got %v",
					tt.expected,
					actual,
				)
			}
		})
	}
}
