package library

import (
	"slices"
	"strings"
)

// Kept from upstream's rtk.go (the RTK module itself is removed in this
// fork): instructions handling still has to tell what rtk wrote in a
// user's file apart from the user's own text.

// rtkRef is the line rtk adds to an instructions file to pull its own in:
// @RTK.md, or @ and RTK.md's whole path.
func rtkRef(line string) bool {
	t := strings.TrimSpace(line)
	return strings.HasPrefix(t, "@") && (t == "@RTK.md" || strings.HasSuffix(t, "/RTK.md") || strings.HasSuffix(t, `\RTK.md`))
}

// The marks around the instructions rtk writes straight into a file, where
// it has no RTK.md to point at (Copilot CLI's copilot-instructions.md).
const (
	rtkBlockOpen  = "<!-- rtk-instructions"
	rtkBlockClose = "<!-- /rtk-instructions -->"
)

// rtkApart splits an instructions file's own text into the user's and what
// rtk wrote in it: its @RTK.md line and its marked block. Those belong to
// that agent's file. Moved into the shared text they went to every agent,
// and rtk could no longer find or remove them (AXmake110 on X). A block
// with no end is left as the user's: where it stops can't be told.
func rtkApart(text string) (mine, rtk string) {
	lines := strings.Split(text, "\n")
	var keep, theirs []string
	for i := 0; i < len(lines); i++ {
		end := -1
		switch {
		case rtkRef(lines[i]):
			end = i
		case strings.HasPrefix(strings.TrimSpace(lines[i]), rtkBlockOpen):
			if n := slices.IndexFunc(lines[i:], func(l string) bool { return strings.Contains(l, rtkBlockClose) }); n >= 0 {
				end = i + n
			}
		}
		if end < 0 {
			keep = append(keep, lines[i])
			continue
		}
		if len(theirs) > 0 {
			theirs = append(theirs, "")
		}
		theirs = append(theirs, lines[i:end+1]...)
		i = end
		// the blank lines round it were one gap: one is left
		for n := len(keep); n > 0 && strings.TrimSpace(keep[n-1]) == "" && i+1 < len(lines) && strings.TrimSpace(lines[i+1]) == ""; {
			i++
		}
	}
	return strings.TrimSpace(strings.Join(keep, "\n")), strings.Join(theirs, "\n")
}
