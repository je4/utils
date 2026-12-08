package config

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDuration_Methods(t *testing.T) {
	d := Duration(10 * time.Minute)
	assert.Equal(t, 10*time.Minute, d.Duration())
	assert.Equal(t, "10m0s", d.String())

	bytes, err := d.MarshalText()
	require.NoError(t, err)
	assert.Equal(t, "10m0s", string(bytes))

	var parsed Duration
	err = parsed.UnmarshalText([]byte("2h15m"))
	require.NoError(t, err)
	assert.Equal(t, Duration(2*time.Hour+15*time.Minute), parsed)

	err = parsed.UnmarshalText([]byte("invalid_dur"))
	assert.Error(t, err)
}
