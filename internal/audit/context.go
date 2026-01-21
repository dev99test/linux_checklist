package audit

import "linux_checklist/internal/platform"

type Context struct {
	Apply  bool
	Runner platform.Runner
}

func NewContext(apply bool) Context {
	return Context{
		Apply:  apply,
		Runner: platform.NewRunner(),
	}
}
