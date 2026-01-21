package checks

import (
	"linux_checklist/internal/audit"
	"linux_checklist/internal/platform"
)

type U18Check struct{}

func (c U18Check) Code() string  { return "U-18" }
func (c U18Check) Title() string { return "/etc/passwd 파일 소유자 및 권한 설정" }

func (c U18Check) Scan(ctx audit.Context) audit.Result {
	uid, _ := platform.LookupUser("root")
	gid, _ := platform.LookupGroup("root")
	return CheckFilePerm(c.Code(), c.Title(), FilePermExpectation{Path: "/etc/passwd", Mode: 0o644, UID: uid, GID: gid})
}

func (c U18Check) Fix(ctx audit.Context) audit.FixResult {
	uid, _ := platform.LookupUser("root")
	gid, _ := platform.LookupGroup("root")
	return FixFilePerm(ctx, FilePermExpectation{Path: "/etc/passwd", Mode: 0o644, UID: uid, GID: gid})
}

func NewU18() audit.Check {
	return U18Check{}
}
