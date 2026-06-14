package types

import (
	"GOPER/apperrors"
	"strings"
)

type SerializationType string

const (
	XML  SerializationType = "xml"
	JSON SerializationType = "json"
	TOML SerializationType = "toml"
	YAML SerializationType = "yaml"
)

var SUPPORTED_TYPES = []string{"json", "toml", "yaml", "xml"}

func ParseSerializationType(s string) (SerializationType, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "json", "js":
		return JSON, nil
	case "xml":
		return XML, nil
	case "toml":
		return TOML, nil
	case "yaml", "yml":
		return YAML, nil
	default:
		return "", apperrors.SerializationTypeError{Value: s, Supported: SUPPORTED_TYPES}
	}
}

func (t SerializationType) IsValid() bool {
	switch t {
	case XML, JSON, TOML, YAML:
		return true
	}
	return false
}

func (t SerializationType) String() string {
	return string(t)
}
