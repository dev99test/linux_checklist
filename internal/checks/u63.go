package checks

import "linux_checklist/internal/audit"

func NewU63() audit.Check {
	return newManualCheck("U-63", "Ftpusers 파일 소유자 및 권한 설정", `확인 파일: /etc/ftpusers`, `파일 소유자와 권한을 점검하십시오.`)
}
