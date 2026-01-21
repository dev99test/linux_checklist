package checks

import "linux_checklist/internal/audit"

func NewU34() audit.Check {
	return newManualCheck("U-34", "홈디렉터리로 지정한 디렉터리 존재 관리", `확인 명령: awk -F: '$3>=1000 {print $1,$6}' /etc/passwd`, `존재하지 않는 홈디렉터리를 수정하십시오.`)
}
