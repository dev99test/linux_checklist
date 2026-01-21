package checks

import "linux_checklist/internal/audit"

func NewU44() audit.Check {
	return newManualCheck("U-44", "RPC 서비스 확인", `확인 명령: systemctl list-unit-files | grep rpc`, `불필요한 RPC 서비스가 비활성화되어 있는지 확인하십시오.`)
}
