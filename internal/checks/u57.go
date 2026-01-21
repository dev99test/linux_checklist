package checks

import "linux_checklist/internal/model"

func NewU57() model.Check {
	return newManualCheck("U-57", "Apache 파일 업로드 및 다운로드 제한", `확인 파일: /etc/apache2/sites-available/*`, `LimitRequestBody/Upload 설정을 확인하십시오.`)
}
