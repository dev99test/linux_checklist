package checks

import "linux_checklist/internal/model"

func NewU13() model.Check {
	return newManualCheck("U-13", "동일한 UID 금지", `확인 명령: awk -F: '{print $3}' /etc/passwd | sort -n | uniq -d`, `중복 UID가 존재하지 않도록 조정하십시오.`)
}
