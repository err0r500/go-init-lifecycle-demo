package pkg2

import (
	"fmt"
	"go-init-lifecycle/helper"
)

var Var = helper.PrintAndReturn("pkg2: package variable initialized")

func init() {
	fmt.Println("pkg2: init() called")
}
