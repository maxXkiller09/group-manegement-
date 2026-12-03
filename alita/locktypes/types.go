// Package locktypes is the canonical allowlist for group lock and restriction keys.
// Keep this list in sync with the filters registered by alita/modules/locks.
package locktypes

import "slices"

var supported = []string{
	"all",
	"anonchannel",
	"audio",
	"bots",
	"comments",
	"contact",
	"document",
	"forward",
	"game",
	"gif",
	"location",
	"media",
	"messages",
	"other",
	"photo",
	"previews",
	"rtl",
	"sticker",
	"url",
	"video",
	"videonote",
	"voice",
}

// All returns a sorted copy so callers cannot mutate the package allowlist.
func All() []string {
	return slices.Clone(supported)
}

// Contains reports whether value is a registered lock or restriction type.
func Contains(value string) bool {
	_, found := slices.BinarySearch(supported, value)
	return found
}
