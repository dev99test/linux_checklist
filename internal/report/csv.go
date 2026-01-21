package report

import (
	"encoding/csv"
	"os"

	"linux_checklist/internal/model"
)

var utf8BOM = []byte{0xEF, 0xBB, 0xBF}

func WriteCSV(path string, results []model.Result) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	if _, err := file.Write(utf8BOM); err != nil {
		return err
	}

	writer := csv.NewWriter(file)
	writer.UseCRLF = true
	if err := writer.Write([]string{"code", "title", "status", "evidence", "recommendation", "source"}); err != nil {
		return err
	}
	for _, result := range results {
		if err := writer.Write([]string{result.Code, result.Title, string(result.Status), result.Evidence, result.Recommendation, result.Source}); err != nil {
			return err
		}
	}
	writer.Flush()
	return writer.Error()
}
