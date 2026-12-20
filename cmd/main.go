package main

import (
	"fmt"
	"github.com/drobyshevv/linux-monitor/internal/cpu"
)

func main() {
	cpu := cpu.NewCPU()
	m, err := cpu.Collect()
	if err != nil {
		panic(err)
	}
	fmt.Println(m.Usage)
}
