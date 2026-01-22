package checks

import "linux_checklist/internal/model"

func NewU33() model.Check {
	return newManualCheck("U-33", "홈디렉터리 소유자 및 권한 설정", `확인 명령: ls -ld /home/*`, `사용자 홈디렉터리 소유자와 권한을 점검하십시오.`)
}
