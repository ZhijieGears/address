package owngear

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"

	gearkit "github.com/ZhijieGears/gearkit/go"
	"github.com/ZhijieGears/gearkit/go/datapack"
	"github.com/ZhijieGears/gearkit/go/datapack/build"
	"github.com/ZhijieGears/identifier/v3"

	"github.com/ZhijieGears/address"
	"github.com/ZhijieGears/address/data"
	"github.com/ZhijieGears/address/gen"

	"github.com/ZhijieGears/address/bench/cases"
)

// Installed installs the released data packages as setup does: this Gear's in one directory, with the tables the
// project provides built from the sample rows tests/data/<table>.csv, and identifier's (gear.yaml needs) in its
// own (launchpad docs/platform/gears.md section 3.3); needs gives the needs chain's directories for
// gearkit.Config.Needs.
func Installed() (dir string, needs map[string]gearkit.Needed, err error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return "", nil, err
	}
	dir = filepath.Join(cache, "gears", "load", "address")
	needs = map[string]gearkit.Needed{"identifier": {Data: filepath.Join(cache, "gears", "load", "address-needs", "identifier")}}
	for d, m := range map[string][]byte{dir: address.Manifest, needs["identifier"].Data: identifier.Manifest} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return "", nil, err
		}
		if err := datapack.Install(d, m); err != nil {
			return "", nil, err
		}
	}
	m, err := datapack.ParseManifest(address.Manifest)
	if err != nil {
		return "", nil, err
	}
	for _, p := range m.Provided {
		csv := filepath.Join("..", "tests", "data", p.Name+".csv")
		if err := build.Run(address.Manifest, data.Recipes(), []string{"csv", p.Name, csv, dir}, io.Discard); err != nil {
			return "", nil, fmt.Errorf("the table %s the project provides, from the sample rows %s: %w", p.Name, csv, err)
		}
	}
	return dir, needs, nil
}

var Gear = sync.OnceValue(func() *address.Gear {
	dir, needs, err := Installed()
	if err != nil {
		panic(err)
	}
	c := gearkit.LoadModes()["lazy"]
	c.Needs = needs
	g, _, err := address.New(dir, c)
	if err != nil {
		panic(err)
	}
	return g
})

func Date(c map[string]any) gen.OptDate {
	t, err := time.Parse(time.DateOnly, cases.Param(c, "date"))
	if err != nil {
		return gen.OptDate{}
	}
	return gen.NewOptDate(t)
}
