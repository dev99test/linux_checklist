package checks

import "linux_checklist/internal/audit"

func NewU37() audit.Check {
	return newManualCheck("U-37", "Anonymous FTP 비활성화", `확인 파일: /etc/vsftpd.conf`, `anonymous_enable=NO 설정 여부를 확인하십시오.`)
}
