package openclaw

import (
	"context"

	oclient "history-mirror-officer-go/internal/integrations/openclaw"
)

// GroupManager 管理 OpenClaw 群/部落相关读写能力。
type GroupManager struct {
	client oclient.Client
}

func NewGroupManager(client oclient.Client) *GroupManager {
	return &GroupManager{client: client}
}

func (m *GroupManager) ListManagedGroups(ctx context.Context, session oclient.SessionContext) ([]oclient.GroupSummary, error) {
	if m == nil || m.client == nil {
		return nil, nil
	}
	return m.client.ListManagedGroups(ctx, session)
}

