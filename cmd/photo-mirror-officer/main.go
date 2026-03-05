package main

import (
	"os"

	"history-mirror-officer-go/internal/app"
)

func main() {
	if os.Getenv("AGENT_PROFILE_DIR") == "" {
		_ = os.Setenv("AGENT_PROFILE_DIR", "agents/photo-mirror-officer")
	}
	if os.Getenv("AGENT_PROFILE_NAME") == "" {
		_ = os.Setenv("AGENT_PROFILE_NAME", "photo-mirror-officer-agent")
	}
	app.Bootstrap()
}

