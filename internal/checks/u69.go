package checks

import "linux_checklist/internal/model"

func NewU69() model.Check {
	return newManualCheck("U-69", "expn, vrfy 명령어 제한", `확인 파일: /etc/mail/sendmail.mc`, `PrivacyOptions에 noexpn, novrfy 설정 여부를 확인하십시오.`)
}
