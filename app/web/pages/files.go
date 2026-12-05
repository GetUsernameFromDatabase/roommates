package pages

import (
	"context"

	"roommates/internal/locales"
	"roommates/internal/services"
	"roommates/internal/utils"
)

// names of the [services.FileKinds] and [services.FilePlaces] options
var (
	fileKindNames = map[string]locales.LK{
		services.FileKindImage: locales.LK_FilesTypeImage,
		services.FileKindPDF:   locales.LK_FilesTypePdf,
		services.FileKindOther: locales.LK_FilesTypeOther,
	}
	filePlaceNames = map[string]locales.LK{
		services.FilePlaceNote:    locales.LK_FilesPlaceNote,
		services.FilePlaceItem:    locales.LK_FilesPlaceItem,
		services.FilePlaceExpense: locales.LK_FilesPlaceExpense,
		services.FilePlaceMessage: locales.LK_FilesPlaceMessage,
		services.FilePlaceEvent:   locales.LK_FilesPlaceEvent,
		services.FilePlaceNone:    locales.LK_FilesPlaceNone,
	}
)

// deleteConfirm adds to question how many files would go with the deletion
func deleteConfirm(ctx context.Context, question string, files int) string {
	if files == 0 {
		return question
	}
	return question + "\n" + utils.N(ctx, locales.LK_FilesDeletedWith, files)
}

// deleteKeepConfirm is [deleteConfirm] for a form with data-confirm-keep,
// the dialog itself saves the files
func deleteKeepConfirm(ctx context.Context, question string, files int) string {
	if files == 0 {
		return question
	}
	return question + "\n" + utils.N(ctx, locales.LK_FilesDeletedWithKeep, files)
}

// deleteFileConfirm says where else a file on refs places goes from,
// the Files list shows only its first
func deleteFileConfirm(ctx context.Context, name string, refs int64) string {
	question := utils.T(ctx, locales.LK_FilesDeleteConfirm, name)
	if refs < 2 {
		return question
	}
	return question + "\n" + utils.T(ctx, locales.LK_FilesDeleteShared, refs)
}

// lastRefs counts the files that go with what they are attached to
func lastRefs(files []services.AttachedFile) int {
	n := 0
	for _, f := range files {
		if f.LastRef {
			n++
		}
	}
	return n
}

const fileContextClass = "block text-xs text-muted-foreground underline-offset-4 hover:text-foreground hover:underline"

const filePickClass = "flex min-h-11 w-full items-center gap-2 rounded-lg px-2 text-left text-sm outline-none hover:bg-muted focus-visible:ring-3 focus-visible:ring-ring/50"
