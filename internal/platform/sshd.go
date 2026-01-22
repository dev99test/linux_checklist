package platform

import (
	"bufio"
	"strings"
)

func ParseSSHDConfig(content string) map[string]string {
	cfg := map[string]string{}
	scanner := bufio.NewScanner(strings.NewReader(content))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) >= 2 {
			key := strings.ToLower(fields[0])
			cfg[key] = strings.Join(fields[1:], " ")
		}
	}
	return cfg
}
