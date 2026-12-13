//go:build !windows

package files_test

import (
	"path/filepath"
	"testing"

	"github.com/forkcloser/xos"

	"github.com/duncanite/go-wemo/fleet"
	"github.com/duncanite/go-wemo/internal/files"
)

// TestSaveMakesWhatIsItsOwnersAlone: the directory made for the plugs'
// files, and each one made on the way to it, is its owner's alone. A mode
// is what says so here, which Windows does not have.
func TestSaveMakesWhatIsItsOwnersAlone(t *testing.T) {
	t.Parallel()

	onTheWay := filepath.Join(t.TempDir(), "made")
	dir := filepath.Join(onTheWay, "for the plugs")

	if err := files.Save(dir, serial, fleet.Settings{MAC: "000C29000001", Name: "Kitchen Lamp"}); err != nil {
		t.Fatal(err)
	}

	for _, path := range []string{onTheWay, dir} {
		info, err := xos.Stat(path)
		if err != nil {
			t.Fatal(err)
		}

		if mode := info.Mode().Perm(); mode != 0o700 {
			t.Errorf("%s is %v, want its owner's alone", path, mode)
		}
	}
}
