package status

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFormatTokens(t *testing.T) {
	tests := []struct {
		name  string
		count int
		want  string
	}{
		{"zero", 0, "0"},
		{"small", 500, "500"},
		{"exact thousand", 1000, "1.0k"},
		{"thousands", 1500, "1.5k"},
		{"large thousands", 50000, "50.0k"},
		{"just below unit boundary stays k", 999_949, "999.9k"},
		{"rounds up across unit boundary to M", 999_950, "1.0M"},
		{"exact million", 1_000_000, "1.0M"},
		{"millions", 1_200_000, "1.2M"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, FormatTokens(tt.count))
		})
	}
}
