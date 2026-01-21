package checks

import "linux_checklist/internal/audit"

func NewU35() audit.Check {
	return newManualCheck("U-35", "숨겨진 파일 및 디렉터리 검색 및 제거", `확인 명령: find /home -maxdepth 2 -name ".*"`, `불필요한 숨김 파일/디렉터리를 제거하십시오.`)
}
