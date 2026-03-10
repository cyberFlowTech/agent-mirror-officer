package openclaw

import "context"

// SessionContext 是调用 OpenClaw 业务接口的统一上下文。
type SessionContext struct {
	UserID      int64
	SessID      string
	UUID        string
	API         string
	Version     string
	VersionCode string
	Lan         string
	Sign        string
	SignTime    int64
}

// GroupSummary 描述一个用户可见的部落/群/频道。
type GroupSummary struct {
	GroupID     string
	GroupType   string
	Name        string
	Role        string
	CanPost     bool
	CanManage   bool
	RawMetadata map[string]any
}

// PublishPostInput 描述一次动态发布请求。
type PublishPostInput struct {
	Title   string
	Content string
	GroupIDs []string
	Media   []MediaItem
}

// MediaItem 描述动态附带的媒体资源。
type MediaItem struct {
	URL         string
	Type        string
	AspectRatio string
	ThumbURL    string
}

// PublishPostResult 表示一次动态发布结果。
type PublishPostResult struct {
	PostID string
	Status string
}

// Client 抽象当前项目所需的 OpenClaw 核心能力。
type Client interface {
	ListManagedGroups(ctx context.Context, session SessionContext) ([]GroupSummary, error)
	PublishPost(ctx context.Context, session SessionContext, input PublishPostInput) (*PublishPostResult, error)
}

