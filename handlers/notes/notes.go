package notes

import (
	"app/models"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type StoreNote struct {
	Notes string `json:"notes"`
}

type ToggleNote struct {
	Done bool `json:"done"`
}

func (f *StoreNote) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Notes, rule.Required, rule.Max(100)),
	)
}
func (f *ToggleNote) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Done, rule.Required),
	)
}

func Index(r *web.Request) *web.Response {
	notes, err := model.Query[models.Notes]().OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Notes", inertia.Props{"notes": notes})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreNote]()
	if err != nil {
		return web.Fail(err)
	}

	note := models.Notes{Notes: form.Notes}
	if err := model.Create(r, &note); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/notes")
}

func Update(r *web.Request) *web.Response {
	note, err := model.FromRoute[models.Notes](r, "note")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreNote]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &note, db.Values{
		"notes": form.Notes,
	}); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/notes")
}

func Delete(r *web.Request) *web.Response {
	note, err := model.FromRoute[models.Notes](r, "note")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &note); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/notes")
}

func ToggleDone(r *web.Request) *web.Response {
	note, err := model.FromRoute[models.Notes](r, "note")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[ToggleNote]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &note, db.Values{
		"done": form.Done,
	}); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/notes")
}
