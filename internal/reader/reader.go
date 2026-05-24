package reader

import (
	"encoding/csv"
	"io"
	"os"
)

type CrimeReader struct {
	filePath string
	limit    int
}

func New(filePath string, limit int) *CrimeReader {
	return &CrimeReader{filePath: filePath, limit: limit}
}

func (r *CrimeReader) Read(fn func(record map[string]string) error) error {
	f, err := os.Open(r.filePath)
	if err != nil {
		return err
	}
	defer f.Close()

	csvReader := csv.NewReader(f)

	headers, err := csvReader.Read()
	if err != nil {
		return err
	}

	count := 0
	for {
		if r.limit > 0 && count >= r.limit {
			break
		}
		row, err := csvReader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}

		record := make(map[string]string, len(headers))
		for i, h := range headers {
			if i < len(row) {
				record[h] = row[i]
			}
		}

		if err := fn(record); err != nil {
			return err
		}
		count++
	}
	return nil
}
