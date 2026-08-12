package backup

import (
	"time"
)

type Artifact struct {
	Modified time.Time
	Version  uint64
}

func Changed(value Artifact, lastTime time.Time, lastVersion uint64) bool {
	return value.Modified.After(lastTime) || (value.Modified.Equal(lastTime) && value.Version > lastVersion)
}
