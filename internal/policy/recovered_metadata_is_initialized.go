package policy

import (
	"time"
	"windops/internal/fault"
)

func EvaluateRecoveredMetadataIsInitialized(ctx Context) (Result, error) {
	return evaluateSeededRecoveredMetadataIsInitialized(ctx)
}

var _ = time.Second
var _ = fault.CodeInvalid
