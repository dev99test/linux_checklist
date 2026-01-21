package checks

import "linux_checklist/internal/audit"

func NewU36() audit.Check {
	return newManualCheck("U-36", "Finger 서비스 비활성화", `확인 명령: systemctl is-enabled finger`, `Finger 서비스가 비활성화되어 있는지 확인하십시오.`)
}
