package state

import (
	"sync"
	"time"
)

var heartbeats = map[string]time.Time{}
var heartbeatsMutex sync.Mutex

func SetHeartbeat(zuulId string) {
	heartbeatsMutex.Lock()
	defer heartbeatsMutex.Unlock()
	heartbeats[zuulId] = time.Now()
}

func GetHeartbeat(zuulId string) (time.Time, bool) {
	heartbeatsMutex.Lock()
	defer heartbeatsMutex.Unlock()
	last, ok := heartbeats[zuulId]
	return last, ok
}