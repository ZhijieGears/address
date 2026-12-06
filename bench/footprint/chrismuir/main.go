package main

import (
	"github.com/ZhijieGears/address/bench/adapt/chrismuir"
	"github.com/ZhijieGears/address/bench/footprint/measure"
)

func main() { measure.Run("地址解析：中国", chrismuir.Prepare, chrismuir.Run) }
