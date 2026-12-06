package owngear

import (
	"os"
	"path/filepath"
	"sync"
	"time"

	gearkit "github.com/ZhijieGears/gearkit/go"
	"github.com/ZhijieGears/gearkit/go/datapack"
	"github.com/ZhijieGears/identifier/v3"

	"github.com/ZhijieGears/address"
	"github.com/ZhijieGears/address/gen"

	"github.com/ZhijieGears/address/bench/cases"
)

var Gear = sync.OnceValue(func() *address.Gear {
	cache, err := os.UserCacheDir()
	if err != nil {
		panic(err)
	}
	dir := filepath.Join(cache, "gears", "load", "address")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		panic(err)
	}
	for _, m := range [][]byte{address.Manifest, identifier.Manifest} {
		if err := datapack.Install(dir, m); err != nil {
			panic(err)
		}
	}
	g, _, err := address.New(dir, gearkit.LoadModes()["lazy"])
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
