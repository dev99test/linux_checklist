package checks

import "linux_checklist/internal/model"

func NewU55() model.Check {
	return newManualCheck("U-55", "Apache 불필요한 파일 제거", `확인 경로: /var/www/html /etc/apache2`, `불필요한 샘플/문서 파일을 제거하십시오.`)
}
