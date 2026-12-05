package handlers

import (
	"errors"
	"mime/multipart"
	"net/http"
	"net/url"

	g "roommates/internal/config"
	"roommates/internal/locales"
	"roommates/internal/routes"
	"roommates/internal/services"
	"roommates/internal/utils"
	"roommates/web/pages"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgtype"
)

// PageChat shows the newest messages, or with ?before=<[services.Cursor]> the ones older than it,
// ?reply=<message id> answers that message
func (h *DefaultHandler) PageChat(ctx *gin.Context) {
	before, errBefore := services.ParseCursor(ctx.Query("before"))
	replyTo, errReply := optionalUUID(ctx.Query("reply"))
	if errBefore != nil || errReply != nil {
		RenderTemplStatus(ctx, http.StatusNotFound, pages.NotFound())
		return
	}
	// ?search= narrows the messages (not q, the file picker has it)
	h.renderChat(ctx, http.StatusOK, before, ctx.Query("search"), replyTo, "", "")
}

// optionalUUID is a zero UUID for an empty s
func optionalUUID(s string) (pgtype.UUID, error) {
	if s == "" {
		return pgtype.UUID{}, nil
	}
	return utils.ParseUUID(s)
}

// chatView is the older page and search of the chat page an htmx request came from, so an action on
// a message keeps the reader where they were; anything else is the newest messages
func chatView(ctx *gin.Context, actor services.Membership) (services.Cursor, string) {
	u, err := url.Parse(ctx.GetHeader(g.HHK_HXCurrentURL.String()))
	if err != nil || u.Path != routes.URL(routes.Chat, actor.HouseholdID) {
		return services.Cursor{}, ""
	}
	// a bad cursor parses as the zero one, the newest messages
	before, _ := services.ParseCursor(u.Query().Get("before"))
	return before, u.Query().Get("search")
}

// renderChatView renders the chat the htmx request came from, see [chatView]
func (h *DefaultHandler) renderChatView(ctx *gin.Context, status int, actor services.Membership) {
	before, search := chatView(ctx, actor)
	h.renderChat(ctx, status, before, search, pgtype.UUID{}, "", "")
}

// renderChat shows the composer answering replyTo, a message that is gone is no longer answered
func (h *DefaultHandler) renderChat(
	ctx *gin.Context,
	status int,
	before services.Cursor,
	search string,
	replyTo pgtype.UUID,
	draft, errorMessage string,
) {
	actor := membershipFromContext(ctx)
	c, err := h.service.SearchChat(ctx, actor, before, search)
	if err != nil {
		swapMainOnError(ctx)
		InternalError(ctx, err)
		return
	}
	var reply *services.ReplyPreview
	if replyTo.Valid {
		p, err := h.service.GetReplyPreview(ctx, actor, replyTo)
		switch {
		case err == nil:
			reply = &p
		case !errors.Is(err, g.ErrorNotFound):
			swapMainOnError(ctx)
			InternalError(ctx, err)
			return
		}
	}
	RenderTemplStatus(
		ctx,
		status,
		pages.ChatPage(actor, c, before.At.Valid, search, reply, draft, errorMessage),
	)
}

// PostMessage sends the "body" field with the optional "file",
// htmx requests get the chat itself so the composer is cleared without a reload
func (h *DefaultHandler) PostMessage(ctx *gin.Context) {
	actor := membershipFromContext(ctx)
	ctx.Request.Body = http.MaxBytesReader(ctx.Writer, ctx.Request.Body, services.MaxUploadBody)
	replyTo, err := optionalUUID(ctx.PostForm("reply_to"))
	if err == nil {
		err = h.postMessage(ctx, actor, replyTo)
	} else {
		err = g.ErrorInvalidInput
	}
	body, c := ctx.PostForm("body"), ctx.Request.Context()
	switch {
	case err == nil && IsRequestHTMX(ctx):
		// a ?reply= left in the address bar would answer the same message again after a reload
		ctx.Header(g.HHK_HXReplaceURL.String(), routes.URL(routes.Chat, actor.HouseholdID))
		h.renderChat(ctx, http.StatusOK, services.Cursor{}, "", pgtype.UUID{}, "", "")
	case err == nil:
		Redirect(ctx, routes.URL(routes.Chat, actor.HouseholdID))
	// a failed send keeps the reader where they were, like the address bar does
	case errors.Is(err, g.ErrorFileTooLarge):
		before, search := chatView(ctx, actor)
		h.renderChat(ctx, http.StatusRequestEntityTooLarge, before, search, replyTo, body,
			utils.T(c, locales.LK_ChatFilesTooLarge, services.MaxFileSize>>20))
	case errors.Is(err, g.ErrorNotFound):
		// the answered message is gone, the draft comes back without its banner and is sent
		// as a plain message
		before, search := chatView(ctx, actor)
		h.renderChat(ctx, http.StatusUnprocessableEntity, before, search, pgtype.UUID{}, body, "")
	case errors.Is(err, g.ErrorInvalidInput):
		before, search := chatView(ctx, actor)
		h.renderChat(ctx, http.StatusUnprocessableEntity, before, search, replyTo, body,
			utils.T(c, locales.LK_ChatLength, services.MaxMessageFiles, services.MaxMessageLength))
	default:
		swapMainOnError(ctx)
		InternalError(ctx, err)
	}
}

func (h *DefaultHandler) postMessage(
	ctx *gin.Context,
	actor services.Membership,
	replyTo pgtype.UUID,
) error {
	form, err := ctx.MultipartForm()
	var tooLarge *http.MaxBytesError
	switch {
	case errors.As(err, &tooLarge):
		return g.ErrorFileTooLarge
	case errors.Is(err, http.ErrNotMultipart):
		// a form without files, the composer always sends multipart
		form = &multipart.Form{}
	case err != nil:
		return g.ErrorInvalidInput
	}
	var refs []pgtype.UUID
	for _, v := range ctx.PostFormArray("file_ref") {
		id, err := utils.ParseUUID(v)
		if err != nil {
			return g.ErrorInvalidInput
		}
		refs = append(refs, id)
	}
	var files []services.Upload
	for _, header := range form.File["file"] {
		f, err := header.Open()
		if err != nil {
			return err
		}
		//nolint:errcheck // read only
		defer f.Close()
		files = append(files, services.Upload{Name: header.Filename, Body: f, Size: header.Size})
	}
	return h.service.PostMessage(ctx, actor, ctx.PostForm("body"), replyTo, files, refs)
}

// ChatFilePicks lists the existing files a message can refer to, ?q= narrows them down
func (h *DefaultHandler) ChatFilePicks(ctx *gin.Context) {
	actor := membershipFromContext(ctx)
	files, err := h.service.ListReferableFiles(ctx, actor, ctx.Query("q"))
	if err != nil {
		InternalError(ctx, err)
		return
	}
	RenderTempl(ctx, pages.ChatFilePicks(actor, files))
}

func (h *DefaultHandler) DeleteMessage(ctx *gin.Context) {
	messageID, err := utils.ParseUUID(ctx.Param(routes.ParamMessageID))
	if err != nil {
		RenderTemplStatus(ctx, http.StatusNotFound, pages.NotFound())
		return
	}
	actor := membershipFromContext(ctx)
	err = h.service.DeleteMessage(ctx, actor, messageID)
	switch {
	case (err == nil || errors.Is(err, g.ErrorNotFound)) && IsRequestHTMX(ctx):
		// the form swaps only the messages out of it,
		// a message already gone (another tab) is no error
		h.renderChatView(ctx, http.StatusOK, actor)
	case err == nil:
		Redirect(ctx, routes.URL(routes.Chat, actor.HouseholdID))
	case errors.Is(err, g.ErrorNotFound):
		RenderTemplStatus(ctx, http.StatusNotFound, pages.NotFound())
	default:
		InternalError(ctx, err)
	}
}

// ReactMessage toggles the "emoji" field as the actor's reaction, htmx requests get the chat back
func (h *DefaultHandler) ReactMessage(ctx *gin.Context) {
	messageID, err := utils.ParseUUID(ctx.Param(routes.ParamMessageID))
	if err != nil {
		RenderTemplStatus(ctx, http.StatusNotFound, pages.NotFound())
		return
	}
	actor := membershipFromContext(ctx)
	err = h.service.ToggleReaction(ctx, actor, messageID, ctx.PostForm("emoji"))
	switch {
	case (err == nil || errors.Is(err, g.ErrorNotFound)) && IsRequestHTMX(ctx):
		// a message deleted meanwhile (another tab) is no error, the refreshed chat just lacks it
		h.renderChatView(ctx, http.StatusOK, actor)
	case err == nil:
		Redirect(ctx, routes.URL(routes.Chat, actor.HouseholdID))
	case errors.Is(err, g.ErrorNotFound):
		RenderTemplStatus(ctx, http.StatusNotFound, pages.NotFound())
	case errors.Is(err, g.ErrorInvalidInput):
		h.renderChatView(ctx, http.StatusUnprocessableEntity, actor)
	default:
		InternalError(ctx, err)
	}
}

// ChatBadge is the nav's unread count, the membership middleware has just counted it
func (h *DefaultHandler) ChatBadge(ctx *gin.Context) {
	actor := membershipFromContext(ctx)
	RenderTempl(ctx, pages.ChatBadge(actor.HouseholdID, actor.UnreadMessages))
}
