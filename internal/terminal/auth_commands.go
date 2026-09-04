package terminal

import (
	"context"
)

func (app *App) showAuthInfo() {
	if app.auth == nil {
		app.addSystemMessage("auth: not configured")
		return
	}

	_, ok := app.auth.APIKey()
	if ok {
		app.addSystemMessage("auth: API key configured")
	} else {
		app.addSystemMessage("auth: no API key configured (set DELTA_API_KEY env or assistant.api_key in config)")
	}
}

func (app *App) reloadRuntime(_ context.Context) error {
	app.addSystemMessage("reloaded")
	return nil
}
