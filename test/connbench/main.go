// Command connbench measures the time of a TCP connect to a loopback port,
// to compare a machine with and without the eBPF programs of the hub (F005).
//
//	connbench [-n 20000]
package main

import (
	"flag"
	"fmt"
	"net"
	"os"
	"slices"
	"time"
)

func main() {
	n := flag.Int("n", 20000, "the number of connects")
	flag.Parse()

	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		fmt.Fprintln(os.Stderr, "connbench:", err)
		os.Exit(1)
	}
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			_ = c.Close()
		}
	}()
	addr := ln.Addr().String()
	times := make([]time.Duration, 0, *n)
	for range *n {
		start := time.Now()
		c, err := net.Dial("tcp4", addr)
		d := time.Since(start)
		if err != nil {
			fmt.Fprintln(os.Stderr, "connbench:", err)
			os.Exit(1)
		}
		_ = c.Close()
		times = append(times, d)
	}
	slices.Sort(times)
	var sum time.Duration
	for _, d := range times {
		sum += d
	}
	pct := func(p float64) time.Duration { return times[int(p*float64(len(times)-1))] }
	fmt.Printf("connects=%d mean=%s p50=%s p90=%s p99=%s\n",
		len(times), sum/time.Duration(len(times)), pct(0.50), pct(0.90), pct(0.99))
}
