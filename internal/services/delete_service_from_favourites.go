package services

func (a *App) DeleteServiceFromFavourites(serviceName string) error {
	return a.repo.DeleteServiceFromFavourites(a.ctx, serviceName)
}
