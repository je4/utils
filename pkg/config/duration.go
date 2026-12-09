package config

import (
	"encoding"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"emperror.dev/errors"
	"github.com/BurntSushi/toml"
	"gopkg.in/yaml.v3"
)

// Duration wraps time.Duration and adds support for environment variable expansion (%%VAR%%)
// and seamless marshaling/unmarshaling across TOML, YAML, JSON, and Text formats.
//
// Deprecated: Use go.ub.unibas.ch/config/pkg/types.Duration instead.
type Duration time.Duration

// Duration returns the underlying time.Duration.
func (d Duration) Duration() time.Duration {
	return time.Duration(d)
}

// String returns the string representation of the Duration.
func (d Duration) String() string {
	return time.Duration(d).String()
}

// UnmarshalText unmarshals text bytes into Duration, expanding any %%VARIABLE%% placeholders.
// It supports standard Go duration strings (e.g. "1h30m", "45s") as well as integer nanosecond values.
func (d *Duration) UnmarshalText(text []byte) error {
	expanded := ExpandEnv(string(text))
	duration, err := time.ParseDuration(expanded)
	if err != nil {
		if nanos, intErr := strconv.ParseInt(expanded, 10, 64); intErr == nil {
			*d = Duration(time.Duration(nanos))
			return nil
		}
		return errors.Wrapf(err, "cannot parse duration %q", expanded)
	}
	*d = Duration(duration)
	return nil
}

// MarshalText implements the encoding.TextMarshaler interface.
func (d Duration) MarshalText() ([]byte, error) {
	return []byte(time.Duration(d).String()), nil
}

// MarshalYAML implements the yaml.Marshaler interface.
func (d Duration) MarshalYAML() (any, error) {
	return time.Duration(d).String(), nil
}

// UnmarshalYAML implements the yaml.Unmarshaler interface.
func (d *Duration) UnmarshalYAML(value *yaml.Node) error {
	var nanos int64
	if err := value.Decode(&nanos); err == nil {
		*d = Duration(time.Duration(nanos))
		return nil
	}
	var text string
	if err := value.Decode(&text); err == nil {
		return d.UnmarshalText([]byte(text))
	}
	return errors.Errorf("cannot unmarshal YAML node %q into Duration", value.Value)
}

// MarshalTOML implements the toml.Marshaler interface.
func (d Duration) MarshalTOML() ([]byte, error) {
	return []byte(fmt.Sprintf("%q", time.Duration(d).String())), nil
}

// UnmarshalTOML implements the toml.Unmarshaler interface.
func (d *Duration) UnmarshalTOML(a any) error {
	switch v := a.(type) {
	case string:
		return d.UnmarshalText([]byte(v))
	case int64:
		*d = Duration(time.Duration(v))
		return nil
	case int:
		*d = Duration(time.Duration(v))
		return nil
	case float64:
		*d = Duration(time.Duration(v))
		return nil
	default:
		return errors.Errorf("expected string or integer for Duration, got %T", a)
	}
}

// MarshalJSON implements the json.Marshaler interface.
func (d Duration) MarshalJSON() ([]byte, error) {
	return json.Marshal(time.Duration(d).String())
}

// UnmarshalJSON implements the json.Unmarshaler interface.
func (d *Duration) UnmarshalJSON(data []byte) error {
	var nanos int64
	if err := json.Unmarshal(data, &nanos); err == nil {
		*d = Duration(time.Duration(nanos))
		return nil
	}
	var text string
	if err := json.Unmarshal(data, &text); err == nil {
		return d.UnmarshalText([]byte(text))
	}
	return errors.Errorf("cannot unmarshal JSON %s into Duration", string(data))
}

// Compile-time interface compliance checks.
var (
	_ fmt.Stringer             = (*Duration)(nil)
	_ fmt.Stringer             = Duration(0)
	_ encoding.TextMarshaler   = (*Duration)(nil)
	_ encoding.TextMarshaler   = Duration(0)
	_ encoding.TextUnmarshaler = (*Duration)(nil)
	_ yaml.Marshaler           = (*Duration)(nil)
	_ yaml.Marshaler           = Duration(0)
	_ yaml.Unmarshaler         = (*Duration)(nil)
	_ toml.Marshaler           = (*Duration)(nil)
	_ toml.Marshaler           = Duration(0)
	_ toml.Unmarshaler         = (*Duration)(nil)
	_ json.Marshaler           = (*Duration)(nil)
	_ json.Marshaler           = Duration(0)
	_ json.Unmarshaler         = (*Duration)(nil)
)
