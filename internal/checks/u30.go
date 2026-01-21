package checks

import "linux_checklist/internal/model"

func NewU30() model.Check {
	return newManualCheck("U-30", "hosts.lpd 파일 소유자 및 권한 설정", `확인 파일: /etc/hosts.lpd`, `파일 소유자와 권한을 점검하십시오.`)
}
