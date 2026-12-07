package main

import (
	"fmt"
	"os"

	gearkit "github.com/ZhijieGears/gearkit/go"

	"github.com/ZhijieGears/devkit/go/bench"

	"github.com/ZhijieGears/address"

	"github.com/ZhijieGears/address/bench/adapt/owngear"
)

func main() {
	dir, needs, err := owngear.Installed()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	bench.Load(func(lazy bool) (bench.Units, error) {
		c := gearkit.LoadModes()["eager"]
		if lazy {
			c = gearkit.LoadModes()["lazy"]
		}
		c.Needs = needs
		_, units, err := address.New(dir, c)
		return units, err
	})
}
