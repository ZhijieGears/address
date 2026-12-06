package main

import (
	"github.com/ZhijieGears/address/bench/adapt/matriphe"
	"github.com/ZhijieGears/address/bench/footprint/measure"
)

func main() { measure.Run("邮政编码的格式", matriphe.Prepare, matriphe.Run) }
