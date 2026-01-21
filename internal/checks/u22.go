package checks

import "linux_checklist/internal/model"

func NewU22() model.Check {
	return newManualCheck("U-22", "/etc/syslog.conf 파일 소유자 및 권한 설정", `확인 파일: /etc/rsyslog.conf`, `파일 소유자(root)와 권한을 점검하십시오.`)
}
