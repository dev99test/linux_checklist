package report

import (
	"bufio"
	"encoding/json"
	"os"

	"linux_checklist/internal/model"
)

func WriteJSONL(path string, results []model.Result) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := bufio.NewWriter(file)
	for _, result := range results {
		data, err := json.Marshal(result)
		if err != nil {
			return err
		}
		if _, err := writer.Write(append(data, '\n')); err != nil {
			return err
		}
	}
	return writer.Flush()
}
