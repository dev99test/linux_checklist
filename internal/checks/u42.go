package checks

import "linux_checklist/internal/audit"

func NewU42() audit.Check {
	return newManualCheck("U-42", "NFS 접근통제", `확인 파일: /etc/exports`, `NFS 공유에 접근 제어가 적용되어 있는지 확인하십시오.`)
}
