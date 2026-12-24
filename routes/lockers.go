package routes

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/aln730/zuul-control/state"
)

func isOffline(zuulId string) bool {
	last, ok := state.GetHeartbeat(zuulId)

	return !ok || time.Since(last) > time.Minute
}

func LockerStatus(w http.ResponseWriter, r *http.Request) {
	zuulId := r.PathValue("zuulId")

	guess := "online"
	if isOffline(zuulId) {
		guess = "offline"
	}
	var lastHeartbeat int64
	if last, ok := state.GetHeartbeat(zuulId); ok {
		lastHeartbeat = last.UnixMilli()
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"guess":         guess,
		"lastHeartbeat": lastHeartbeat,
	})
}
