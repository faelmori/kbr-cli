package domain

type App struct {
	ID   uint
	Name string
}

type AppRepository interface {
	Create(app *App) error
}
