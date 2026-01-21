package checks

import "linux_checklist/internal/model"

func NewU61() model.Check {
	return newManualCheck("U-61", "ftp 서비스 확인", `확인 명령: systemctl status vsftpd`, `FTP 서비스 사용 여부를 확인하십시오.`)
}
