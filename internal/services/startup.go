package services

import (
	"context"
	"log"
)

// Startup called on app start
func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx

	err := a.repo.InitMigrations(ctx)
	if err != nil {
		log.Fatalf("repo.InitMigrations: %v", err)
	}
}
