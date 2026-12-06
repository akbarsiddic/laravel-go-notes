package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/notes"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)
	route.Get("/greeting", welcome.Greeting)

	route.Get("/notes", notes.Index)
	route.Post("/notes", notes.Store)
	route.Patch("/notes/{note}", notes.Update)
	route.Patch("/toggle-notes/{note}", notes.ToggleDone)
	route.Delete("/notes/{note}", notes.Delete)

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
