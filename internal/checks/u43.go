package checks

import "linux_checklist/internal/audit"

func NewU43() audit.Check {
	return newManualCheck("U-43", "automountd 제거", `확인 명령: systemctl is-enabled autofs`, `자동 마운트 서비스가 비활성화되어 있는지 확인하십시오.`)
}
