package cases

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

func Read(root, file, country string) ([]map[string]any, error) {
	b, err := os.ReadFile(filepath.Join(root, "tests", "cases", file))
	if err != nil {
		return nil, err
	}
	var f struct {
		Cases []map[string]any `json:"cases"`
	}
	if err := json.Unmarshal(b, &f); err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	var out []map[string]any
	for _, c := range f.Cases {
		if country == "" || Param(c, "country") == country {
			out = append(out, c)
		}
	}
	return out, nil
}

func MustRead(file, country string) []map[string]any {
	out, err := Read("..", file, country)
	if err != nil {
		panic(err)
	}
	return out
}

func Param(c map[string]any, name string) string {
	p, _ := c["params"].(map[string]any)
	s, _ := p[name].(string)
	return s
}

func Value(c map[string]any) string {
	s, _ := c["value"].(string)
	return s
}
