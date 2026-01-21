package audit

type FixResult struct {
	Applied bool
	Message string
	Err     error
}

func NoFix(message string) FixResult {
	return FixResult{Applied: false, Message: message}
}

func AppliedFix(message string) FixResult {
	return FixResult{Applied: true, Message: message}
}
