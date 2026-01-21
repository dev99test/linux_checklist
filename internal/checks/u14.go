package checks

import "linux_checklist/internal/audit"

func NewU14() audit.Check {
	return newManualCheck("U-14", "사용자 shell 점검", `확인 명령: awk -F: '{print $1,$7}' /etc/passwd`, `불필요한 로그인 셸을 가진 계정이 없는지 확인하십시오.`)
}
