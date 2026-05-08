// Converts the rinha references dataset (JSON or JSON.gz) into the packed
// binary blob consumed by internal/refblob.
package main

import (
	"bufio"
	"compress/gzip"
	"encoding/binary"
	"encoding/json"
	"flag"
	"io"
	"log"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/rinha-backend-2026-lucas-go/internal/refblob"
)

type record struct {
	Vector []float32 `json:"vector"`
	Label  string    `json:"label"`
}

func main() {
	in := flag.String("in", "data/references.json", "input JSON or JSON.gz file")
	out := flag.String("out", "data/references.bin", "output binary blob")
	flag.Parse()

	start := time.Now()

	f, err := os.Open(*in)
	if err != nil {
		log.Fatalf("open input: %v", err)
	}
	defer f.Close()

	var r io.Reader = bufio.NewReaderSize(f, 1<<20)
	if strings.HasSuffix(*in, ".gz") {
		gz, err := gzip.NewReader(r)
		if err != nil {
			log.Fatalf("gzip: %v", err)
		}
		defer gz.Close()
		r = gz
	}

	if err := os.MkdirAll(filepath.Dir(*out), 0o755); err != nil {
		log.Fatalf("mkdir output dir: %v", err)
	}
	of, err := os.Create(*out)
	if err != nil {
		log.Fatalf("create output: %v", err)
	}
	defer of.Close()

	bw := bufio.NewWriterSize(of, 1<<20)

	// Reserve header — rewrite at the end once count is known.
	var headerPad [refblob.HeaderSize]byte
	if _, err := bw.Write(headerPad[:]); err != nil {
		log.Fatalf("write header pad: %v", err)
	}

	dec := json.NewDecoder(r)
	tok, err := dec.Token()
	if err != nil {
		log.Fatalf("read open token: %v", err)
	}
	if d, ok := tok.(json.Delim); !ok || d != '[' {
		log.Fatalf("expected '[' at top level, got %v", tok)
	}

	var (
		count      uint64
		fraudCount uint64
		labels     = make([]byte, 0, 3_500_000)
		vecBuf     [refblob.Dim * 4]byte
	)

	for dec.More() {
		var rec record
		if err := dec.Decode(&rec); err != nil {
			log.Fatalf("decode record %d: %v", count, err)
		}
		if len(rec.Vector) != refblob.Dim {
			log.Fatalf("record %d: expected %d dims, got %d", count, refblob.Dim, len(rec.Vector))
		}
		for i, v := range rec.Vector {
			binary.LittleEndian.PutUint32(vecBuf[i*4:], math.Float32bits(v))
		}
		if _, err := bw.Write(vecBuf[:]); err != nil {
			log.Fatalf("write vector: %v", err)
		}

		var lb byte
		switch rec.Label {
		case "legit":
			lb = refblob.LabelLegit
		case "fraud":
			lb = refblob.LabelFraud
			fraudCount++
		default:
			log.Fatalf("record %d: unknown label %q", count, rec.Label)
		}
		labels = append(labels, lb)
		count++

		if count%500_000 == 0 {
			log.Printf("processed %d records (%.1fs)", count, time.Since(start).Seconds())
		}
	}

	if _, err := bw.Write(labels); err != nil {
		log.Fatalf("write labels: %v", err)
	}
	if err := bw.Flush(); err != nil {
		log.Fatalf("flush: %v", err)
	}

	if _, err := of.Seek(0, io.SeekStart); err != nil {
		log.Fatalf("seek for header: %v", err)
	}
	var hdr [refblob.HeaderSize]byte
	copy(hdr[0:8], refblob.Magic)
	binary.LittleEndian.PutUint32(hdr[8:12], refblob.Version)
	binary.LittleEndian.PutUint32(hdr[12:16], refblob.Dim)
	binary.LittleEndian.PutUint64(hdr[16:24], count)
	if _, err := of.Write(hdr[:]); err != nil {
		log.Fatalf("write header: %v", err)
	}

	totalBytes := int64(refblob.HeaderSize) + int64(count)*int64(refblob.Dim*4+1)
	log.Printf("done: %d records (%.2f%% fraud), %d bytes, out=%s, %.1fs",
		count, 100*float64(fraudCount)/float64(count), totalBytes, *out, time.Since(start).Seconds())
}
