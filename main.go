package main

import (
	"fmt"
	"github.com/fatih/color"
	"hexlet-go/greeting"
)

func main() {
	color.Set(color.FgYellow)
	fmt.Println(greeting.Hello())
}
