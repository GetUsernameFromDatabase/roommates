package services

import (
	"bytes"
	"context"
	"image"
	"image/png"
	"strings"
	"testing"

	g "roommates/internal/config"
	"roommates/internal/routes"

	"github.com/jackc/pgx/v5/pgtype"
)

func TestRewriteImagePlaceholders(t *testing.T) {
	t.Parallel()
	got := rewriteImagePlaceholders(
		"a ![x](attachment:0) ![y](attachment:1) ![z](attachment:7) ![w](https://e.x/a.png)",
		[]string{"/u0", "/u1"},
	)
	want := "a ![x](/u0) ![y](/u1) ![z](attachment:7) ![w](https://e.x/a.png)"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func pngUpload(t *testing.T) Upload {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	return Upload{Name: "pasted.png", Body: bytes.NewReader(buf.Bytes()), Size: int64(buf.Len())}
}

func TestNoteImages(t *testing.T) {
	t.Parallel()
	s := newTestService(t)
	ctx := context.Background()
	ownerM, memberM, _ := newTestHousehold(t, s)
	store := s.store.(*fakeStore)
	onNote := func(id pgtype.UUID) FileTarget {
		return FileTarget{
			NoteID:         id,
			ListID:         pgtype.UUID{},
			ShoppingItemID: pgtype.UUID{},
			ExpenseID:      pgtype.UUID{},
			MessageID:      pgtype.UUID{},
			EventID:        pgtype.UUID{},
		}
	}

	// a file that is not an image stores nothing
	objects := len(store.objects)
	text := Upload{Name: "a.txt", Body: strings.NewReader("hello"), Size: 5}
	_, err := s.CreateNote(
		ctx,
		ownerM,
		NoteInput{Title: "Pics", BodyMD: "![x](attachment:0)", Private: true},
		[]Upload{text},
	)
	wantErr(t, "non-image", err, g.ErrorNotImage)
	if len(store.objects) != objects {
		t.Fatalf("a refused note left %d objects", len(store.objects)-objects)
	}
	// more images than a save can carry
	tooMany := make([]Upload, MaxNoteImages+1)
	for i := range tooMany {
		tooMany[i] = pngUpload(t)
	}
	_, err = s.CreateNote(ctx, ownerM, NoteInput{Title: "Pics", BodyMD: "", Private: true}, tooMany)
	wantErr(t, "too many images", err, g.ErrorTooManyFiles)

	// the placeholder points at the stored file, which hangs on the private note
	id, err := s.CreateNote(
		ctx,
		ownerM,
		NoteInput{Title: "Pics", BodyMD: "a ![x](attachment:0) b", Private: true},
		[]Upload{pngUpload(t)},
	)
	if err != nil {
		t.Fatal(err)
	}
	files, err := s.AttachedFiles(ctx, ownerM, onNote(id))
	if err != nil || len(files) != 1 {
		t.Fatalf("attached %+v, %v", files, err)
	}
	n, err := s.GetNote(ctx, ownerM, id)
	if err != nil ||
		n.BodyMd != "a ![x]("+routes.URL(routes.FileRaw, ownerM.HouseholdID, files[0].ID)+") b" {
		t.Fatalf("body %q, %v", n.BodyMd, err)
	}
	_, err = s.GetFile(ctx, memberM, files[0].ID)
	wantErr(t, "member reads image of private note", err, g.ErrorNotFound)
	// the list's preview has the words, not the image markdown
	listed, err := s.ListNotes(ctx, ownerM, "")
	if err != nil || len(listed) != 1 || strings.Contains(listed[0].Excerpt, "![") ||
		!strings.Contains(listed[0].Excerpt, "a") {
		t.Fatalf("excerpt of %+v, %v", listed, err)
	}

	// an edit adds an image the same way
	if err := s.UpdateNote(
		ctx,
		ownerM,
		id,
		NoteInput{Title: "Pics", BodyMD: "![y](attachment:0)", Private: true},
		[]Upload{pngUpload(t)},
	); err != nil {
		t.Fatal(err)
	}
	if files, err = s.AttachedFiles(ctx, ownerM, onNote(id)); err != nil || len(files) != 2 {
		t.Fatalf("attached after edit %+v, %v", files, err)
	}
	if n, err = s.GetNote(
		ctx,
		ownerM,
		id,
	); err != nil ||
		strings.Contains(n.BodyMd, "attachment:") {
		t.Fatalf("body after edit %q, %v", n.BodyMd, err)
	}
}

func TestNotes(t *testing.T) {
	t.Parallel()
	s := newTestService(t)
	ctx := context.Background()
	ownerM, memberM, strangerM := newTestHousehold(t, s)
	var err error

	_, err = s.CreateNote(ctx, ownerM, NoteInput{Title: "  ", BodyMD: "", Private: false}, nil)
	wantErr(t, "empty title", err, g.ErrorInvalidInput)
	_, err = s.CreateNote(
		ctx,
		ownerM,
		NoteInput{Title: "x", BodyMD: strings.Repeat("x", MaxNoteBodyLength+1), Private: false},
		nil,
	)
	wantErr(t, "long body", err, g.ErrorInvalidInput)

	shared, err := s.CreateNote(
		ctx,
		ownerM,
		NoteInput{Title: " Wifi ", BodyMD: "**pass**\n\n", Private: false},
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	private, err := s.CreateNote(
		ctx,
		ownerM,
		NoteInput{Title: "Diary", BodyMD: "", Private: true},
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}

	// the member sees only the shared note, the stranger nothing
	notes, err := s.ListNotes(ctx, memberM, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(notes) != 1 || notes[0].ID != shared {
		t.Fatalf("member lists %+v", notes)
	}
	// search finds the title or the body in any case, a private note only for its author
	if notes, err = s.ListNotes(
		ctx,
		ownerM,
		"PASS",
	); err != nil || len(notes) != 1 ||
		notes[0].ID != shared {
		t.Fatalf("search body: %+v, %v", notes, err)
	}
	if notes, err = s.ListNotes(
		ctx,
		ownerM,
		"diary",
	); err != nil || len(notes) != 1 ||
		notes[0].ID != private {
		t.Fatalf("search title: %+v, %v", notes, err)
	}
	if notes, err = s.ListNotes(ctx, memberM, "diary"); err != nil || len(notes) != 0 {
		t.Fatalf("member searches private note: %+v, %v", notes, err)
	}
	_, err = s.GetNote(ctx, memberM, private)
	wantErr(t, "member reads private note", err, g.ErrorNotFound)
	wantErr(
		t,
		"member edits private note",
		s.UpdateNote(ctx, memberM, private, NoteInput{Title: "x", BodyMD: "", Private: false}, nil),
		g.ErrorNotFound,
	)
	wantErr(
		t,
		"member pins private note",
		s.SetNotePinned(ctx, memberM, private, true),
		g.ErrorNotFound,
	)
	_, err = s.GetNote(ctx, strangerM, shared)
	wantErr(t, "stranger reads note", err, g.ErrorNotFound)
	wantErr(
		t,
		"stranger edits note",
		s.UpdateNote(
			ctx,
			strangerM,
			shared,
			NoteInput{Title: "x", BodyMD: "", Private: false},
			nil,
		),
		g.ErrorNotFound,
	)
	wantErr(t, "stranger deletes note", s.DeleteNote(ctx, strangerM, shared), g.ErrorNotFound)
	wantErr(t, "member deletes owner's note", s.DeleteNote(ctx, memberM, shared), g.ErrorNotFound)

	// the member edits the shared note, but cannot make it private
	if err := s.UpdateNote(
		ctx,
		memberM,
		shared,
		NoteInput{Title: "Wi-Fi", BodyMD: "new", Private: true},
		nil,
	); err != nil {
		t.Fatal(err)
	}
	n, err := s.GetNote(ctx, ownerM, shared)
	if err != nil {
		t.Fatal(err)
	}
	if n.Title != "Wi-Fi" || n.BodyMd != "new" || n.Visibility != g.NoteVisibilityHousehold {
		t.Fatalf("after member edit %+v", n)
	}

	// pinned notes come first
	if err := s.SetNotePinned(ctx, ownerM, private, true); err != nil {
		t.Fatal(err)
	}
	notes, err = s.ListNotes(ctx, ownerM, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(notes) != 2 || notes[0].ID != private || !notes[0].Pinned {
		t.Fatalf("owner lists %+v", notes)
	}

	if err := s.DeleteNote(ctx, ownerM, shared); err != nil {
		t.Fatal(err)
	}
	_, err = s.GetNote(ctx, ownerM, shared)
	wantErr(t, "deleted note", err, g.ErrorNotFound)
}

func TestOwnerDeletesNotes(t *testing.T) {
	t.Parallel()
	s := newTestService(t)
	ctx := context.Background()
	ownerM, memberM, _ := newTestHousehold(t, s)
	shared, err := s.CreateNote(
		ctx,
		memberM,
		NoteInput{Title: "Rules", BodyMD: "", Private: false},
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	private, err := s.CreateNote(
		ctx,
		memberM,
		NoteInput{Title: "Diary", BodyMD: "", Private: true},
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	wantErr(t, "owner deletes private note", s.DeleteNote(ctx, ownerM, private), g.ErrorNotFound)
	if err := s.DeleteNote(ctx, ownerM, shared); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteNote(ctx, memberM, private); err != nil {
		t.Fatal(err)
	}
}
