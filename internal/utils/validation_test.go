package utils

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIsValidURL(t *testing.T) {
	tests := []struct {
		name     string
		url      string
		expected bool
	}{
		{
			name:     "valid http url",
			url:      "http://example.com",
			expected: true,
		},
		{
			name:     "valid https url",
			url:      "https://example.com",
			expected: true,
		},
		{
			name:     "empty url",
			url:      "",
			expected: false,
		},
		{
			name:     "invalid protocol",
			url:      "ftp://example.com",
			expected: false,
		},
		{
			name:     "missing protocol",
			url:      "example.com",
			expected: false,
		},
		{
			name:     "malformed url",
			url:      "http://",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsValidURL(tt.url)
			assert.Equal(t, tt.expected, result)
		})
	}
}
