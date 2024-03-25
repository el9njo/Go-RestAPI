package status

import (
	"assignment-2/internal/handler"
	"assignment-2/internal/model"
	"time"
)

var uptimeStart time.Time

func StartupTime() {
	uptimeStart = time.Now()
}

func GetupTime() time.Duration {
	return time.Since(uptimeStart)
}

func setResult(result *model.StatusResponse) {
	result.Uptime = GetupTime().String()
	result.Version = handler.VERSION
}
