package checks

import "linux_checklist/internal/model"

func NewU28() model.Check {
	return newManualCheck("U-28", "$HOME/.rhosts, hosts.equiv 사용 금지", `확인 명령: find / -xdev -name .rhosts -o -name hosts.equiv`, `해당 파일이 존재하지 않도록 제거하십시오.`)
}
