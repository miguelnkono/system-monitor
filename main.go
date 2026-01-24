package main

import (
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

func main() {
	// channel to listen for os signal
	stopChan := make(chan os.Signal, 1)
	signal.Notify(stopChan, syscall.SIGINT, syscall.SIGTERM)

	// channel to signal when to print system info
	printChan := make(chan struct{})

	var wait_group sync.WaitGroup

	// start a goroutine to handle system info printing
	wait_group.Add(1)
	go func() {
		defer wait_group.Done()
		printSystemInfo(printChan)
	}()

	// create a ticker to signal every 10 seconds
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	// main loop to handle signals and ticker as well as keep the main goroutine running
	for {
		select {
		case <-ticker.C:
			printChan <- struct{}{}
		case <-stopChan:
			fmt.Println("Received stop signal, stopping...")
			close(printChan)
			wait_group.Wait()
			return
		}
	}
}

func printSystemInfo(printChan chan struct{}) {
	for range printChan {
		cpuUsage, _ := GetCPUStats()
		memoryUsage, _ := GetMEMStats()
		runningProcesses, _ := GetProcesses(10)

		fmt.Println("CPU Percentage:    ", cpuUsage)
		fmt.Println("Memory Percentage: ", memoryUsage)
		fmt.Println("Running Processes: ", runningProcesses)

	}
}
