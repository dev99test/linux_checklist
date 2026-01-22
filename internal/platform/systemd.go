package platform

import "strings"

func IsServiceEnabled(runner Runner, name string) (bool, error) {
	out, _, err := runner.Run("systemctl", "is-enabled", name)
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(out) == "enabled", nil
}

func IsServiceActive(runner Runner, name string) (bool, error) {
	out, _, err := runner.Run("systemctl", "is-active", name)
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(out) == "active", nil
}
