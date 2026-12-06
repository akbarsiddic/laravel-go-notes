package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"app/tests"
)

func TestStoringANoteShowsItOnTheNotesPage(t *testing.T) {
	client := tests.New(t)

	client.Post("/notes", url.Values{"notes": {"Ship it"}}).AssertRedirect("/notes")

	client.Get("/notes").
		AssertOK().
		AssertInertia("Notes").
		AssertProp("notes.0.notes", "Ship it")
}

func TestAStoredNoteStartsUnfinished(t *testing.T) {
	client := tests.New(t)

	client.Post("/notes", url.Values{"notes": {"Ship it"}}).AssertRedirect("/notes")

	client.Get("/notes").AssertProp("notes.0.isDone", false)
}

func TestStoringANoteRequiresText(t *testing.T) {
	client := tests.New(t)

	client.From("/notes").Post("/notes", url.Values{"notes": {""}}).AssertRedirectBackWithErrors("notes")
}

func TestDeletingANoteRemovesItFromThePage(t *testing.T) {
	client := tests.New(t)

	client.Post("/notes", url.Values{"notes": {"Keep me"}}).AssertRedirect("/notes")
	client.Post("/notes", url.Values{"notes": {"Delete me"}}).AssertRedirect("/notes")

	id := client.Get("/notes").Prop[float64]("notes.0.id")

	client.Delete(fmt.Sprintf("/notes/%d", int64(id))).AssertRedirect("/notes")

	client.Get("/notes").AssertOK().AssertProp("notes.0.notes", "Keep me").AssertPropMissing("notes.1")
}

func TestDeletingAMissingNoteReturnsNotFound(t *testing.T) {
	client := tests.New(t)

	client.Delete("/notes/999").AssertNotFound()
}

func TestUpdatingANoteChangesItOnThePage(t *testing.T) {
	client := tests.New(t)

	client.Post("/notes", url.Values{"notes": {"Draft"}}).AssertRedirect("/notes")

	id := int64(client.Get("/notes").Prop[float64]("notes.0.id"))

	client.Patch(fmt.Sprintf("/notes/%d", id), url.Values{"notes": {"Edited"}}).AssertRedirect("/notes")

	client.Get("/notes").AssertOK().AssertProp("notes.0.notes", "Edited")
}

func TestTogglingANoteMarksItDoneAndBack(t *testing.T) {
	client := tests.New(t)

	client.Post("/notes", url.Values{"notes": {"Walk the dog"}}).AssertRedirect("/notes")

	id := int64(client.Get("/notes").Prop[float64]("notes.0.id"))
	path := fmt.Sprintf("/toggle-notes/%d", id)

	client.Patch(path, url.Values{"done": {"true"}}).AssertRedirect("/notes")
	client.Get("/notes").AssertOK().AssertProp("notes.0.isDone", true)

	client.Patch(path, url.Values{"done": {"false"}}).AssertRedirect("/notes")
	client.Get("/notes").AssertOK().AssertProp("notes.0.isDone", false)
}

func TestUpdatingANoteRequiresText(t *testing.T) {
	client := tests.New(t)

	client.Post("/notes", url.Values{"notes": {"Draft"}}).AssertRedirect("/notes")

	id := int64(client.Get("/notes").Prop[float64]("notes.0.id"))

	client.From("/notes").
		Patch(fmt.Sprintf("/notes/%d", id), url.Values{"notes": {""}}).
		AssertRedirectBackWithErrors("notes")
}
