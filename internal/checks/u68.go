package checks

import "linux_checklist/internal/model"

func NewU68() model.Check {
	return newManualCheck("U-68", "로그온 시 경고 메시지 제공", `확인 파일: /etc/issue /etc/issue.net /etc/motd`, `로그온 경고 메시지 설정 여부를 확인하십시오.`)
}
