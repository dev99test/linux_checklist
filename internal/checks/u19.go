package checks

import (
	"linux_checklist/internal/audit"
	"linux_checklist/internal/platform"
)

type U19Check struct{}

func (c U19Check) Code() string  { return "U-19" }
func (c U19Check) Title() string { return "/etc/shadow 파일 소유자 및 권한 설정" }

func (c U19Check) Scan(ctx audit.Context) audit.Result {
	uid, _ := platform.LookupUser("root")
	gid, _ := platform.LookupGroup("root")
	return CheckFilePerm(c.Code(), c.Title(), FilePermExpectation{Path: "/etc/shadow", Mode: 0o640, UID: uid, GID: gid})
}

func (c U19Check) Fix(ctx audit.Context) audit.FixResult {
	uid, _ := platform.LookupUser("root")
	gid, _ := platform.LookupGroup("root")
	return FixFilePerm(ctx, FilePermExpectation{Path: "/etc/shadow", Mode: 0o640, UID: uid, GID: gid})
}

func NewU19() audit.Check {
	return U19Check{}
}
