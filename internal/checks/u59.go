package checks

import "linux_checklist/internal/audit"

func NewU59() audit.Check {
	return newManualCheck("U-59", "Apache 웹 서비스 경로 설정", `확인 파일: /etc/apache2/sites-available/*`, `DocumentRoot 설정을 확인하십시오.`)
}
