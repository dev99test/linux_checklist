package checks

import "linux_checklist/internal/audit"

func NewU12() audit.Check {
	return newManualCheck("U-12", "계정이 존재하지 않는 GID 금지", `확인 명령: awk -F: '{print $4}' /etc/passwd | sort -n | uniq -c`, `사용자 계정과 매칭되지 않는 GID가 있는지 확인하십시오.`)
}
