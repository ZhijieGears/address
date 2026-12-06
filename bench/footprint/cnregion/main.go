package main

import (
	"github.com/ZhijieGears/address/bench/adapt/cnregion"
	"github.com/ZhijieGears/address/bench/footprint/measure"
)

func main() { measure.Run("行政区划：中国", cnregion.Prepare, cnregion.Run) }
