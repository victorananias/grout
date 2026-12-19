package ui

import (
	"testing"

	gabaconst "github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/constants"
)

// Start only downloads in multi-select, so its hint must not show in the
// normal list, nor in multi-select before a game is picked.
func TestGameListFooter_StartDownloadsOnlyInMultiSelect(t *testing.T) {
	for _, item := range gameListFooter(listChrome{}) {
		if item.ButtonName != gabaconst.Start {
			continue
		}
		if !item.MultiSelectOnly || !item.IsConfirmButton {
			t.Fatalf("Start hint shows outside multi-select picks: %+v", item)
		}
		return
	}
	t.Fatal("no Start hint in the games list footer")
}
