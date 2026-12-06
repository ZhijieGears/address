package main

import (
	"github.com/ZhijieGears/address/bench/adapt/ownpostalformat"
	"github.com/ZhijieGears/address/bench/footprint/measure"
)

func main() { measure.Run("邮政编码的格式", ownpostalformat.Prepare, ownpostalformat.Run) }
