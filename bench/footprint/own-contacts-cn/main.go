package main

import (
	"github.com/ZhijieGears/address/bench/adapt/owncontacts"
	"github.com/ZhijieGears/address/bench/footprint/measure"
)

func main() {
	measure.Run("拆出姓名、电话、地址：中国", owncontacts.Prepare, owncontacts.Run)
}
