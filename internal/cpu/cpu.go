package cpu

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"strconv"
	"time"
)

const (
	path = "/proc/stat"
)

type CPU struct {
	name    string
	user    uint64
	nice    uint64
	system  uint64
	idle    uint64
	ioWait  uint64
	irq     uint64
	softIrq uint64
	steal   uint64
}

type Metrics struct {
	Usage float64
}

func NewCPU() *CPU {
	return &CPU{}
}

func (cpu *CPU) Collect() (Metrics, error) {
	cpu1, err := read()
	if err != nil {
		return Metrics{}, err
	}

	time.Sleep(time.Second * 1)

	cpu2, err := read()
	if err != nil {
		return Metrics{}, err
	}

	busy1 := cpu1.user + cpu1.nice + cpu1.system + cpu1.irq + cpu1.softIrq + cpu1.steal
	busy2 := cpu2.user + cpu2.nice + cpu2.system + cpu2.irq + cpu2.softIrq + cpu2.steal

	total1 := busy1 + cpu1.idle + cpu1.ioWait
	total2 := busy2 + cpu2.idle + cpu2.ioWait

	cpuMetric := (float64(busy2-busy1) / float64(total2-total1)) * 100

	return Metrics{
		Usage: cpuMetric,
	}, nil
}

func read() (CPU, error) {
	f, err := os.Open(path)
	if err != nil {
		return CPU{}, err
	}
	defer f.Close()

	cpu := CPU{}

	scanner := bufio.NewScanner(f)

	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			return CPU{}, err
		}
		return CPU{}, fmt.Errorf("empty %s", path)
	}

	data := scanner.Bytes()
	parts := bytes.Fields(data)

	if len(parts) < 9 {
		return CPU{}, fmt.Errorf("invalid CPU data in %s", path)
	}

	cpu.name = string(parts[0])
	cpu.user, _ = strconv.ParseUint(string(parts[1]), 10, 64)
	cpu.nice, _ = strconv.ParseUint(string(parts[2]), 10, 64)
	cpu.system, _ = strconv.ParseUint(string(parts[3]), 10, 64)
	cpu.idle, _ = strconv.ParseUint(string(parts[4]), 10, 64)
	cpu.ioWait, _ = strconv.ParseUint(string(parts[5]), 10, 64)
	cpu.irq, _ = strconv.ParseUint(string(parts[6]), 10, 64)
	cpu.softIrq, _ = strconv.ParseUint(string(parts[7]), 10, 64)
	cpu.steal, _ = strconv.ParseUint(string(parts[8]), 10, 64)

	return cpu, nil

}
