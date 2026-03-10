package authen

import "context"

// OAuthIdentity 表示经过 OAuth2 校验后的用户身份。
type OAuthIdentity struct {
	Sub       string
	UID       string
	OpenID    string
	FirstName string
	PhotoURL  string
	ExpiresAt int64
}

// LoginAutoInput 描述恢复业务会话时所需的设备上下文。
type LoginAutoInput struct {
	UserID           string
	UUID             string
	API              string
	Version          string
	Platform         string
	IP               string
	ResetSessionID   bool
	DeviceType       string
	DeviceName       string
	DeviceCustomName string
}

// LoginAutoResult 表示鉴权服务返回的业务会话信息。
type LoginAutoResult struct {
	SessionID string
}

// Client 抽象 zapry-authen 能力，当前仅定义本项目所需最小接口。
type Client interface {
	OAuth2Check(ctx context.Context, accessToken string) (*OAuthIdentity, error)
	LoginAuto(ctx context.Context, input LoginAutoInput) (*LoginAutoResult, error)
}

