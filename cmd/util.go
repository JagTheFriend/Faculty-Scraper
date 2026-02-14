package cmd

import (
	"encoding/csv"
	"os"
)

// GetFileContent reads a CSV file and returns its records as a 2D slice of strings.
func GetFileContent(path string) ([][]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	reader := csv.NewReader(f)
	// Some CSVs might have different comma counts or quotes;
	// setting FieldsPerRecord to -1 allows variable lengths if necessary.
	reader.FieldsPerRecord = -1

	records, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}

	return records, nil
}
