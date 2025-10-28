package main

import (
	"fmt"
	"go-init-lifecycle/helper"
	_ "go-init-lifecycle/pkg1"
	_ "go-init-lifecycle/pkg2"
)

var mainVar = helper.PrintAndReturn("main: package variable initialized")

func init() {
	fmt.Println("main: init() called")
}

func main() {
	fmt.Println("main: main() called")
}

