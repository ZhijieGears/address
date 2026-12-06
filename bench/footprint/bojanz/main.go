package main

import (
	"github.com/ZhijieGears/address/bench/adapt/bojanz"
	"github.com/ZhijieGears/address/bench/footprint/measure"
)

func main() { measure.Run("邮政编码的格式", bojanz.Prepare, bojanz.Run) }
