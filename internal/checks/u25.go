package checks

import "linux_checklist/internal/audit"

func NewU25() audit.Check {
	return newManualCheck("U-25", "사용자, 시스템 시작파일 및 환경파일 소유자 및 권한 설정", `확인 파일: /etc/profile /etc/bash.bashrc ~/.bashrc ~/.profile`, `파일 소유자/권한을 점검하십시오.`)
}
