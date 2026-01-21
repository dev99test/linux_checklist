package checks

import "linux_checklist/internal/model"

func NewU58() model.Check {
	return newManualCheck("U-58", "Apache 웹 서비스 영역의 분리", `확인 경로: /var/www`, `서비스용 계정/경로 분리 여부를 확인하십시오.`)
}
