package main

import (
	"fmt"
	"github.com/drobyshevv/linux-monitor/internal/ram"
)

func main() {
	ram := ram.NewRAM()
	m, err := ram.Collect()
	if err != nil {
		panic(err)
	}
	fmt.Printf("%+v\n", m)
}
