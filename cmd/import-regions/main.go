package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/theluxuryasia/api-backend-lap-go/internal/adapters/repository/gormrepo"
	"github.com/theluxuryasia/api-backend-lap-go/internal/application/regions"
	"github.com/theluxuryasia/api-backend-lap-go/internal/platform/config"
	"github.com/theluxuryasia/api-backend-lap-go/internal/platform/database"
)

const maxDumpBytes = 16 << 20

func readDump(ctx context.Context, localFile, source string) (io.Reader, error) {
	var reader io.ReadCloser
	if localFile != "" {
		file, err := os.Open(localFile)
		if err != nil {
			return nil, err
		}
		reader = file
	} else {
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, source, nil)
		if err != nil {
			return nil, err
		}
		response, err := (&http.Client{Timeout: 45 * time.Second}).Do(request)
		if err != nil {
			return nil, err
		}
		if response.StatusCode != http.StatusOK {
			response.Body.Close()
			return nil, fmt.Errorf("download returned HTTP %d", response.StatusCode)
		}
		reader = response.Body
	}
	defer reader.Close()

	data, err := io.ReadAll(io.LimitReader(reader, maxDumpBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxDumpBytes {
		return nil, fmt.Errorf("region source exceeds %d bytes", maxDumpBytes)
	}
	return bytes.NewReader(data), nil
}

func main() {
	regionsFile := flag.String("regions", "", "Local wilayah.sql instead of the Emsifa v2 upstream source")
	postalFile := flag.String("postal", "", "Local wilayah_kodepos.sql instead of the Emsifa v2 upstream source")
	checkOnly := flag.Bool("check", false, "Parse and validate without changing the database")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	regional, err := readDump(ctx, *regionsFile, regions.EmsifaRegionSource)
	if err != nil {
		log.Fatalf("region source: %v", err)
	}
	postal, err := readDump(ctx, *postalFile, regions.EmsifaPostalSource)
	if err != nil {
		log.Fatalf("postal source: %v", err)
	}
	entries, err := regions.ParseEmsifa(regional, postal)
	if err != nil {
		log.Fatal(err)
	}

	var counts [5]int
	var postalCount int
	for _, entry := range entries {
		counts[entry.Level]++
		if entry.PostalCode != nil {
			postalCount++
		}
	}
	log.Printf("Validated Emsifa data: %d provinces, %d cities/regencies, %d districts, %d villages, %d postal mappings.",
		counts[regions.Province], counts[regions.City], counts[regions.District], counts[regions.Village], postalCount)
	if *checkOnly {
		return
	}
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	db, err := database.Open(cfg.DSN)
	if err != nil {
		log.Fatal(err)
	}
	if err := (gormrepo.Regions{DB: db}).Import(ctx, entries); err != nil {
		log.Fatal(err)
	}
	log.Printf("Imported %d Emsifa regions.", len(entries))
}
