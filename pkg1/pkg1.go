package pkg1

import (
	"fmt"
	"go-init-lifecycle/helper"
)

var Var = helper.PrintAndReturn("pkg1: package variable initialized")

func init() {
	fmt.Println("pkg1: init() called")
}
