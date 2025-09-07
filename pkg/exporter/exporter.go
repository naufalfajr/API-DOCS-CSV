package exporter

import (
	"api-docs-csv/pkg/fetcher"
	"os"
	"fmt"
	"encoding/csv"
	"strings"
)

func ExportToCSV(filename string, docs *fetcher.APIDocs) error {
	csvFile, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("error creating CSV file: %w", err)
	}
	defer csvFile.Close()

	writer := csv.NewWriter(csvFile)
	defer writer.Flush()

	writer.Write([]string{"Path", "Method"})

	for path, methods := range docs.Paths {
		for method := range methods {
			writer.Write([]string{path, strings.ToUpper(method)})
		}
	}
	return nil
}