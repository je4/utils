package config

import (
	"encoding/json"
	"strings"

	"emperror.dev/errors"
	"github.com/BurntSushi/toml"
	"gopkg.in/yaml.v3"
)

// MiniConfig is a flat key-value map supporting dot-separated hierarchical keys (e.g. "server.api.timeout").
// On marshaling, it converts flat dot-separated keys into a deeply nested structure for TOML, YAML, and JSON.
//
// Deprecated: Use go.ub.unibas.ch/config/pkg/types.MiniConfig instead.
type MiniConfig map[string]any

// ToNestedMap converts the flat dot-separated map into a hierarchical nested map.
// Keys are converted to lowercase.
func (m MiniConfig) ToNestedMap() map[string]any {
	nested := make(map[string]any)
	for key, value := range m {
		parts := strings.Split(strings.ToLower(key), ".")
		curr := nested
		for i, part := range parts {
			if i == len(parts)-1 {
				curr[part] = value
			} else {
				next, ok := curr[part].(map[string]any)
				if !ok {
					next = make(map[string]any)
					curr[part] = next
				}
				curr = next
			}
		}
	}
	return nested
}

// FlattenMap recursively converts a nested map into a flat MiniConfig with dot-separated lowercase keys.
//
// Deprecated: Use go.ub.unibas.ch/config/pkg/types.FlattenMap instead.
func FlattenMap(nested map[string]any) MiniConfig {
	result := make(MiniConfig)
	flatten("", nested, result)
	return result
}

func flatten(prefix string, current map[string]any, result MiniConfig) {
	for k, v := range current {
		key := strings.ToLower(k)
		if prefix != "" {
			key = prefix + "." + key
		}
		if childMap, ok := v.(map[string]any); ok {
			flatten(key, childMap, result)
		} else {
			result[key] = v
		}
	}
}

// MarshalTOML converts the flat map to a nested TOML structure.
func (m MiniConfig) MarshalTOML() ([]byte, error) {
	nested := m.ToNestedMap()
	buf, err := toml.Marshal(nested)
	if err != nil {
		return nil, errors.Wrapf(err, "error marshalling MiniConfig to TOML")
	}
	return buf, nil
}

// UnmarshalTOML unmarshals TOML data into the MiniConfig flat map.
func (m *MiniConfig) UnmarshalTOML(a any) error {
	if mMap, ok := a.(map[string]any); ok {
		*m = FlattenMap(mMap)
		return nil
	}
	return errors.Errorf("expected map for MiniConfig unmarshaling, got %T", a)
}

// MarshalYAML implements the yaml.Marshaler interface by returning the nested map structure.
func (m MiniConfig) MarshalYAML() (any, error) {
	return m.ToNestedMap(), nil
}

// UnmarshalYAML unmarshals YAML into the MiniConfig flat map.
func (m *MiniConfig) UnmarshalYAML(value *yaml.Node) error {
	var raw map[string]any
	if err := value.Decode(&raw); err != nil {
		return errors.Wrap(err, "cannot decode YAML node into MiniConfig")
	}
	*m = FlattenMap(raw)
	return nil
}

// MarshalJSON marshals the nested representation of MiniConfig into JSON bytes.
func (m MiniConfig) MarshalJSON() ([]byte, error) {
	return json.Marshal(m.ToNestedMap())
}

// UnmarshalJSON unmarshals JSON data into the MiniConfig flat map.
func (m *MiniConfig) UnmarshalJSON(data []byte) error {
	var raw map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		return errors.Wrap(err, "cannot unmarshal JSON into MiniConfig")
	}
	*m = FlattenMap(raw)
	return nil
}

// Compile-time interface compliance checks.
var (
	_ toml.Marshaler   = MiniConfig{}
	_ toml.Unmarshaler = (*MiniConfig)(nil)
	_ yaml.Marshaler   = MiniConfig{}
	_ yaml.Unmarshaler = (*MiniConfig)(nil)
	_ json.Marshaler   = MiniConfig{}
	_ json.Unmarshaler = (*MiniConfig)(nil)
)
