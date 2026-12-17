package assistant

import (
	"sync"
	"time"
)

const assistantAutoRouteTTL = 5 * time.Minute

type assistantAutoRouteEntry struct {
	modelID   string
	expiresAt time.Time
}

type assistantAutoRoutingState struct {
	sync.Mutex
	accounts map[string]assistantAutoRouteEntry
}

var openRouterAutoRouting assistantAutoRoutingState

func (state *assistantAutoRoutingState) preferred(account string, models []AssistantModel, now time.Time) string {
	state.Lock()
	defer state.Unlock()
	state.prune(now)
	entry, ok := state.accounts[account]
	if !ok {
		return ""
	}
	for _, model := range models {
		if model.ID == entry.modelID {
			return entry.modelID
		}
	}
	delete(state.accounts, account)
	return ""
}

func (state *assistantAutoRoutingState) remember(account, modelID string, now time.Time) {
	state.Lock()
	defer state.Unlock()
	state.prune(now)
	if state.accounts == nil {
		state.accounts = make(map[string]assistantAutoRouteEntry)
	}
	entry, exists := state.accounts[account]
	if exists && entry.modelID == modelID {
		return
	}
	state.accounts[account] = assistantAutoRouteEntry{modelID: modelID, expiresAt: now.Add(assistantAutoRouteTTL)}
}

func (state *assistantAutoRoutingState) forget(account, modelID string) {
	state.Lock()
	defer state.Unlock()
	if entry, exists := state.accounts[account]; exists && entry.modelID == modelID {
		delete(state.accounts, account)
	}
}

func (state *assistantAutoRoutingState) prune(now time.Time) {
	for account, entry := range state.accounts {
		if !now.Before(entry.expiresAt) {
			delete(state.accounts, account)
		}
	}
}
