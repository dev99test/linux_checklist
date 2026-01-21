package checks

import "linux_checklist/internal/audit"

func NewU45() audit.Check {
	return newManualCheck("U-45", "NIS, NIS+ 점검", `확인 명령: systemctl is-enabled ypbind`, `NIS/NIS+ 서비스 사용 여부를 확인하십시오.`)
}
