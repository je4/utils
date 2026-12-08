package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExpandEnv(t *testing.T) {
	os.Setenv("FOO", "hello")
	os.Setenv("BAR", "world")
	defer os.Unsetenv("FOO")
	defer os.Unsetenv("BAR")

	t.Run("no variables", func(t *testing.T) {
		assert.Equal(t, "plain text", ExpandEnv("plain text"))
	})

	t.Run("single variable", func(t *testing.T) {
		assert.Equal(t, "hello", ExpandEnv("%%FOO%%"))
	})

	t.Run("multiple variables", func(t *testing.T) {
		assert.Equal(t, "hello-world", ExpandEnv("%%FOO%%-%%BAR%%"))
	})

	t.Run("unset variable replaced with empty string", func(t *testing.T) {
		assert.Equal(t, "prefix--suffix", ExpandEnv("prefix-%%NON_EXISTENT_VAR_123%%-suffix"))
	})

	t.Run("unmatched percent signs", func(t *testing.T) {
		assert.Equal(t, "100% pure %FOO% %%BAR", ExpandEnv("100% pure %FOO% %%BAR"))
	})
}

func TestEnvString_Methods(t *testing.T) {
	es := EnvString("test_value")
	assert.Equal(t, "test_value", es.String())
	assert.Equal(t, "test_value", es.Value())

	bytes, err := es.MarshalText()
	require.NoError(t, err)
	assert.Equal(t, "test_value", string(bytes))

	var parsed EnvString
	err = parsed.UnmarshalText([]byte("parsed_value"))
	require.NoError(t, err)
	assert.Equal(t, EnvString("parsed_value"), parsed)
}
