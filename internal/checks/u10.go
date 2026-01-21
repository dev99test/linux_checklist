package checks

import "linux_checklist/internal/audit"

func NewU10() audit.Check {
	return newManualCheck("U-10", "불필요한 계정 제거", `확인 명령: awk -F: '$3>=1000 {print $1}' /etc/passwd`, `불필요한 계정이 존재하는지 확인 후 제거하십시오.`)
}
