package checks

import "linux_checklist/internal/model"

func NewU72() model.Check {
	return newManualCheck("U-72", "로그의 정기적 검토 및 보고", `확인 파일: /var/log /etc/logrotate.d`, `로그 검토/보고 체계가 있는지 확인하십시오.`)
}
