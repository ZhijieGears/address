package main

import (
	"os"

	gearkit "github.com/ZhijieGears/gearkit/go"

	"github.com/ZhijieGears/address"
)

var version = "dev"

func main() {
	os.Exit(gearkit.Main(gearkit.Gear{
		Name: "address", Version: version, Manifest: address.Manifest, Open: address.Open,
	}, os.Args[1:], os.Stdout, os.Stderr))
}
