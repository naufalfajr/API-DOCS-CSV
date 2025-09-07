package main

import (
	"flag"
	"log"
	
	"api-docs-csv/pkg/fetcher"
	"api-docs-csv/pkg/parser"
	"api-docs-csv/pkg/exporter"
)

func main() {
	// Define a CLI flag: -url
	rawUrl := flag.String("url", "", "API docs URL (e.g. https://example.com/v2/api-docs)")
	flag.Parse()

	// Validate input
	if *rawUrl == "" {
		log.Fatalf("Usage: make run URL=<api-docs-url>")
	}

	// Step 1: Fetch docs
	docs, err := fetcher.FetchDocs(*rawUrl)
	if err != nil {
		log.Fatalf("failed to fetch docs: %v", err)
	}

	// Step 2: Extract service name
	service, err := parser.ExtractServiceName(*rawUrl)
	if err != nil {
		log.Fatalf("failed to extract service name: %v", err)
		return
	}

	// Step 3: Export to CSV
	outputFile := service+"_endpoints.csv"
	if err := exporter.ExportToCSV(outputFile, docs); err != nil {
		log.Fatalf("failed to export csv: %v", err)
		return
	}

	log.Printf("Service Endpoints exported to %s\n", outputFile)
}
