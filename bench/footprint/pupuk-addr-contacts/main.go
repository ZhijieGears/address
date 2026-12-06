package main

import (
	"github.com/ZhijieGears/address/bench/adapt/pupukcontacts"
	"github.com/ZhijieGears/address/bench/footprint/measure"
)

func main() {
	measure.Run("拆出姓名、电话、地址：中国", pupukcontacts.Prepare, pupukcontacts.Run)
}
