package services

import (
	"context"
	"log"
)

// Startup called on app start
func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx

	err := a.repo.Init(ctx)
	if err != nil {
		log.Fatalf("repo.Init: %v", err)
	}
}
