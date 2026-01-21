package checks

import "linux_checklist/internal/audit"

func NewU47() audit.Check {
	return newManualCheck("U-47", "Sendmail 버전 점검", `확인 명령: sendmail -d0.1 < /dev/null`, `최신 보안 패치가 적용된 버전인지 확인하십시오.`)
}
