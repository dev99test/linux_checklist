# MSIP 2013 Unix/Linux 취약점 점검 도구 (U-01 ~ U-73)

Ubuntu 22.04 LTS 기준으로 MSIP 2013 체크리스트(U-01 ~ U-73)를 점검하는 Go 기반 CLI입니다.

## 사용 방법

```bash
# 빌드
go build -o msip-audit ./cmd/msip-audit

# 기본 실행 (dry-run, 결과 파일 생성)
./msip-audit

# 결과 경로 지정
./msip-audit --jsonl out/report.jsonl --csv out/report.csv

# 실제 조치 적용
sudo ./msip-audit --apply
```

## 출력

- JSONL: 각 점검 결과를 한 줄 JSON으로 기록
- CSV: code/title/status/evidence/recommendation 컬럼 제공
- 요약: PASS/FAIL/MANUAL/NA 카운트

## 자동 점검 항목

다음 항목은 Ubuntu 22.04 기준으로 자동 판정 로직이 구현되어 있습니다.

- U-01, U-02, U-03, U-05, U-06, U-07, U-08, U-09, U-15, U-18, U-19, U-20, U-23

## 자동 조치 제공 항목

다음 항목은 `--apply` 옵션 사용 시 조치를 적용합니다. 옵션이 없으면 변경 계획만 출력합니다.

- U-01: sshd_config PermitRootLogin
- U-15: TMOUT 설정
- U-18/U-19/U-20/U-23: 파일 권한 및 소유자 수정

## 참고

- root 권한이 없는 경우 점검 결과는 MANUAL로 처리됩니다.
- 외부 네트워크는 사용하지 않습니다.
