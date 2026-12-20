package cli

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/USA-RedDragon/configulator/v2/impl"
	"github.com/goccy/go-yaml"
)

// strictYAML decodes a config file. A key that no field has is an error, and so
// is a value of an integer field that is not an integer.
func strictYAML(b []byte, v any) error {
	return yaml.UnmarshalWithOptions(b, v, yaml.Strict(), yaml.CustomUnmarshaler(yamlInt), yaml.CustomUnmarshaler(yamlTimeout))
}

func yamlInt(dst *int, b []byte) error {
	s := strings.TrimSpace(string(b))
	n, err := strconv.ParseInt(s, 0, strconv.IntSize)
	if err != nil {
		return fmt.Errorf("%s is not an integer", s)
	}
	*dst = int(n)
	return nil
}

func yamlTimeout(dst *impl.Duration, b []byte) error {
	s := strings.Trim(strings.TrimSpace(string(b)), `"'`)
	if s == "0" {
		s = "0s"
	}
	if err := dst.UnmarshalText([]byte(s)); err != nil {
		return fmt.Errorf("timeout is %q; it must be a Go duration such as 90s or 1h30m, or 0", s)
	}
	return nil
}
