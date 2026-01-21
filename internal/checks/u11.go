package checks

import "linux_checklist/internal/audit"

func NewU11() audit.Check {
	return newManualCheck("U-11", "관리자 그룹에 최소한의 계정 포함", `확인 명령: getent group sudo`, `관리자 그룹(sudo)에 최소한의 계정만 포함되도록 관리하십시오.`)
}
