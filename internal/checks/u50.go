package checks

import "linux_checklist/internal/model"

func NewU50() model.Check {
	return newManualCheck("U-50", "DNS 보안 버전 패치", `확인 명령: named -v`, `보안 패치 적용 여부를 확인하십시오.`)
}
