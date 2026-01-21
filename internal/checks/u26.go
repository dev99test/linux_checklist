package checks

import "linux_checklist/internal/audit"

func NewU26() audit.Check {
	return newManualCheck("U-26", "world writable 파일 점검", `확인 명령: find / -xdev -type f -perm -0002`, `불필요한 world writable 파일을 제거하거나 권한을 조정하십시오.`)
}
