package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type jsonConfigStruct struct {
	Timeout Duration  `json:"timeout"`
	Host    EnvString `json:"host"`
	Start   Time      `json:"start"`
	Dir     Path      `json:"dir"`
}

func TestDuration_JSON(t *testing.T) {
	os.Setenv("TEST_DURATION_JSON", "1h45m")
	defer os.Unsetenv("TEST_DURATION_JSON")

	t.Run("Unmarshal simple duration", func(t *testing.T) {
		jsonData := `{"timeout": "30s"}`
		var cfg jsonConfigStruct
		err := json.Unmarshal([]byte(jsonData), &cfg)
		require.NoError(t, err)
		assert.Equal(t, Duration(30*time.Second), cfg.Timeout)
		assert.Equal(t, 30*time.Second, cfg.Timeout.Duration())
	})

	t.Run("Unmarshal duration with env variable", func(t *testing.T) {
		jsonData := `{"timeout": "%%TEST_DURATION_JSON%%"}`
		var cfg jsonConfigStruct
		err := json.Unmarshal([]byte(jsonData), &cfg)
		require.NoError(t, err)
		assert.Equal(t, Duration(1*time.Hour+45*time.Minute), cfg.Timeout)
	})

	t.Run("Unmarshal integer nanoseconds", func(t *testing.T) {
		jsonData := `{"timeout": 2000000000}`
		var cfg jsonConfigStruct
		err := json.Unmarshal([]byte(jsonData), &cfg)
		require.NoError(t, err)
		assert.Equal(t, Duration(2*time.Second), cfg.Timeout)
	})

	t.Run("Marshal duration", func(t *testing.T) {
		cfg := jsonConfigStruct{
			Timeout: Duration(15 * time.Minute),
		}
		data, err := json.Marshal(cfg)
		require.NoError(t, err)
		assert.Contains(t, string(data), `"timeout":"15m0s"`)
	})

	t.Run("Roundtrip duration", func(t *testing.T) {
		orig := jsonConfigStruct{
			Timeout: Duration(2 * time.Hour),
		}
		data, err := json.Marshal(orig)
		require.NoError(t, err)

		var res jsonConfigStruct
		err = json.Unmarshal(data, &res)
		require.NoError(t, err)
		assert.Equal(t, orig.Timeout, res.Timeout)
	})

	t.Run("Unmarshal invalid duration error", func(t *testing.T) {
		jsonData := `{"timeout": "invalid-duration"}`
		var cfg jsonConfigStruct
		err := json.Unmarshal([]byte(jsonData), &cfg)
		assert.Error(t, err)
	})
}

func TestEnvString_JSON(t *testing.T) {
	os.Setenv("TEST_HOST_JSON", "api.example.com")
	defer os.Unsetenv("TEST_HOST_JSON")

	t.Run("Unmarshal simple string", func(t *testing.T) {
		jsonData := `{"host": "example.com"}`
		var cfg jsonConfigStruct
		err := json.Unmarshal([]byte(jsonData), &cfg)
		require.NoError(t, err)
		assert.Equal(t, EnvString("example.com"), cfg.Host)
		assert.Equal(t, "example.com", cfg.Host.Value())
		assert.Equal(t, "example.com", cfg.Host.String())
	})

	t.Run("Unmarshal string with env variable", func(t *testing.T) {
		jsonData := `{"host": "https://%%TEST_HOST_JSON%%/v1"}`
		var cfg jsonConfigStruct
		err := json.Unmarshal([]byte(jsonData), &cfg)
		require.NoError(t, err)
		assert.Equal(t, EnvString("https://api.example.com/v1"), cfg.Host)
	})

	t.Run("Marshal EnvString", func(t *testing.T) {
		cfg := jsonConfigStruct{
			Host: EnvString("service.internal"),
		}
		data, err := json.Marshal(cfg)
		require.NoError(t, err)
		assert.Contains(t, string(data), `"host":"service.internal"`)
	})

	t.Run("Roundtrip EnvString", func(t *testing.T) {
		orig := jsonConfigStruct{
			Host: EnvString("roundtrip.internal"),
		}
		data, err := json.Marshal(orig)
		require.NoError(t, err)

		var res jsonConfigStruct
		err = json.Unmarshal(data, &res)
		require.NoError(t, err)
		assert.Equal(t, orig.Host, res.Host)
	})
}

func TestTime_JSON(t *testing.T) {
	os.Setenv("TEST_TIME_JSON", "2025-06-01T08:00:00Z")
	defer os.Unsetenv("TEST_TIME_JSON")

	t.Run("Unmarshal RFC3339 string", func(t *testing.T) {
		jsonData := `{"start": "2025-01-15T10:30:00Z"}`
		var cfg jsonConfigStruct
		err := json.Unmarshal([]byte(jsonData), &cfg)
		require.NoError(t, err)
		expected, _ := time.Parse(time.RFC3339, "2025-01-15T10:30:00Z")
		assert.Equal(t, Time(expected), cfg.Start)
		assert.Equal(t, expected, cfg.Start.Time())
	})

	t.Run("Unmarshal DateOnly string", func(t *testing.T) {
		jsonData := `{"start": "2025-01-15"}`
		var cfg jsonConfigStruct
		err := json.Unmarshal([]byte(jsonData), &cfg)
		require.NoError(t, err)
		expected, _ := time.Parse(time.DateOnly, "2025-01-15")
		assert.Equal(t, Time(expected), cfg.Start)
	})

	t.Run("Unmarshal time with env variable", func(t *testing.T) {
		jsonData := `{"start": "%%TEST_TIME_JSON%%"}`
		var cfg jsonConfigStruct
		err := json.Unmarshal([]byte(jsonData), &cfg)
		require.NoError(t, err)
		expected, _ := time.Parse(time.RFC3339, "2025-06-01T08:00:00Z")
		assert.Equal(t, Time(expected), cfg.Start)
	})

	t.Run("Marshal Time", func(t *testing.T) {
		start, _ := time.Parse(time.RFC3339, "2025-12-24T20:00:00Z")
		cfg := jsonConfigStruct{
			Start: Time(start),
		}
		data, err := json.Marshal(cfg)
		require.NoError(t, err)
		assert.Contains(t, string(data), `"start":"2025-12-24T20:00:00Z"`)
	})

	t.Run("Roundtrip Time", func(t *testing.T) {
		start, _ := time.Parse(time.RFC3339, "2025-04-15T15:00:00Z")
		orig := jsonConfigStruct{
			Start: Time(start),
		}
		data, err := json.Marshal(orig)
		require.NoError(t, err)

		var res jsonConfigStruct
		err = json.Unmarshal(data, &res)
		require.NoError(t, err)
		assert.Equal(t, orig.Start, res.Start)
	})

	t.Run("Unmarshal invalid time error", func(t *testing.T) {
		jsonData := `{"start": "not-a-valid-time"}`
		var cfg jsonConfigStruct
		err := json.Unmarshal([]byte(jsonData), &cfg)
		assert.Error(t, err)
	})
}

func TestPath_JSON(t *testing.T) {
	os.Setenv("TEST_JSON_DIR", "json_storage")
	defer os.Unsetenv("TEST_JSON_DIR")

	t.Run("Unmarshal relative path", func(t *testing.T) {
		jsonData := `{"dir": "data/app"}`
		var cfg jsonConfigStruct
		err := json.Unmarshal([]byte(jsonData), &cfg)
		require.NoError(t, err)
		cwd, err := os.Getwd()
		require.NoError(t, err)
		expected := filepath.ToSlash(filepath.Join(cwd, "data/app"))
		assert.Equal(t, Path(expected), cfg.Dir)
		assert.Equal(t, expected, cfg.Dir.String())
		assert.Equal(t, expected, cfg.Dir.Value())
		assert.Equal(t, filepath.FromSlash(expected), cfg.Dir.Filepath())
	})

	t.Run("Unmarshal path with env variable", func(t *testing.T) {
		jsonData := `{"dir": "./%%TEST_JSON_DIR%%/files"}`
		var cfg jsonConfigStruct
		err := json.Unmarshal([]byte(jsonData), &cfg)
		require.NoError(t, err)
		cwd, err := os.Getwd()
		require.NoError(t, err)
		expected := filepath.ToSlash(filepath.Join(cwd, "json_storage/files"))
		assert.Equal(t, Path(expected), cfg.Dir)
	})

	t.Run("Marshal Path", func(t *testing.T) {
		cfg := jsonConfigStruct{
			Dir: Path("/usr/local/bin"),
		}
		data, err := json.Marshal(cfg)
		require.NoError(t, err)
		assert.Contains(t, string(data), `"dir":"/usr/local/bin"`)
	})

	t.Run("Roundtrip Path", func(t *testing.T) {
		orig := jsonConfigStruct{
			Dir: Path("/data/logs"),
		}
		data, err := json.Marshal(orig)
		require.NoError(t, err)

		var res jsonConfigStruct
		err = json.Unmarshal(data, &res)
		require.NoError(t, err)
		assert.Equal(t, orig.Dir, res.Dir)
	})
}
