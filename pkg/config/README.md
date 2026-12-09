# Package config

> **DEPRECATED**: This package is deprecated and no longer maintained. Please use [`go.ub.unibas.ch/config/pkg/types`](https://go.ub.unibas.ch/config) instead.

`pkg/config` provides specialized data types and utilities for application configuration in Go. It simplifies configuration management by offering automatic environment variable expansion, robust path resolution, flexible datetime and duration parsing, and format-agnostic marshaling/unmarshaling across **TOML**, **YAML**, **JSON**, and **Text**.

---

## Key Features

- **Environment Variable Expansion**: Placeholders formatted as `%%VARIABLE%%` are automatically expanded during unmarshaling across all supported formats. Unset variables default to an empty string.
- **Cross-Format Support**: Every configuration type implements standard Go encoding interfaces:
  - `encoding.TextMarshaler` & `encoding.TextUnmarshaler`
  - `encoding/json` (`json.Marshaler` & `json.Unmarshaler`)
  - `gopkg.in/yaml.v3` (`yaml.Marshaler` & `yaml.Unmarshaler`)
  - `github.com/BurntSushi/toml` (`toml.Marshaler` & `toml.Unmarshaler`)
  - `fmt.Stringer`
- **Automatic Path Normalization (`Path`)**: Resolves relative paths against the current working directory, expands home directory prefixes (`~`, `~/`, `~\`), expands environment variables, and normalizes separators to forward slashes.
- **Flexible Time & Duration Parsing (`Time`, `Duration`)**:
  - `Duration` supports standard Go duration strings (e.g., `"1h30m"`, `"45s"`) as well as integer nanosecond values.
  - `Time` supports multiple standard formats (`time.RFC3339`, `time.RFC3339Nano`, ISO8601, `time.DateTime`, `time.DateOnly`, native TOML datetimes).
- **Hierarchical Dot-Separated Configuration (`MiniConfig`)**: Converts flat maps with dot-separated keys (e.g., `"database.host": "localhost"`) to deeply nested structures on serialization, and flattens nested structures on deserialization.

---

## Configuration Types

### 1. `EnvString`
Represents a string that expands environment variables in `%%VARIABLE%%` format during unmarshaling.

```go
type ServerConfig struct {
    Host     config.EnvString `toml:"host" yaml:"host" json:"host"`
    Password config.EnvString `toml:"password" yaml:"password" json:"password"`
}
```

**Methods**:
- `String() string`: Returns the underlying string.
- `Value() string`: Convenient accessor returning `string(es)`.
- Full marshaling and unmarshaling support for TOML, YAML, JSON, and Text.

---

### 2. `Duration`
Wraps `time.Duration` with environment variable expansion and cross-format compatibility.

```go
type TimeoutConfig struct {
    ReadTimeout  config.Duration `toml:"read_timeout" yaml:"read_timeout" json:"read_timeout"`
    WriteTimeout config.Duration `toml:"write_timeout" yaml:"write_timeout" json:"write_timeout"`
}
```

**Supported Inputs**:
- Go duration strings: `"30s"`, `"5m"`, `"1h30m"`
- Environment variables: `"%%TIMEOUT%%"`
- Integer/Float nanoseconds: `5000000000` (5 seconds)

**Methods**:
- `Duration() time.Duration`: Returns the standard `time.Duration` value.
- `String() string`: Returns formatted duration string (e.g. `"5m0s"`).

---

### 3. `Path`
Represents a filesystem path. On unmarshaling, environment variables are expanded and the path is resolved to an absolute, normalized path.

```go
type StorageConfig struct {
    DataDir config.Path `toml:"data_dir" yaml:"data_dir" json:"data_dir"`
    LogDir  config.Path `toml:"log_dir" yaml:"log_dir" json:"log_dir"`
}
```

**Resolution Behavior**:
- Empty string `""` or whitespace resolves to the current working directory.
- `~` or `~/subpath` expands to the user's home directory.
- Relative paths (e.g. `data/files` or `./logs`) resolve against the current working directory.
- Absolute paths (e.g. `/var/log` or `C:/data`) are cleaned and normalized with forward slashes.

**Methods**:
- `String() string`: Returns the normalized path with forward slashes (`/`).
- `Filepath() string`: Returns the path formatted with the operating system's native path separator.
- `Value() string`: Returns the raw string value.

---

### 4. `Time`
Wraps `time.Time` and parses datetime strings across multiple standard formats with environment variable expansion.

```go
type ScheduleConfig struct {
    StartTime config.Time `toml:"start_time" yaml:"start_time" json:"start_time"`
}
```

**Supported Formats**:
- RFC 3339 (`"2026-12-08T15:04:05Z07:00"`)
- RFC 3339 Nano (`"2026-12-08T15:04:05.999999999Z07:00"`)
- ISO 8601 (`"2026-12-08T15:04:05Z"`, `"2026-12-08T15:04:05"`)
- Standard Date & Time (`"2026-12-08 15:04:05"`)
- Date only (`"2026-12-08"`)
- Native TOML datetimes (`start_time = 2026-12-08T15:04:05Z`)

**Methods**:
- `Time() time.Time`: Returns the underlying standard `time.Time`.
- `String() string`: Returns the string representation.

---

### 5. `MiniConfig`
`MiniConfig` is a `map[string]any` that facilitates converting flat dot-separated keys to nested tree structures and vice versa.

```go
mc := config.MiniConfig{
    "server.host": "127.0.0.1",
    "server.port": 8080,
    "log.level":   "info",
}

// Marshals to nested TOML, YAML, or JSON:
// [server]
//   host = "127.0.0.1"
//   port = 8080
// [log]
//   level = "info"
data, err := mc.MarshalTOML()
```

**Methods & Functions**:
- `ToNestedMap() map[string]any`: Converts flat dot-notated keys into a nested hierarchy.
- `FlattenMap(nested map[string]any) MiniConfig`: Recursively flattens a nested map into a dot-notated `MiniConfig`.
- `MarshalTOML()`, `UnmarshalTOML(a any)`
- `MarshalYAML()`, `UnmarshalYAML(value *yaml.Node)`
- `MarshalJSON()`, `UnmarshalJSON(data []byte)`

---

## Utility Functions

### `ExpandEnv(str string) string`
Replaces all occurrences of `%%VARIABLE%%` in `str` with the value of the environment variable `VARIABLE`.

```go
os.Setenv("PORT", "8080")
result := config.ExpandEnv("http://localhost:%%PORT%%") // "http://localhost:8080"
```

### `FullPath(path string) (string, error)`
Resolves a path string into a normalized, absolute path with forward slashes.

```go
absPath, err := config.FullPath("~/my-app/config.yaml")
```

### `ParseTime(str string) (time.Time, error)`
Parses a datetime string against supported layouts without requiring manual layout specification.

```go
t, err := config.ParseTime("2026-12-08 15:04:05")
```

---

## Usage Examples

### TOML Configuration
```go
package main

import (
    "fmt"
    "github.com/BurntSushi/toml"
    "github.com/je4/utils/v2/pkg/config"
)

type AppConfig struct {
    Host     config.EnvString `toml:"host"`
    Timeout  config.Duration  `toml:"timeout"`
    DataDir  config.Path      `toml:"data_dir"`
    Started  config.Time      `toml:"started"`
}

func main() {
    tomlContent := `
host = "https://%%SERVICE_HOST%%:8443"
timeout = "30s"
data_dir = "~/app_data"
started = "2026-01-01T00:00:00Z"
`
    var cfg AppConfig
    if _, err := toml.Decode(tomlContent, &cfg); err != nil {
        panic(err)
    }

    fmt.Printf("Host: %s\n", cfg.Host)
    fmt.Printf("Timeout: %v\n", cfg.Timeout.Duration())
    fmt.Printf("DataDir: %s\n", cfg.DataDir)
    fmt.Printf("Started: %v\n", cfg.Started.Time())
}
```

### YAML Configuration
```go
package main

import (
    "fmt"
    "github.com/je4/utils/v2/pkg/config"
    "gopkg.in/yaml.v3"
)

type AppConfig struct {
    Host    config.EnvString `yaml:"host"`
    Timeout config.Duration  `yaml:"timeout"`
    DataDir config.Path      `yaml:"data_dir"`
}

func main() {
    yamlContent := `
host: "%%DATABASE_URL%%"
timeout: 10m
data_dir: "./storage"
`
    var cfg AppConfig
    if err := yaml.Unmarshal([]byte(yamlContent), &cfg); err != nil {
        panic(err)
    }

    fmt.Printf("Database: %s\n", cfg.Host)
    fmt.Printf("Timeout: %v\n", cfg.Timeout.Duration())
    fmt.Printf("Storage path: %s\n", cfg.DataDir)
}
```

### JSON Configuration
```go
package main

import (
    "encoding/json"
    "fmt"
    "github.com/je4/utils/v2/pkg/config"
)

type AppConfig struct {
    Host    config.EnvString `json:"host"`
    Timeout config.Duration  `json:"timeout"`
    DataDir config.Path      `json:"data_dir"`
}

func main() {
    jsonContent := `{"host":"%%API_URL%%","timeout":"1h","data_dir":"/var/data"}`
    var cfg AppConfig
    if err := json.Unmarshal([]byte(jsonContent), &cfg); err != nil {
        panic(err)
    }

    fmt.Println(cfg.Host.Value(), cfg.Timeout.Duration(), cfg.DataDir.Filepath())
}
```
