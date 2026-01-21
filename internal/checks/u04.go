package checks

import "linux_checklist/internal/audit"

func NewU04() audit.Check {
	return newManualCheck("U-04", "패스워드 파일 보호", `확인 파일: /etc/passwd, /etc/shadow`, `위 파일의 소유자와 권한, 불필요한 계정 노출 여부를 점검하십시오.`)
}
