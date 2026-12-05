package handlers

import (
	"errors"
	"mime/multipart"
	"net/http"
	"unicode/utf8"

	g "roommates/internal/config"
	"roommates/internal/locales"
	"roommates/internal/routes"
	"roommates/internal/services"
	"roommates/internal/utils"
	"roommates/web/pages"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgtype"
)

func noteFromForm(ctx *gin.Context) services.NoteInput {
	return services.NoteInput{
		Title:   ctx.PostForm("title"),
		BodyMD:  ctx.PostForm("body"),
		Private: ctx.PostForm("private") == "1",
	}
}

// withNoteImages limits the request body and calls save with the form's "image" files,
// [g.ErrorFileTooLarge] when the body is over the limit
func withNoteImages(ctx *gin.Context, save func(images []services.Upload) error) error {
	ctx.Request.Body = http.MaxBytesReader(ctx.Writer, ctx.Request.Body, services.MaxNoteUploadBody)
	form, err := ctx.MultipartForm()
	var tooLarge *http.MaxBytesError
	switch {
	case errors.As(err, &tooLarge):
		return g.ErrorFileTooLarge
	case errors.Is(err, http.ErrNotMultipart):
		// a form without files
		form = &multipart.Form{}
	case err != nil:
		return g.ErrorInvalidInput
	}
	var images []services.Upload
	for _, header := range form.File["image"] {
		f, err := header.Open()
		if err != nil {
			return err
		}
		//nolint:errcheck // read only
		defer f.Close()
		images = append(images, services.Upload{Name: header.Filename, Body: f, Size: header.Size})
	}
	return save(images)
}

// noteSaveError is the status and message of the editor after a failed save,
// ok is false for other errors
func noteSaveError(ctx *gin.Context, err error) (status int, message string, ok bool) {
	c := ctx.Request.Context()
	switch {
	case errors.Is(err, g.ErrorFileTooLarge):
		message := utils.T(c, locales.LK_NotesImagesTooLarge, services.MaxFileSize>>20)
		return http.StatusRequestEntityTooLarge, message, true
	case errors.Is(err, g.ErrorNotImage):
		return http.StatusUnprocessableEntity, utils.T(c, locales.LK_NotesImagesNotImage), true
	case errors.Is(err, g.ErrorTooManyFiles):
		message := utils.T(c, locales.LK_NotesImagesTooMany, services.MaxNoteImages)
		return http.StatusUnprocessableEntity, message, true
	case errors.Is(err, g.ErrorInvalidInput):
		return http.StatusUnprocessableEntity, noteLengthMessage(ctx), true
	}
	return 0, "", false
}

// pageError shows the not found page for [g.ErrorNotFound], the error page with 403 for
// [g.ErrorForbidden], otherwise the internal error page
func pageError(ctx *gin.Context, err error) {
	if errors.Is(err, g.ErrorNotFound) {
		swapMainOnError(ctx)
		RenderTemplStatus(ctx, http.StatusNotFound, pages.NotFound())
		return
	}
	if errors.Is(err, g.ErrorForbidden) {
		swapMainOnError(ctx)
		RenderTemplStatus(ctx, http.StatusForbidden, pages.Error())
		return
	}
	InternalError(ctx, err)
}

func noteLengthMessage(ctx *gin.Context) string {
	return utils.T(
		ctx.Request.Context(),
		locales.LK_NotesLength,
		services.MaxNoteTitleLength,
		services.MaxNoteBodyLength,
	)
}

func (h *DefaultHandler) PageNotes(ctx *gin.Context) {
	actor := membershipFromContext(ctx)
	q := ctx.Query("q")
	notes, err := h.service.ListNotes(ctx, actor, q)
	if err != nil {
		InternalError(ctx, err)
		return
	}
	RenderTempl(ctx, pages.HouseholdNotes(actor, notes, q))
}

func (h *DefaultHandler) PageNewNote(ctx *gin.Context) {
	RenderTempl(
		ctx,
		pages.NoteEditor(
			membershipFromContext(ctx),
			pages.NoteForm{
				NoteID:       pgtype.UUID{},
				Input:        services.NoteInput{},
				IsAuthor:     true,
				ErrorMessage: "",
			},
		),
	)
}

// CreateNote opens the new note
func (h *DefaultHandler) CreateNote(ctx *gin.Context) {
	actor := membershipFromContext(ctx)
	var noteID pgtype.UUID
	err := withNoteImages(ctx, func(images []services.Upload) error {
		var err error
		noteID, err = h.service.CreateNote(ctx, actor, noteFromForm(ctx), images)
		return err
	})
	if err == nil {
		Redirect(ctx, routes.URL(routes.Note, actor.HouseholdID, noteID))
		return
	}
	status, message, ok := noteSaveError(ctx, err)
	if !ok {
		InternalError(ctx, err)
		return
	}
	RenderTemplStatus(ctx, status, pages.NoteEditor(
		actor,
		pages.NoteForm{
			NoteID:       pgtype.UUID{},
			Input:        noteFromForm(ctx),
			IsAuthor:     true,
			ErrorMessage: message,
		},
	))
}

// RenderNoteBody is the editor's formatted view of the markdown typed in its markdown view
func (h *DefaultHandler) RenderNoteBody(ctx *gin.Context) {
	body := ctx.PostForm("body")
	if utf8.RuneCountInString(body) > services.MaxNoteBodyLength {
		ctx.Status(http.StatusUnprocessableEntity)
		return
	}
	RenderTempl(ctx, pages.NoteBody(body))
}

// loadNote gets the :noteID note, or shows the error page and returns false
func (h *DefaultHandler) loadNote(ctx *gin.Context) (services.Note, bool) {
	noteID, err := utils.ParseUUID(ctx.Param(routes.ParamNoteID))
	if err != nil {
		RenderTemplStatus(ctx, http.StatusNotFound, pages.NotFound())
		return services.Note{}, false
	}
	n, err := h.service.GetNote(ctx, membershipFromContext(ctx), noteID)
	if err != nil {
		pageError(ctx, err)
		return n, false
	}
	return n, true
}

func (h *DefaultHandler) PageNote(ctx *gin.Context) {
	if n, ok := h.loadNote(ctx); ok {
		h.renderNote(ctx, http.StatusOK, n, "")
	}
}

// renderNote shows the note with its files, errorMessage is the outcome of an upload
func (h *DefaultHandler) renderNote(
	ctx *gin.Context,
	status int,
	n services.Note,
	errorMessage string,
) {
	actor := membershipFromContext(ctx)
	files, err := h.service.AttachedFiles(
		ctx,
		actor,
		services.FileTarget{
			NoteID:         n.ID,
			ListID:         pgtype.UUID{},
			ShoppingItemID: pgtype.UUID{},
			ExpenseID:      pgtype.UUID{},
			MessageID:      pgtype.UUID{},
			EventID:        pgtype.UUID{},
		},
	)
	if err != nil {
		InternalError(ctx, err)
		return
	}
	RenderTemplStatus(ctx, status, pages.NotePage(actor, n, files, errorMessage))
}

func (h *DefaultHandler) PageEditNote(ctx *gin.Context) {
	n, ok := h.loadNote(ctx)
	if !ok {
		return
	}
	actor := membershipFromContext(ctx)
	RenderTempl(ctx, pages.NoteEditor(actor, pages.NoteForm{
		NoteID: n.ID,
		Input: services.NoteInput{
			Title:   n.Title,
			BodyMD:  n.BodyMd,
			Private: n.Visibility == g.NoteVisibilityPrivate,
		},
		IsAuthor:     n.AuthorID == actor.UserID,
		ErrorMessage: "",
	}))
}

// UpdateNote overwrites the note with the form, last write wins
func (h *DefaultHandler) UpdateNote(ctx *gin.Context) {
	noteID, err := utils.ParseUUID(ctx.Param(routes.ParamNoteID))
	if err != nil {
		RenderTemplStatus(ctx, http.StatusNotFound, pages.NotFound())
		return
	}
	actor := membershipFromContext(ctx)
	err = withNoteImages(ctx, func(images []services.Upload) error {
		return h.service.UpdateNote(ctx, actor, noteID, noteFromForm(ctx), images)
	})
	if err == nil {
		Redirect(ctx, routes.URL(routes.Note, actor.HouseholdID, noteID))
		return
	}
	status, message, ok := noteSaveError(ctx, err)
	if !ok {
		pageError(ctx, err)
		return
	}
	// loaded only here, to know whether to show the private switch
	n, ok := h.loadNote(ctx)
	if !ok {
		return
	}
	RenderTemplStatus(ctx, status, pages.NoteEditor(actor, pages.NoteForm{
		NoteID:       n.ID,
		Input:        noteFromForm(ctx),
		IsAuthor:     n.AuthorID == actor.UserID,
		ErrorMessage: message,
	}))
}

// noteAction runs an action on the :noteID note and goes to next with done ([stay] or [Redirect])
func (h *DefaultHandler) noteAction(
	ctx *gin.Context,
	done func(*gin.Context, string),
	next func(householdID, noteID pgtype.UUID) string,
	action func(actor services.Membership, noteID pgtype.UUID) error,
) {
	noteID, err := utils.ParseUUID(ctx.Param(routes.ParamNoteID))
	if err != nil {
		RenderTemplStatus(ctx, http.StatusNotFound, pages.NotFound())
		return
	}
	actor := membershipFromContext(ctx)
	if err := action(actor, noteID); err != nil {
		pageError(ctx, err)
		return
	}
	done(ctx, next(actor.HouseholdID, noteID))
}

// SetNotePinned takes the wanted state, not a toggle, so a stale page cannot undo others
func (h *DefaultHandler) SetNotePinned(ctx *gin.Context) {
	h.noteAction(
		ctx,
		stay,
		func(householdID, noteID pgtype.UUID) string { return routes.URL(routes.Note, householdID, noteID) },
		func(actor services.Membership, noteID pgtype.UUID) error {
			return h.service.SetNotePinned(ctx, actor, noteID, ctx.PostForm("pinned") == "1")
		},
	)
}

func (h *DefaultHandler) DeleteNote(ctx *gin.Context) {
	h.noteAction(
		ctx,
		Redirect,
		func(householdID, _ pgtype.UUID) string { return routes.URL(routes.Notes, householdID) },
		func(actor services.Membership, noteID pgtype.UUID) error {
			return h.service.DeleteNote(ctx, actor, noteID)
		},
	)
}
