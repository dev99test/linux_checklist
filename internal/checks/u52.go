package checks

import "linux_checklist/internal/model"

func NewU52() model.Check {
	return newManualCheck("U-52", "Apache 디렉터리 리스팅 제거", `확인 파일: /etc/apache2/apache2.conf`, `Options Indexes 비활성화 여부를 확인하십시오.`)
}
