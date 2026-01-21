package checks

import "linux_checklist/internal/model"

func NewU56() model.Check {
	return newManualCheck("U-56", "Apache 링크 사용 금지", `확인 파일: /etc/apache2/apache2.conf`, `Options FollowSymLinks 설정을 확인하십시오.`)
}
