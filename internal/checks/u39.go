package checks

import "linux_checklist/internal/model"

func NewU39() model.Check {
	return newManualCheck("U-39", "cron 파일 소유자 및 권한 설정", `확인 파일: /etc/crontab /etc/cron.*`, `cron 관련 파일 소유자(root)와 권한을 점검하십시오.`)
}
