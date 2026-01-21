package checks

import "linux_checklist/internal/model"

func NewU31() model.Check {
	return newManualCheck("U-31", "NIS 서비스 비활성화", `확인 명령: systemctl is-enabled ypserv`, `NIS 서비스가 비활성화되어 있는지 확인하십시오.`)
}
