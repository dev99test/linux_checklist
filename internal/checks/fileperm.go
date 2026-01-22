package checks

import (
	"fmt"
	"os"

	"linux_checklist/internal/model"
	"linux_checklist/internal/platform"
)

type FilePermExpectation struct {
	Path string
	Mode os.FileMode
	UID  int
	GID  int
}

func CheckFilePerm(code, title string, expect FilePermExpectation) model.Result {
	if !platform.IsRoot() {
		return model.NewResult(code, title, model.StatusManual, "root 권한이 없어 파일 권한 확인 불가", fmt.Sprintf("root 권한으로 %s 권한과 소유자를 확인하십시오.", expect.Path), "auto")
	}
	mode, err := platform.FileMode(expect.Path)
	if err != nil {
		return model.NewResult(code, title, model.StatusManual, fmt.Sprintf("%s 접근 실패: %v", expect.Path, err), "파일 존재 여부와 권한을 확인하십시오.", "auto")
	}
	uid, gid, err := platform.FileOwner(expect.Path)
	if err != nil {
		return model.NewResult(code, title, model.StatusManual, fmt.Sprintf("%s 소유자 확인 실패: %v", expect.Path, err), "파일 소유자를 확인하십시오.", "auto")
	}
	modeOK := mode&^expect.Mode == 0
	ownerOK := uid == expect.UID && gid == expect.GID
	if modeOK && ownerOK {
		return model.NewResult(code, title, model.StatusPass, fmt.Sprintf("%s mode=%#o uid=%d gid=%d", expect.Path, mode, uid, gid), "현재 설정을 유지하십시오.", "auto")
	}
	return model.NewResult(code, title, model.StatusFail, fmt.Sprintf("%s mode=%#o uid=%d gid=%d", expect.Path, mode, uid, gid), fmt.Sprintf("%s의 소유자(root:root)와 권한(%#o 이하)을 설정하십시오.", expect.Path, expect.Mode), "auto")
}

func FixFilePerm(ctx model.Context, expect FilePermExpectation, code string) model.FixResult {
	if !platform.IsRoot() {
		return model.FixNotApplied(code, "root 권한이 없어 변경할 수 없습니다.")
	}
	if !ctx.Apply {
		return model.FixNotApplied(code, fmt.Sprintf("dry-run: %s 소유자 root:root 및 권한 %#o 설정 예정", expect.Path, expect.Mode))
	}
	if err := os.Chown(expect.Path, expect.UID, expect.GID); err != nil {
		return model.FixError(code, fmt.Sprintf("소유자 변경 실패: %v", err))
	}
	if err := os.Chmod(expect.Path, expect.Mode); err != nil {
		return model.FixError(code, fmt.Sprintf("권한 변경 실패: %v", err))
	}
	return model.FixApplied(code, fmt.Sprintf("%s 소유자 및 권한 수정 완료", expect.Path))
}
