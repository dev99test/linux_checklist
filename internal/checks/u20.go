package checks

import (
	"linux_checklist/internal/audit"
	"linux_checklist/internal/platform"
)

type U20Check struct{}

func (c U20Check) Code() string  { return "U-20" }
func (c U20Check) Title() string { return "/etc/hosts 파일 소유자 및 권한 설정" }

func (c U20Check) Scan(ctx audit.Context) audit.Result {
	uid, _ := platform.LookupUser("root")
	gid, _ := platform.LookupGroup("root")
	return CheckFilePerm(c.Code(), c.Title(), FilePermExpectation{Path: "/etc/hosts", Mode: 0o644, UID: uid, GID: gid})
}

func (c U20Check) Fix(ctx audit.Context) audit.FixResult {
	uid, _ := platform.LookupUser("root")
	gid, _ := platform.LookupGroup("root")
	return FixFilePerm(ctx, FilePermExpectation{Path: "/etc/hosts", Mode: 0o644, UID: uid, GID: gid})
}

func NewU20() audit.Check {
	return U20Check{}
}
