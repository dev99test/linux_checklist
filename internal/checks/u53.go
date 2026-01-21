package checks

import "linux_checklist/internal/audit"

func NewU53() audit.Check {
	return newManualCheck("U-53", "Apache 웹 프로세스 권한 제한", `확인 파일: /etc/apache2/envvars`, `User/Group 설정을 확인하십시오.`)
}
