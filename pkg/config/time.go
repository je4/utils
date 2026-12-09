package config

import (
	"encoding"
	"encoding/json"
	"fmt"
	"time"

	"emperror.dev/errors"
	"github.com/BurntSushi/toml"
	"gopkg.in/yaml.v3"
)

// Supported time parsing formats.
var timeFormats = []string{
	time.RFC3339,
	time.RFC3339Nano,
	"2006-01-02T15:04:05Z",
	"2006-01-02T15:04:05",
	time.DateTime,
	time.DateOnly,
}

// Time wraps time.Time and adds support for environment variable expansion (%%VAR%%),
// flexible datetime parsing, and seamless marshaling/unmarshaling across TOML, YAML, JSON, and Text formats.
//
// Deprecated: Use go.ub.unibas.ch/config/pkg/types.Time instead.
type Time time.Time

// Time returns the underlying time.Time.
func (t Time) Time() time.Time {
	return time.Time(t)
}

// String returns the string representation of Time formatted according to time.Time.String().
func (t Time) String() string {
	return time.Time(t).String()
}

// ParseTime attempts to parse a datetime string using supported standard layouts.
//
// Deprecated: Use go.ub.unibas.ch/config/pkg/types.ParseTime instead.
func ParseTime(str string) (time.Time, error) {
	for _, format := range timeFormats {
		if parsed, err := time.Parse(format, str); err == nil {
			return parsed, nil
		}
	}
	return time.Time{}, errors.Errorf("cannot parse %q as time using standard formats", str)
}

// UnmarshalText unmarshals text bytes into Time, expanding any %%VARIABLE%% placeholders.
func (t *Time) UnmarshalText(text []byte) error {
	expanded := ExpandEnv(string(text))
	parsed, err := ParseTime(expanded)
	if err != nil {
		return errors.Wrapf(err, "cannot parse time %q", expanded)
	}
	*t = Time(parsed)
	return nil
}

// MarshalText implements the encoding.TextMarshaler interface (formatted as RFC3339).
func (t Time) MarshalText() ([]byte, error) {
	return []byte(time.Time(t).Format(time.RFC3339)), nil
}

// MarshalYAML implements the yaml.Marshaler interface.
func (t Time) MarshalYAML() (any, error) {
	return time.Time(t).Format(time.RFC3339), nil
}

// UnmarshalYAML implements the yaml.Unmarshaler interface.
func (t *Time) UnmarshalYAML(value *yaml.Node) error {
	var parsedTime time.Time
	if err := value.Decode(&parsedTime); err == nil {
		*t = Time(parsedTime)
		return nil
	}
	var text string
	if err := value.Decode(&text); err == nil {
		return t.UnmarshalText([]byte(text))
	}
	return errors.Errorf("cannot unmarshal YAML node %q into Time", value.Value)
}

// MarshalTOML implements the toml.Marshaler interface.
func (t Time) MarshalTOML() ([]byte, error) {
	return []byte(fmt.Sprintf("%q", time.Time(t).Format(time.RFC3339))), nil
}

// UnmarshalTOML implements the toml.Unmarshaler interface.
func (t *Time) UnmarshalTOML(a any) error {
	switch v := a.(type) {
	case time.Time:
		*t = Time(v)
		return nil
	case string:
		return t.UnmarshalText([]byte(v))
	default:
		return errors.Errorf("expected string or time.Time for Time, got %T", a)
	}
}

// MarshalJSON implements the json.Marshaler interface.
func (t Time) MarshalJSON() ([]byte, error) {
	return json.Marshal(time.Time(t).Format(time.RFC3339))
}

// UnmarshalJSON implements the json.Unmarshaler interface.
func (t *Time) UnmarshalJSON(data []byte) error {
	var parsedTime time.Time
	if err := json.Unmarshal(data, &parsedTime); err == nil {
		*t = Time(parsedTime)
		return nil
	}
	var text string
	if err := json.Unmarshal(data, &text); err == nil {
		return t.UnmarshalText([]byte(text))
	}
	return errors.Errorf("cannot unmarshal JSON %s into Time", string(data))
}

// Compile-time interface compliance checks.
var (
	_ fmt.Stringer             = (*Time)(nil)
	_ fmt.Stringer             = Time(time.Time{})
	_ encoding.TextMarshaler   = (*Time)(nil)
	_ encoding.TextMarshaler   = Time(time.Time{})
	_ encoding.TextUnmarshaler = (*Time)(nil)
	_ yaml.Marshaler           = (*Time)(nil)
	_ yaml.Marshaler           = Time(time.Time{})
	_ yaml.Unmarshaler         = (*Time)(nil)
	_ toml.Marshaler           = (*Time)(nil)
	_ toml.Marshaler           = Time(time.Time{})
	_ toml.Unmarshaler         = (*Time)(nil)
	_ json.Marshaler           = (*Time)(nil)
	_ json.Marshaler           = Time(time.Time{})
	_ json.Unmarshaler         = (*Time)(nil)
)
