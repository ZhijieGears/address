package main

import (
	"github.com/ZhijieGears/address/bench/adapt/ownparse"
	"github.com/ZhijieGears/address/bench/footprint/measure"
)

func main() { measure.Run("地址解析：西班牙", ownparse.Prepare, ownparse.Run) }
