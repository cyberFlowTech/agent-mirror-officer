package openclaw

import (
	"context"

	oclient "history-mirror-officer-go/internal/integrations/openclaw"
)

// DynamicManager 管理动态发布相关能力。
type DynamicManager struct {
	client oclient.Client
}

func NewDynamicManager(client oclient.Client) *DynamicManager {
	return &DynamicManager{client: client}
}

func (m *DynamicManager) PublishPost(ctx context.Context, session oclient.SessionContext, input oclient.PublishPostInput) (*oclient.PublishPostResult, error) {
	if m == nil || m.client == nil {
		return nil, nil
	}
	return m.client.PublishPost(ctx, session, input)
}

