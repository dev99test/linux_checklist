package main

import (
	"flag"
	"fmt"
	"os"

	"linux_checklist/internal/audit"
	"linux_checklist/internal/checks"
	"linux_checklist/internal/model"
	"linux_checklist/internal/report"
)

func main() {
	apply := flag.Bool("apply", false, "apply fixes (default: dry-run)")
	jsonlPath := flag.String("jsonl", "report.jsonl", "path to JSONL report")
	csvPath := flag.String("csv", "report.csv", "path to CSV report")
	flag.Parse()

	ctx := model.Context{Apply: *apply}
	engine := audit.New(checks.Registry())
	reportData := engine.Run(ctx)

	if err := report.WriteJSONL(*jsonlPath, reportData.Results); err != nil {
		fmt.Fprintf(os.Stderr, "failed to write JSONL: %v\n", err)
		os.Exit(1)
	}
	if err := report.WriteCSV(*csvPath, reportData.Results); err != nil {
		fmt.Fprintf(os.Stderr, "failed to write CSV: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Summary: PASS=%d FAIL=%d MANUAL=%d NA=%d\n", reportData.Summary.Pass, reportData.Summary.Fail, reportData.Summary.Manual, reportData.Summary.NA)
	fmt.Printf("Reports: %s, %s\n", *jsonlPath, *csvPath)
}
