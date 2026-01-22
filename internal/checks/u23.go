package checks

import (
	"linux_checklist/internal/model"
	"linux_checklist/internal/platform"
)

type U23Check struct{}

func (c U23Check) Code() string  { return "U-23" }
func (c U23Check) Title() string { return "/etc/services 파일 소유자 및 권한 설정" }

func (c U23Check) Scan(ctx model.Context) model.Result {
	uid, _ := platform.LookupUser("root")
	gid, _ := platform.LookupGroup("root")
	return CheckFilePerm(c.Code(), c.Title(), FilePermExpectation{Path: "/etc/services", Mode: 0o644, UID: uid, GID: gid})
}

func (c U23Check) Fix(ctx model.Context) model.FixResult {
	uid, _ := platform.LookupUser("root")
	gid, _ := platform.LookupGroup("root")
	return FixFilePerm(ctx, FilePermExpectation{Path: "/etc/services", Mode: 0o644, UID: uid, GID: gid}, c.Code())
}

func NewU23() model.Check {
	return U23Check{}
}
