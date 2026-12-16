package main

import (
	"fmt"
	"github.com/fatih/color"
	"github.com/LanaBanana89/hexlet-go/greeting"
)

func main() {
	color.Set(color.FgGreen)
	fmt.Println(greeting.Hello())
}
