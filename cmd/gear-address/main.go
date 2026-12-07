package main

import (
	"os"

	gearkit "github.com/ZhijieGears/gearkit/go"
	"github.com/ZhijieGears/identifier/v3"

	"github.com/ZhijieGears/address"
)

var version = "dev"

func main() {
	os.Exit(gearkit.Main(gearkit.Gear{
		Name: "address", Version: version, Manifest: address.Manifest, Open: address.Open,
		Needs: map[string][]byte{"identifier": identifier.Manifest},
	}, os.Args[1:], os.Stdout, os.Stderr))
}
