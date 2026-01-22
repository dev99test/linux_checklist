package checks

import "linux_checklist/internal/model"

func NewU40() model.Check {
	return newManualCheck("U-40", "DoS 공격에 취약한 서비스 비활성화", `확인 명령: systemctl list-unit-files | grep -E "echo|discard|daytime|chargen"`, `취약 서비스가 비활성화되어 있는지 확인하십시오.`)
}
