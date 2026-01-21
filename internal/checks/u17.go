package checks

import "linux_checklist/internal/audit"

func NewU17() audit.Check {
	return newManualCheck("U-17", "파일 및 디렉터리 소유자 설정", `확인 명령: find / -xdev \( -nouser -o -nogroup \)`, `소유자/그룹이 없는 파일이 없는지 점검하십시오.`)
}
