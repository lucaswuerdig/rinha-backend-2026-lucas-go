// Smoke-tests the mmap loader: opens the blob and prints summary stats.
package main

import (
	"flag"
	"fmt"
	"log"
	"time"

	"github.com/rinha-backend-2026-lucas-go/internal/refblob"
)

func main() {
	path := flag.String("in", "data/references.bin", "binary blob to inspect")
	flag.Parse()

	start := time.Now()
	d, err := refblob.Open(*path)
	if err != nil {
		log.Fatalf("open: %v", err)
	}
	defer d.Close()
	openMs := time.Since(start).Seconds() * 1000

	var fraud, legit int
	for _, l := range d.Labels {
		if l == refblob.LabelFraud {
			fraud++
		} else {
			legit++
		}
	}

	fmt.Printf("path:    %s\n", *path)
	fmt.Printf("count:   %d\n", d.Count)
	fmt.Printf("dim:     %d\n", refblob.Dim)
	fmt.Printf("fraud:   %d (%.2f%%)\n", fraud, 100*float64(fraud)/float64(d.Count))
	fmt.Printf("legit:   %d (%.2f%%)\n", legit, 100*float64(legit)/float64(d.Count))
	fmt.Printf("open:    %.2f ms (mmap+validate, no scan)\n", openMs)
	fmt.Printf("first:   %v label=%d\n", d.Vector(0), d.Labels[0])
	last := d.Count - 1
	fmt.Printf("last:    %v label=%d\n", d.Vector(last), d.Labels[last])
}
