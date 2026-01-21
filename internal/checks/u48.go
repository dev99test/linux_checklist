package checks

import "linux_checklist/internal/model"

func NewU48() model.Check {
	return newManualCheck("U-48", "스팸 메일 릴레이 제한", `확인 파일: /etc/mail/sendmail.mc`, `릴레이 제한 설정이 적용되어 있는지 확인하십시오.`)
}
