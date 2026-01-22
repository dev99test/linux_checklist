package checks

import "linux_checklist/internal/model"

func NewU51() model.Check {
	return newManualCheck("U-51", "DNS Zone Transfer 설정", `확인 파일: /etc/bind/named.conf`, `allow-transfer 제한 설정 여부를 확인하십시오.`)
}
