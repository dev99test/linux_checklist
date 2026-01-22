package checks

import "linux_checklist/internal/model"

func NewU46() model.Check {
	return newManualCheck("U-46", "tftp, talk 서비스 비활성화", `확인 파일: /etc/inetd.conf /etc/xinetd.d/tftp`, `해당 서비스 비활성화 여부를 확인하십시오.`)
}
