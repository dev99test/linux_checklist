package platform

import (
	"bytes"
	"os/exec"
)

type Runner interface {
	Run(name string, args ...string) (string, string, error)
}

type DefaultRunner struct{}

func NewRunner() Runner {
	return DefaultRunner{}
}

func (DefaultRunner) Run(name string, args ...string) (string, string, error) {
	cmd := exec.Command(name, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	return stdout.String(), stderr.String(), err
}
