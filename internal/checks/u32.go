package checks

import "linux_checklist/internal/model"

func NewU32() model.Check {
	return newManualCheck("U-32", "UMASK 설정 관리", `확인 파일: /etc/profile /etc/login.defs`, `UMASK 값이 027 또는 022 등 보안 정책에 부합하는지 확인하십시오.`)
}
