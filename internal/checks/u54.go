package checks

import "linux_checklist/internal/model"

func NewU54() model.Check {
	return newManualCheck("U-54", "Apache 상위 디렉터리 접근 금지", `확인 파일: /etc/apache2/apache2.conf`, `<Directory /> 설정에서 AllowOverride/Require 설정을 확인하십시오.`)
}
