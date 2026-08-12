package backup

import (
	"testing"
	"time"
)

func TestChangedNewerTime(t *testing.T) {
	now := time.Now()
	if !Changed(Artifact{Modified: now.Add(time.Second)}, now, 1) {
		t.Fatal("newer artifact missed")
	}
}
