package main

import (
	"flag"
	"fmt"
)

func main() {
	streams := flag.Int("streams", 16, "parallel HTTP byte-range streams")
	rate := flag.Int("rate-mbps", 250, "bandwidth cap in Mbps")
	flag.Parse()
	fmt.Printf("mister-download-manager | streams=%d | cap=%dMbps | resume=enabled | extensions=chrome,firefox,edge\n", *streams, *rate)
}
