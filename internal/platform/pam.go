package platform

import (
	"bufio"
	"strings"
)

type PAMLine struct {
	Module string
	Args   map[string]string
	Raw    string
}

func ParsePAMLines(content string) []PAMLine {
	lines := []PAMLine{}
	scanner := bufio.NewScanner(strings.NewReader(content))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 3 {
			continue
		}
		module := fields[2]
		args := map[string]string{}
		for _, field := range fields[3:] {
			if strings.Contains(field, "=") {
				parts := strings.SplitN(field, "=", 2)
				args[strings.TrimSpace(parts[0])] = strings.TrimSpace(parts[1])
			} else {
				args[strings.TrimSpace(field)] = ""
			}
		}
		lines = append(lines, PAMLine{Module: module, Args: args, Raw: line})
	}
	return lines
}

func FindPAMModule(lines []PAMLine, module string) []PAMLine {
	matches := []PAMLine{}
	for _, line := range lines {
		if strings.Contains(line.Module, module) {
			matches = append(matches, line)
		}
	}
	return matches
}
