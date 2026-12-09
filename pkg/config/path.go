package config

import (
	"encoding"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"emperror.dev/errors"
	"github.com/BurntSushi/toml"
	"gopkg.in/yaml.v3"
)

// FullPath resolves a path string into an absolute, normalized path with forward slashes.
//
// Resolution rules:
//  1. Leading and trailing whitespace is trimmed.
//  2. An empty path returns the current working directory.
//  3. A path starting with "~", "~/", or "~\ " expands to the current user's home directory.
//  4. Absolute paths (or root-prefixed paths like /var/log) are normalized with forward slashes.
//  5. Relative paths are resolved against the current working directory.
//  6. The resulting path is cleaned and formatted with forward slashes (filepath.ToSlash).
//
// Deprecated: Use go.ub.unibas.ch/config/pkg/types.FullPath instead.
func FullPath(path string) (string, error) {
	raw := strings.TrimSpace(path)
	if raw == "" {
		currdir, err := os.Getwd()
		if err != nil {
			return "", errors.Wrap(err, "cannot get current directory")
		}
		return filepath.ToSlash(currdir), nil
	}

	if raw == "~" || strings.HasPrefix(raw, "~/") || strings.HasPrefix(raw, `~\`) {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", errors.Wrap(err, "cannot get home directory")
		}
		if raw == "~" {
			raw = home
		} else {
			raw = filepath.Join(home, raw[2:])
		}
	}

	cleaned := filepath.ToSlash(filepath.Clean(raw))
	if filepath.IsAbs(cleaned) || (len(cleaned) > 0 && (cleaned[0] == '/' || cleaned[0] == '\\')) {
		return cleaned, nil
	}

	currdir, err := os.Getwd()
	if err != nil {
		return "", errors.Wrap(err, "cannot get current directory")
	}
	return filepath.ToSlash(filepath.Join(currdir, cleaned)), nil
}

// fullpath is retained as an internal alias for backward compatibility.
func fullpath(path string) (string, error) {
	return FullPath(path)
}

// Path represents a file system path configuration value.
// On unmarshaling, %%VARIABLE%% environment placeholders are expanded and the path
// is automatically resolved to an absolute, normalized path with forward slashes.
//
// Deprecated: Use go.ub.unibas.ch/config/pkg/types.Path instead.
type Path string

// String returns the normalized forward-slash path string.
func (p Path) String() string {
	return string(p)
}

// Value returns the raw string value of Path.
func (p Path) Value() string {
	return string(p)
}

// Filepath returns the path formatted with the operating system's native path separator.
func (p Path) Filepath() string {
	return filepath.FromSlash(string(p))
}

// UnmarshalText unmarshals text bytes, expands environment variables, and resolves the full path.
func (p *Path) UnmarshalText(text []byte) error {
	expanded := ExpandEnv(string(text))
	resolved, err := FullPath(expanded)
	if err != nil {
		return errors.Wrapf(err, "cannot resolve full path for %q", string(text))
	}
	*p = Path(resolved)
	return nil
}

// MarshalText implements the encoding.TextMarshaler interface.
func (p Path) MarshalText() ([]byte, error) {
	return []byte(p), nil
}

// MarshalYAML implements the yaml.Marshaler interface.
func (p Path) MarshalYAML() (any, error) {
	return string(p), nil
}

// UnmarshalYAML implements the yaml.Unmarshaler interface.
func (p *Path) UnmarshalYAML(value *yaml.Node) error {
	var text string
	if err := value.Decode(&text); err != nil {
		return err
	}
	return p.UnmarshalText([]byte(text))
}

// MarshalTOML implements the toml.Marshaler interface.
func (p Path) MarshalTOML() ([]byte, error) {
	return []byte(fmt.Sprintf("%q", string(p))), nil
}

// UnmarshalTOML implements the toml.Unmarshaler interface.
func (p *Path) UnmarshalTOML(a any) error {
	if text, ok := a.(string); ok {
		return p.UnmarshalText([]byte(text))
	}
	return errors.Errorf("expected string for Path, got %T", a)
}

// MarshalJSON implements the json.Marshaler interface.
func (p Path) MarshalJSON() ([]byte, error) {
	return json.Marshal(string(p))
}

// UnmarshalJSON implements the json.Unmarshaler interface.
func (p *Path) UnmarshalJSON(data []byte) error {
	var text string
	if err := json.Unmarshal(data, &text); err != nil {
		return errors.Wrap(err, "cannot unmarshal Path from JSON")
	}
	return p.UnmarshalText([]byte(text))
}

// Compile-time interface compliance checks.
var (
	_ fmt.Stringer             = (*Path)(nil)
	_ fmt.Stringer             = Path("")
	_ encoding.TextMarshaler   = (*Path)(nil)
	_ encoding.TextMarshaler   = Path("")
	_ encoding.TextUnmarshaler = (*Path)(nil)
	_ yaml.Marshaler           = (*Path)(nil)
	_ yaml.Marshaler           = Path("")
	_ yaml.Unmarshaler         = (*Path)(nil)
	_ toml.Marshaler           = (*Path)(nil)
	_ toml.Marshaler           = Path("")
	_ toml.Unmarshaler         = (*Path)(nil)
	_ json.Marshaler           = (*Path)(nil)
	_ json.Marshaler           = Path("")
	_ json.Unmarshaler         = (*Path)(nil)
)
