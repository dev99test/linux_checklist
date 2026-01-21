package checks

import "linux_checklist/internal/model"

func NewU71() model.Check {
	return newManualCheck("U-71", "최신 보안패치 및 벤더 권고사항 적용", `확인 명령: apt update && apt list --upgradable`, `최신 패치를 적용하고 벤더 권고사항을 점검하십시오.`)
}
