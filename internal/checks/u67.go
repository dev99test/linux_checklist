package checks

import "linux_checklist/internal/audit"

func NewU67() audit.Check {
	return newManualCheck("U-67", "SNMP 서비스 커뮤니티스트링의 복잡성 설정", `확인 파일: /etc/snmp/snmpd.conf`, `커뮤니티 스트링이 기본값(public/private)인지 확인하십시오.`)
}
