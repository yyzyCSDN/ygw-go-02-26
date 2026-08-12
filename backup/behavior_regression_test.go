package backup

import (
	"testing"
	"time"
)

func TestRegressionBehavior(t *testing.T) {
	now := time.Unix(100, 0)
	if !Changed(Artifact{Modified: now, Version: 2}, now, 1) {
		t.Fatal("same-time newer version missed")
	}
}
