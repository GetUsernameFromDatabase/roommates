package pages

import (
	"context"
	"encoding/json"

	"roommates/internal/locales"
	"roommates/internal/utils"

	"github.com/a-h/templ"
)

// emojiScript loads emoji.js once per page, the panel it needs is the same one
var emojiScript = templ.NewOnceHandle()

// emojiLang is the picker's data language, the data has Estonian and English names only
func emojiLang(ctx context.Context) string {
	if utils.GetLocaleString(ctx) == "et" {
		return "et"
	}
	return "en"
}

// emojiI18n is the picker's text as JSON, in the keys emoji-picker-element expects,
// {skinTone} is its own placeholder
func emojiI18n(ctx context.Context) string {
	t := func(k locales.LK) string { return utils.T(ctx, k) }
	b, err := json.Marshal(map[string]any{
		"categoriesLabel":         t(locales.LK_EmojiCategoriesLabel),
		"emojiUnsupportedMessage": t(locales.LK_EmojiEmojiUnsupported),
		"favoritesLabel":          t(locales.LK_EmojiFavoritesLabel),
		"loadingMessage":          t(locales.LK_EmojiLoading),
		"networkErrorMessage":     t(locales.LK_EmojiNetworkError),
		"regionLabel":             t(locales.LK_EmojiRegionLabel),
		"searchDescription":       t(locales.LK_EmojiSearchDescription),
		"searchLabel":             t(locales.LK_EmojiSearchLabel),
		"searchResultsLabel":      t(locales.LK_EmojiSearchResultsLabel),
		"skinToneDescription":     t(locales.LK_EmojiSkinToneDescription),
		"skinToneLabel":           t(locales.LK_EmojiSkinToneLabel),
		"skinTonesLabel":          t(locales.LK_EmojiSkinTonesLabel),
		"skinTones": []string{
			t(locales.LK_EmojiToneDefault),
			t(locales.LK_EmojiToneLight),
			t(locales.LK_EmojiToneMediumLight),
			t(locales.LK_EmojiToneMedium),
			t(locales.LK_EmojiToneMediumDark),
			t(locales.LK_EmojiToneDark),
		},
		"categories": map[string]string{
			"custom":          t(locales.LK_EmojiCategoryCustom),
			"smileys-emotion": t(locales.LK_EmojiCategorySmileys),
			"people-body":     t(locales.LK_EmojiCategoryPeople),
			"animals-nature":  t(locales.LK_EmojiCategoryAnimals),
			"food-drink":      t(locales.LK_EmojiCategoryFood),
			"travel-places":   t(locales.LK_EmojiCategoryTravel),
			"activities":      t(locales.LK_EmojiCategoryActivities),
			"objects":         t(locales.LK_EmojiCategoryObjects),
			"symbols":         t(locales.LK_EmojiCategorySymbols),
			"flags":           t(locales.LK_EmojiCategoryFlags),
		},
	})
	if err != nil {
		return "{}"
	}
	return string(b)
}
