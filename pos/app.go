package main

import (
	"context"
	"os"

	"mauzoretail/pkg/names"
)

// App holds the bindings exposed to the Svelte POS UI (window.go.main.App.*).
// Split per concern as it grows: cart.go, scan.go, pay.go, print.go, sync.go —
// never a god file (guide.md §3).
type App struct {
	ctx context.Context
}

// NewApp builds the application binding root.
func NewApp() *App { return &App{} }

func (a *App) startup(ctx context.Context) { a.ctx = ctx }

// APIBaseURL is the API the terminal talks to (MAUZO_API_URL override).
func (a *App) APIBaseURL() string {
	if v := os.Getenv("MAUZO_API_URL"); v != "" {
		return v
	}
	return "http://localhost:8080"
}

// NormalizePhoneKE normalises a Kenyan phone number — proof the exe shares the
// backend's domain rules (backend/pkg/names) rather than re-implementing them.
func (a *App) NormalizePhoneKE(raw string) (string, error) {
	return names.PhoneKE(raw)
}
