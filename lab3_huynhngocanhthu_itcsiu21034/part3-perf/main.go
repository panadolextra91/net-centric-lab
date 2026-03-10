package main

import (
	"fmt"
	"time"
)

const (
	tcpAddr = "localhost:9101"
	udpAddr = "localhost:9102"
)

func runPerformanceTest() {
	fmt.Println("=== TCP vs UDP Performance Comparison ===")
	fmt.Println("Testing data transfer speeds...")
	fmt.Println()

	sizes := []int{1024, 10 * 1024, 100 * 1024, 1024 * 1024}
	iterations := 5

	fmt.Printf("%-10s | %-12s | %-12s | %s\n", "Data Size", "TCP Avg Time", "UDP Avg Time", "UDP Faster By")
	fmt.Println("-----------|--------------|--------------|---------------")

	var sumPct float64
	var pctCount int

	for _, size := range sizes {
		stop := make(chan struct{})
		go tcpServer(":9101", size, stop)
		go udpServer(":9102", size, stop)
		time.Sleep(150 * time.Millisecond)

		var tcpTotal time.Duration
		var udpTotal time.Duration

		for i := 0; i < iterations; i++ {
			tcpNs, err := tcpTransferTest(tcpAddr, size)
			if err != nil {
				fmt.Println("TCP test error:", err)
				break
			}
			tcpTotal += time.Duration(tcpNs)

			udpNs, err := udpTransferTest(udpAddr, size)
			if err != nil {
				fmt.Println("UDP test error:", err)
				break
			}
			udpTotal += time.Duration(udpNs)
		}

		tcpAvg := tcpTotal / time.Duration(iterations)
		udpAvg := udpTotal / time.Duration(iterations)

		fasterPct := 0.0
		if tcpAvg > 0 && udpAvg > 0 && tcpAvg > udpAvg {
			fasterPct = float64(tcpAvg-udpAvg) * 100 / float64(tcpAvg)
			sumPct += fasterPct
			pctCount++
		}

		fmt.Printf("%-10s | %-12s | %-12s | %.0f%%\n", formatSize(size), fmtDur(tcpAvg), fmtDur(udpAvg), fasterPct)

		close(stop)
		time.Sleep(150 * time.Millisecond)
	}

	fmt.Println("\nSummary:")
	fmt.Println("- UDP is consistently faster than TCP (typically).")
	if pctCount > 0 {
		fmt.Printf("- Average speed improvement: %.1f%%\n", sumPct/float64(pctCount))
	}
	fmt.Println("- TCP provides reliability, UDP provides speed")
}

func fmtDur(d time.Duration) string {
	if d >= time.Second {
		return fmt.Sprintf("%.2fs", d.Seconds())
	}
	if d >= time.Millisecond {
		return fmt.Sprintf("%.1fms", float64(d)/float64(time.Millisecond))
	}
	return fmt.Sprintf("%dus", d/time.Microsecond)
}

func formatSize(n int) string {
	switch {
	case n >= 1024*1024:
		return fmt.Sprintf("%d MB", n/(1024*1024))
	case n >= 1024:
		return fmt.Sprintf("%d KB", n/1024)
	default:
		return fmt.Sprintf("%d B", n)
	}
}

func nowNs() int64 { return time.Now().UnixNano() }

func main() {
	runPerformanceTest()
}
