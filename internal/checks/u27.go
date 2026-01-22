package checks

import "linux_checklist/internal/model"

func NewU27() model.Check {
	return newManualCheck("U-27", "/dev에 존재하지 않는 device 파일 점검", `확인 명령: find /dev -type f`, `비정상 device 파일 존재 여부를 점검하십시오.`)
}
