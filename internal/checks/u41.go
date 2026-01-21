package checks

import "linux_checklist/internal/audit"

func NewU41() audit.Check {
	return newManualCheck("U-41", "NFS 서비스 비활성화", `확인 명령: systemctl is-enabled nfs-server`, `NFS 서비스가 비활성화되어 있는지 확인하십시오.`)
}
