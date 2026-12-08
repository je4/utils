package config

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseTime(t *testing.T) {
	testCases := []struct {
		input    string
		expected time.Time
	}{
		{
			input:    "2023-05-15T10:30:00Z",
			expected: time.Date(2023, 5, 15, 10, 30, 0, 0, time.UTC),
		},
		{
			input:    "2023-05-15T10:30:00.123456789Z",
			expected: time.Date(2023, 5, 15, 10, 30, 0, 123456789, time.UTC),
		},
		{
			input:    "2023-05-15 10:30:00",
			expected: time.Date(2023, 5, 15, 10, 30, 0, 0, time.UTC),
		},
		{
			input:    "2023-05-15",
			expected: time.Date(2023, 5, 15, 0, 0, 0, 0, time.UTC),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.input, func(t *testing.T) {
			parsed, err := ParseTime(tc.input)
			require.NoError(t, err)
			assert.Equal(t, tc.expected.Unix(), parsed.Unix())
		})
	}

	t.Run("invalid format returns error", func(t *testing.T) {
		_, err := ParseTime("invalid-datetime-string")
		assert.Error(t, err)
	})
}

func TestTime_Methods(t *testing.T) {
	now := time.Date(2025, 1, 1, 12, 0, 0, 0, time.UTC)
	tm := Time(now)

	assert.Equal(t, now, tm.Time())
	assert.Equal(t, now.String(), tm.String())

	bytes, err := tm.MarshalText()
	require.NoError(t, err)
	assert.Equal(t, now.Format(time.RFC3339), string(bytes))

	var parsed Time
	err = parsed.UnmarshalText([]byte("2025-06-15T09:00:00Z"))
	require.NoError(t, err)
	assert.Equal(t, time.Date(2025, 6, 15, 9, 0, 0, 0, time.UTC), parsed.Time())
}
