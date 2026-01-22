package checks

import "linux_checklist/internal/model"

func NewU38() model.Check {
	return newManualCheck("U-38", "r 계열 서비스 비활성화", `확인 파일: /etc/inetd.conf /etc/xinetd.conf`, `rlogin/rsh/rexec 서비스 비활성화 여부를 확인하십시오.`)
}
