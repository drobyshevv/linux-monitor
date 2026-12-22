package ram

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"strconv"
)

const path = "/proc/meminfo"

type RAM struct {
	total     uint64
	free      uint64
	available uint64
	buffers   uint64
	cached    uint64
	swapTotal uint64
	swapFree  uint64
}

func NewRAM() *RAM {
	return &RAM{}
}

type Metrics struct {
	Total     uint64
	Used      uint64
	Available uint64
	Usage     float64
	Free      uint64
	SwapTotal uint64
	SwapUsed  uint64
	SpawUsage float64
}

func (ram *RAM) Collect() (Metrics, error) {
	f, err := os.Open(path)
	if err != nil {
		return Metrics{}, err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)

	for scanner.Scan() {
		parts := bytes.Fields(scanner.Bytes())
		if len(parts) == 0 {
			continue
		}
		if len(parts) == 1 {
			return Metrics{}, fmt.Errorf("invalid data in %s", path)
		}
		switch string(parts[0]) {
		case "MemTotal:":
			ram.total, err = strconv.ParseUint(string(parts[1]), 10, 64)
		case "MemFree:":
			ram.free, err = strconv.ParseUint(string(parts[1]), 10, 64)
		case "MemAvailable:":
			ram.available, err = strconv.ParseUint(string(parts[1]), 10, 64)
		case "Buffers:":
			ram.buffers, err = strconv.ParseUint(string(parts[1]), 10, 64)
		case "Cached:":
			ram.cached, err = strconv.ParseUint(string(parts[1]), 10, 64)
		case "SwapTotal:":
			ram.swapTotal, err = strconv.ParseUint(string(parts[1]), 10, 64)
		case "SwapFree:":
			ram.swapFree, err = strconv.ParseUint(string(parts[1]), 10, 64)
		}
	}

	m := Metrics{}

	m.Total = ram.total
	m.Used = ram.total - ram.available
	m.Available = ram.available
	m.Usage = (float64(m.Used) / float64(m.Total)) * 100
	m.Free = ram.free
	m.SwapTotal = ram.swapTotal
	m.SwapUsed = ram.swapTotal - ram.swapFree
	m.SpawUsage = (float64(m.SwapUsed) / float64(m.SwapTotal)) * 100

	return m, nil
}
