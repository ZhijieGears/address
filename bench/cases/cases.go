package cases

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/ZhijieGears/address/internal/casejson"
)

type Source struct {
	File     string
	Select   func(c map[string]any) bool
	Generate func() []map[string]any
}

var Sources = map[string]Source{
	"行政区划：中国":        {File: "lookupDivisions.json", Select: country("CN")},
	"行政区划：西班牙":       {File: "lookupDivisions.json", Select: country("ES")},
	"邮政编码的格式":        {File: "checkPostalCodes.json"},
	"邮政编码查询":         {File: "lookupPostalCodes.json"},
	"地址解析：中国":        {File: "parseAddresses.json", Select: country("CN")},
	"地址解析：西班牙":       {File: "parseAddresses.json", Select: country("ES")},
	"拆出姓名、电话、地址：中国":  {File: "extractContacts.json", Select: country("CN")},
	"拆出姓名、电话、地址：西班牙": {File: "extractContacts.json", Select: country("ES")},
}

func country(code string) func(c map[string]any) bool {
	return func(c map[string]any) bool { return Param(c, "country") == code }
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

func Of(part string) (Source, error) {
	s, ok := Sources[part]
	if !ok {
		return Source{}, fmt.Errorf("no case source for part %q in bench/cases", part)
	}
	return s, nil
}

func (s Source) Read(part, root string) ([]map[string]any, []string, error) {
	var out []map[string]any
	var echo []string
	if s.File != "" {
		b, err := os.ReadFile(filepath.Join(root, "tests", "cases", s.File))
		if err != nil {
			return nil, nil, err
		}
		var f struct {
			Echo  []string         `json:"echo"`
			Cases []map[string]any `json:"cases"`
		}
		if err := casejson.Decode(b, &f); err != nil {
			return nil, nil, fmt.Errorf("%s: %w", s.File, err)
		}
		echo = f.Echo
		for _, c := range f.Cases {
			c = casejson.ForBuild(c)
			if s.Select == nil || s.Select(c) {
				out = append(out, c)
			}
		}
	}
	if s.Generate != nil {
		out = append(out, s.Generate()...)
	}
	if len(out) == 0 {
		return nil, nil, fmt.Errorf("%s: no cases selected from the file %q and none generated", part, s.File)
	}
	return out, echo, nil
}

func Normalized(c map[string]any) string {
	return strings.ToUpper(strings.Join(strings.Fields(Value(c)), " "))
}
