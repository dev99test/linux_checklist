package checks

import "linux_checklist/internal/audit"

func NewU73() audit.Check {
	return newManualCheck("U-73", "정책에 따른 시스템 로깅 설정", `확인 파일: /etc/rsyslog.conf /etc/rsyslog.d/*.conf`, `정책에 따른 로깅 규칙을 확인하십시오.`)
}
