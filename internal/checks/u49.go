package checks

import "linux_checklist/internal/model"

func NewU49() model.Check {
	return newManualCheck("U-49", "일반사용자의 Sendmail 실행 방지", `확인 파일: /etc/mail/sendmail.cf`, `권한/옵션으로 실행 제한 여부를 확인하십시오.`)
}
