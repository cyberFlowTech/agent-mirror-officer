package openclaw

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	authenclient "history-mirror-officer-go/internal/integrations/authen"
	oclient "history-mirror-officer-go/internal/integrations/openclaw"
)

// SessionBridge 负责把 OAuth2 身份换成 OpenClaw 业务会话。
type SessionBridge struct {
	authClient authenclient.Client
}

func NewSessionBridge(authClient authenclient.Client) *SessionBridge {
	return &SessionBridge{authClient: authClient}
}

// BridgeInput 描述桥接业务会话时所需的输入。
type BridgeInput struct {
	AccessToken string
	UUID        string
	API         string
	Version     string
	VersionCode string
	Lan         string
	Platform    string
	IP          string
}

// Bridge 从 OAuth2 access token 恢复 OpenClaw 业务会话。
func (b *SessionBridge) Bridge(ctx context.Context, input BridgeInput) (*oclient.SessionContext, error) {
	if b == nil || b.authClient == nil {
		return nil, fmt.Errorf("auth client not configured")
	}

	token := strings.TrimSpace(input.AccessToken)
	if token == "" {
		return nil, fmt.Errorf("access token is required")
	}

	identity, err := b.authClient.OAuth2Check(ctx, token)
	if err != nil {
		return nil, fmt.Errorf("oauth2 check failed: %w", err)
	}
	if identity == nil || strings.TrimSpace(identity.UID) == "" {
		return nil, fmt.Errorf("oauth2 identity missing uid")
	}

	loginResult, err := b.authClient.LoginAuto(ctx, authenclient.LoginAutoInput{
		UserID:         identity.UID,
		UUID:           input.UUID,
		API:            input.API,
		Version:        input.Version,
		Platform:       input.Platform,
		IP:             input.IP,
		ResetSessionID: false,
	})
	if err != nil {
		return nil, fmt.Errorf("login auto failed: %w", err)
	}
	if loginResult == nil || strings.TrimSpace(loginResult.SessionID) == "" {
		return nil, fmt.Errorf("login auto returned empty session")
	}

	uid, err := strconv.ParseInt(identity.UID, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("invalid uid %q: %w", identity.UID, err)
	}

	signTime := CurrentUnix()
	return &oclient.SessionContext{
		UserID:      uid,
		SessID:      loginResult.SessionID,
		UUID:        input.UUID,
		API:         input.API,
		Version:     input.Version,
		VersionCode: input.VersionCode,
		Lan:         input.Lan,
		SignTime:    signTime,
		Sign:        BuildPlaceholderSign(uid, loginResult.SessionID, signTime),
	}, nil
}

