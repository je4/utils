package config

import (
	"encoding"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"

	"emperror.dev/errors"
	"github.com/BurntSushi/toml"
	"gopkg.in/yaml.v3"
)

var envRegexp = regexp.MustCompile(`%%([^%]+)%%`)

// ExpandEnv replaces %%VARIABLE%% placeholders in the provided string with the
// corresponding environment variable values from the system environment.
// If a referenced environment variable is unset, the placeholder is replaced with an empty string.
//
// Deprecated: Use go.ub.unibas.ch/config/pkg/types.ExpandEnv instead.
func ExpandEnv(str string) string {
	matches := envRegexp.FindAllStringSubmatch(str, -1)
	for _, match := range matches {
		data := os.Getenv(match[1])
		str = strings.ReplaceAll(str, match[0], data)
	}
	return str
}

// EnvString represents a string configuration value that automatically expands
// %%VARIABLE%% environment placeholders during unmarshaling across TOML, YAML, JSON, and Text formats.
//
// Deprecated: Use go.ub.unibas.ch/config/pkg/types.EnvString instead.
type EnvString string

// String returns the underlying string value.
func (es EnvString) String() string {
	return string(es)
}

// Value returns the string value of the EnvString.
func (es EnvString) Value() string {
	return string(es)
}

// UnmarshalText unmarshals text bytes, expanding any %%VARIABLE%% placeholders with environment variables.
func (es *EnvString) UnmarshalText(text []byte) error {
	*es = EnvString(ExpandEnv(string(text)))
	return nil
}

// MarshalText marshals the EnvString to text bytes.
func (es EnvString) MarshalText() ([]byte, error) {
	return []byte(es), nil
}

// MarshalYAML implements the yaml.Marshaler interface.
func (es EnvString) MarshalYAML() (any, error) {
	return string(es), nil
}

// UnmarshalYAML implements the yaml.Unmarshaler interface.
func (es *EnvString) UnmarshalYAML(value *yaml.Node) error {
	var text string
	if err := value.Decode(&text); err != nil {
		return err
	}
	return es.UnmarshalText([]byte(text))
}

// MarshalTOML implements the toml.Marshaler interface.
func (es EnvString) MarshalTOML() ([]byte, error) {
	return []byte(fmt.Sprintf("%q", string(es))), nil
}

// UnmarshalTOML implements the toml.Unmarshaler interface.
func (es *EnvString) UnmarshalTOML(a any) error {
	if text, ok := a.(string); ok {
		return es.UnmarshalText([]byte(text))
	}
	return errors.Errorf("expected string for EnvString, got %T", a)
}

// MarshalJSON implements the json.Marshaler interface.
func (es EnvString) MarshalJSON() ([]byte, error) {
	return json.Marshal(string(es))
}

// UnmarshalJSON implements the json.Unmarshaler interface.
func (es *EnvString) UnmarshalJSON(data []byte) error {
	var text string
	if err := json.Unmarshal(data, &text); err != nil {
		return errors.Wrap(err, "cannot unmarshal EnvString from JSON")
	}
	return es.UnmarshalText([]byte(text))
}

// Compile-time interface compliance checks.
var (
	_ fmt.Stringer             = (*EnvString)(nil)
	_ encoding.TextMarshaler   = (*EnvString)(nil)
	_ encoding.TextMarshaler   = EnvString("")
	_ encoding.TextUnmarshaler = (*EnvString)(nil)
	_ yaml.Marshaler           = (*EnvString)(nil)
	_ yaml.Marshaler           = EnvString("")
	_ yaml.Unmarshaler         = (*EnvString)(nil)
	_ toml.Marshaler           = (*EnvString)(nil)
	_ toml.Marshaler           = EnvString("")
	_ toml.Unmarshaler         = (*EnvString)(nil)
	_ json.Marshaler           = (*EnvString)(nil)
	_ json.Marshaler           = EnvString("")
	_ json.Unmarshaler         = (*EnvString)(nil)
)
