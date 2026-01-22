package checks

import "linux_checklist/internal/model"

func NewU66() model.Check {
	return newManualCheck("U-66", "SNMP 서비스 구동 점검", `확인 명령: systemctl status snmpd`, `SNMP 서비스 사용 여부를 확인하십시오.`)
}
