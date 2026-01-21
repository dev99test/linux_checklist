package checks

import "linux_checklist/internal/audit"

func NewU60() audit.Check {
	return newManualCheck("U-60", "ssh 원격접속 허용", `확인 파일: /etc/ssh/sshd_config`, `AllowUsers/AllowGroups/DenyUsers 설정을 확인하십시오.`)
}
