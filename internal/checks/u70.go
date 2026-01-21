package checks

import "linux_checklist/internal/audit"

func NewU70() audit.Check {
	return newManualCheck("U-70", "Apache 웹서비스 정보 숨김", `확인 파일: /etc/apache2/conf-available/security.conf`, `ServerTokens/ServerSignature 설정을 확인하십시오.`)
}
