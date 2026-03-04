package handlers

import (
	"sync"

	agentsdk "github.com/cyberFlowTech/zapry-agents-sdk-go"
)

var (
	autoRuntimeMu sync.RWMutex
	autoRuntime   *agentsdk.AutoConversationRuntime
)

// SetAutoConversationRuntime sets SDK-managed auto conversation runtime.
func SetAutoConversationRuntime(rt *agentsdk.AutoConversationRuntime) {
	autoRuntimeMu.Lock()
	autoRuntime = rt
	autoRuntimeMu.Unlock()
}

func getAutoConversationRuntime() *agentsdk.AutoConversationRuntime {
	autoRuntimeMu.RLock()
	defer autoRuntimeMu.RUnlock()
	return autoRuntime
}
