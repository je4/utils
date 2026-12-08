package config

import (
	"encoding/json"
	"testing"

	"github.com/BurntSushi/toml"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

func TestMiniConfig_MarshalTOML(t *testing.T) {
	mc := MiniConfig{
		"database.host":      "localhost",
		"server.api.timeout": "30s",
		"server.api.debug":   true,
		"logging.level":      "info",
		"Database.port":      5432,
		"simple":             42,
	}

	data, err := mc.MarshalTOML()
	require.NoError(t, err)

	// Unmarshal back to check hierarchy
	var result map[string]any
	err = toml.Unmarshal(data, &result)
	require.NoError(t, err)

	// Verify database (Note: keys are normalized to lowercase)
	db, ok := result["database"].(map[string]any)
	require.True(t, ok, "expected database section to be a map")
	assert.Equal(t, "localhost", db["host"])
	assert.Equal(t, int64(5432), db["port"])

	// Verify server.api
	server, ok := result["server"].(map[string]any)
	require.True(t, ok, "expected server section to be a map")
	api, ok := server["api"].(map[string]any)
	require.True(t, ok, "expected server.api section to be a map")
	assert.Equal(t, "30s", api["timeout"])
	assert.Equal(t, true, api["debug"])

	// Verify logging
	logging, ok := result["logging"].(map[string]any)
	require.True(t, ok, "expected logging section to be a map")
	assert.Equal(t, "info", logging["level"])

	// Verify simple
	assert.Equal(t, int64(42), result["simple"])
}

func TestMiniConfig_YAML(t *testing.T) {
	mc := MiniConfig{
		"service.name": "user-service",
		"service.port": 8080,
	}

	data, err := yaml.Marshal(mc)
	require.NoError(t, err)

	var decoded MiniConfig
	err = yaml.Unmarshal(data, &decoded)
	require.NoError(t, err)

	assert.Equal(t, "user-service", decoded["service.name"])
	assert.Equal(t, 8080, decoded["service.port"])
}

func TestMiniConfig_JSON(t *testing.T) {
	mc := MiniConfig{
		"auth.jwt.secret": "my-secret-key",
		"auth.jwt.expiry": "24h",
	}

	data, err := json.Marshal(mc)
	require.NoError(t, err)

	var decoded MiniConfig
	err = json.Unmarshal(data, &decoded)
	require.NoError(t, err)

	assert.Equal(t, "my-secret-key", decoded["auth.jwt.secret"])
	assert.Equal(t, "24h", decoded["auth.jwt.expiry"])
}

func TestFlattenMap(t *testing.T) {
	nested := map[string]any{
		"server": map[string]any{
			"http": map[string]any{
				"port": 8080,
			},
			"enabled": true,
		},
		"version": "1.0.0",
	}

	flat := FlattenMap(nested)
	assert.Equal(t, 8080, flat["server.http.port"])
	assert.Equal(t, true, flat["server.enabled"])
	assert.Equal(t, "1.0.0", flat["version"])

	// Re-nest
	reNested := flat.ToNestedMap()
	serverMap := reNested["server"].(map[string]any)
	httpMap := serverMap["http"].(map[string]any)
	assert.Equal(t, 8080, httpMap["port"])
}
