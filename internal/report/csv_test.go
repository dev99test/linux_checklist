package report

import (
	"os"
	"path/filepath"
	"testing"

	"linux_checklist/internal/model"
)

func TestWriteCSVWritesBOM(t *testing.T) {
	path := filepath.Join(t.TempDir(), "report.csv")
	results := []model.Result{
		{Code: "U-01", Title: "root 계정 원격 접속 제한", Status: model.StatusPass},
	}

	if err := WriteCSV(path, results); err != nil {
		t.Fatalf("WriteCSV failed: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}
	if len(data) < 3 {
		t.Fatalf("expected at least 3 bytes, got %d", len(data))
	}
	if data[0] != 0xEF || data[1] != 0xBB || data[2] != 0xBF {
		t.Fatalf("missing UTF-8 BOM: got %x %x %x", data[0], data[1], data[2])
	}
}
