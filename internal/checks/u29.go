package checks

import "linux_checklist/internal/model"

func NewU29() model.Check {
	return newManualCheck("U-29", "접속 IP 및 포트 제한", `확인 파일: /etc/hosts.allow /etc/hosts.deny /etc/ssh/sshd_config`, `허용 IP/포트 정책을 설정했는지 확인하십시오.`)
}
