package main

import (
	"github.com/ZhijieGears/address/bench/adapt/owndivisions"
	"github.com/ZhijieGears/address/bench/footprint/measure"
)

func main() { measure.Run("行政区划：中国", owndivisions.Prepare, owndivisions.Run) }
