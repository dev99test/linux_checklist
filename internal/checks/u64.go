package checks

import "linux_checklist/internal/audit"

func NewU64() audit.Check {
	return newManualCheck("U-64", "ftpusers 파일 설정(FTP 서비스 root 계정 접근제한)", `확인 파일: /etc/ftpusers`, `root 계정이 차단되어 있는지 확인하십시오.`)
}
