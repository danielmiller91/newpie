package davsync

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"

	"github.com/yetone/magpie/internal/edit"
)

var PageMBChoices = []int{32, 128, 512, 1024}

func (c Config) pageMB() int {
	if c.PageMB == 0 {
		return PageMBChoices[0]
	}
	return c.PageMB
}

func SetPageMB(mb int) error {
	if !slices.Contains(PageMBChoices, mb) {
		return fmt.Errorf("a page that syncs may have 32, 128, 512 or 1024 MB, not %d", mb)
	}
	return locked(func() error {
		c, ok := Load()
		if !ok {
			return ErrOff
		}
		if c.pageMB() == mb {
			return nil
		}
		c.PageMB = mb
		if mb == PageMBChoices[0] {
			c.PageMB = 0
		}
		b, err := json.MarshalIndent(c, "", "  ")
		if err != nil {
			return err
		}
		if err := edit.WriteAtomic(path("sync.json"), b); err != nil {
			return err
		}
		return os.Chmod(path("sync.json"), 0o600)
	})
}
