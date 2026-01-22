package checks

import (
	"linux_checklist/internal/model"
	"linux_checklist/internal/platform"
)

type U18Check struct{}

func (c U18Check) Code() string  { return "U-18" }
func (c U18Check) Title() string { return "/etc/passwd 파일 소유자 및 권한 설정" }

func (c U18Check) Scan(ctx model.Context) model.Result {
	uid, _ := platform.LookupUser("root")
	gid, _ := platform.LookupGroup("root")
	return CheckFilePerm(c.Code(), c.Title(), FilePermExpectation{Path: "/etc/passwd", Mode: 0o644, UID: uid, GID: gid})
}

func (c U18Check) Fix(ctx model.Context) model.FixResult {
	uid, _ := platform.LookupUser("root")
	gid, _ := platform.LookupGroup("root")
	return FixFilePerm(ctx, FilePermExpectation{Path: "/etc/passwd", Mode: 0o644, UID: uid, GID: gid}, c.Code())
}

func NewU18() model.Check {
	return U18Check{}
}
