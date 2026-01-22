package checks

import "linux_checklist/internal/model"

func NewU62() model.Check {
	return newManualCheck("U-62", "ftp 계정 shell 제한", `확인 파일: /etc/passwd /etc/shells`, `FTP 계정에 제한된 셸이 적용되어 있는지 확인하십시오.`)
}
