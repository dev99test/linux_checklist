package checks

import "linux_checklist/internal/audit"

func NewU65() audit.Check {
	return newManualCheck("U-65", "at 파일 소유자 및 권한 설정", `확인 파일: /etc/at.allow /etc/at.deny`, `파일 소유자와 권한을 점검하십시오.`)
}
