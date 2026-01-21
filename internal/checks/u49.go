package checks

import "linux_checklist/internal/audit"

func NewU49() audit.Check {
	return newManualCheck("U-49", "일반사용자의 Sendmail 실행 방지", `확인 파일: /etc/mail/sendmail.cf`, `권한/옵션으로 실행 제한 여부를 확인하십시오.`)
}
