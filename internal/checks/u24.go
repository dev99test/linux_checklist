package checks

import "linux_checklist/internal/model"

func NewU24() model.Check {
	return newManualCheck("U-24", "SUID, SGID, Sticky bit 설정 파일 점검", `확인 명령: find / -xdev \( -perm -4000 -o -perm -2000 -o -perm -1000 \) -type f`, `불필요한 SUID/SGID/Sticky 파일을 제거하거나 권한을 조정하십시오.`)
}
