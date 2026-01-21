package checks

import (
	"linux_checklist/internal/model"
	"linux_checklist/internal/platform"
)

type U20Check struct{}

func (c U20Check) Code() string  { return "U-20" }
func (c U20Check) Title() string { return "/etc/hosts 파일 소유자 및 권한 설정" }

func (c U20Check) Scan(ctx model.Context) model.Result {
	uid, _ := platform.LookupUser("root")
	gid, _ := platform.LookupGroup("root")
	return CheckFilePerm(c.Code(), c.Title(), FilePermExpectation{Path: "/etc/hosts", Mode: 0o644, UID: uid, GID: gid})
}

func (c U20Check) Fix(ctx model.Context) model.FixResult {
	uid, _ := platform.LookupUser("root")
	gid, _ := platform.LookupGroup("root")
	return FixFilePerm(ctx, FilePermExpectation{Path: "/etc/hosts", Mode: 0o644, UID: uid, GID: gid}, c.Code())
}

func NewU20() model.Check {
	return U20Check{}
}
