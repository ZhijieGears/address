package main

import (
	"github.com/ZhijieGears/address/bench/adapt/ownpostcodes"
	"github.com/ZhijieGears/address/bench/footprint/measure"
)

func main() { measure.Run("邮政编码查询", ownpostcodes.Prepare, ownpostcodes.Run) }
