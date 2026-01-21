package checks

import "linux_checklist/internal/audit"

func NewU16() audit.Check {
	return newManualCheck("U-16", "root 홈, 패스 디렉터리 권한 및 패스 설정", `확인 명령: echo $PATH; ls -ld /root`, `PATH에 '.' 포함 여부와 /root 권한을 확인하십시오.`)
}
