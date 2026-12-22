package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/drobyshevv/linux-monitor/internal/cpu"
	"github.com/drobyshevv/linux-monitor/internal/file_system"
	"github.com/drobyshevv/linux-monitor/internal/ram"
)

func main() {
	cpuCollector := cpu.NewCPU()
	ramCollector := ram.NewRAM()
	fsCollector := file_system.NewFileSystem()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				cpuMetrics, err := cpuCollector.Collect()
				if err != nil {
					fmt.Println("CPU error:", err)
					continue
				}

				ramMetrics, err := ramCollector.Collect()
				if err != nil {
					fmt.Println("RAM error:", err)
					continue
				}

				fsMetrics, err := fsCollector.Collect()
				if err != nil {
					fmt.Println("Filesystem error:", err)
					continue
				}

				fmt.Print("\033[2J\033[H")

				fmt.Println("========== LINUX MONITOR ==========")

				fmt.Println("\nCPU")
				fmt.Printf("Usage:       %.2f%%\n", cpuMetrics.Usage)

				fmt.Println("\nRAM")
				fmt.Printf("Total:       %.2f GB\n", float64(ramMetrics.Total)/1024/1024)
				fmt.Printf("Used:        %.2f GB\n", float64(ramMetrics.Used)/1024/1024)
				fmt.Printf("Available:   %.2f GB\n", float64(ramMetrics.Available)/1024/1024)
				fmt.Printf("Free:        %.2f GB\n", float64(ramMetrics.Free)/1024/1024)
				fmt.Printf("Usage:       %.2f%%\n", ramMetrics.Usage)
				fmt.Printf("Swap Total:  %.2f GB\n", float64(ramMetrics.SwapTotal)/1024/1024)
				fmt.Printf("Swap Used:   %.2f GB\n", float64(ramMetrics.SwapUsed)/1024/1024)
				fmt.Printf("Swap Usage:  %.2f%%\n", ramMetrics.SpawUsage)

				fmt.Println("\nFILESYSTEM")
				fmt.Printf("Total:       %.2f GB\n", float64(fsMetrics.Total)/1024/1024/1024)
				fmt.Printf("Used:        %.2f GB\n", float64(fsMetrics.Used)/1024/1024/1024)
				fmt.Printf("Free:        %.2f GB\n", float64(fsMetrics.Free)/1024/1024/1024)
				fmt.Printf("Available:   %.2f GB\n", float64(fsMetrics.Available)/1024/1024/1024)

				fmt.Println("\n===================================")
			}
		}
	}()

	sig, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	<-sig.Done()
	stop()

	cancel()

	select {
	case <-ctx.Done():
		fmt.Println("successful program shutdown")
		return
	case <-time.After(time.Second * 5):
		fmt.Println("time out")
		os.Exit(1)
	}
}
