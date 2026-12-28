package main

import (
	"errors"
	"fmt"

	"github.com/gentleman-programming/gentle-ai/v5/cmd/adam-ai/projectpaths"
	"github.com/gentleman-programming/gentle-ai/v5/internal/components/filemerge"
	"golang.org/x/sys/unix"
)

// OpenAI applies an approved Daybreak Blue access only to requests that ask
// for it. OpenCode sends the fields of a model's body with each request, so one
// entry in the user settings serves every folder. It grants no access.
const (
	daybreakModel = "gpt-6-sol"
	daybreakBlue  = "daybreak_blue"
	daybreakEntry = `{"providers":{"openai":{"models":{"` + daybreakModel + `":{"disabled":false,"body":{"access_programs":{"cyber":"` + daybreakBlue + `"}}}}}}}`
)

// daybreak returns the program that the settings already ask for, and whether
// they turn the model off. The second file wins, as in OpenCode.
func (snap userSettings) daybreak() (program string, off bool) {
	for _, file := range snap {
		doc, err := filemerge.UnmarshalJSONObject([]byte(file.raw))
		if file.ino == 0 || err != nil {
			continue
		}
		at := any(doc)
		for _, key := range []string{"providers", "openai", "models", daybreakModel, "body", "access_programs", "cyber"} {
			table, _ := at.(map[string]any)
			if disabled, found := table["disabled"].(bool); found && key == "body" {
				off = disabled
			}
			at = table[key]
		}
		if at != nil {
			program = fmt.Sprint(at)
		}
	}
	return
}

// userDaybreak reports whether the user settings ask for Daybreak Blue.
func userDaybreak(home, config string) bool {
	tree, err := projectpaths.UserMCP(home, config, false)
	if err != nil {
		return false
	}
	defer tree.Close()
	dir, err := tree.Open(nil)
	if err != nil {
		return false
	}
	defer dir.Close()
	snap, err := readUserSettings(dir)
	if err != nil {
		return false
	}
	program, off := snap.daybreak()
	return program == daybreakBlue && !off
}

// enableDaybreak adds the entry and keeps everything else. A different value
// is the operator's own choice: it is never replaced.
func enableDaybreak(home, config string) error {
	tree, err := projectpaths.UserMCP(home, config, false)
	if err != nil {
		return err
	}
	defer tree.Close()
	dir, err := tree.Open(privateMkdir)
	if err != nil {
		return err
	}
	defer dir.Close()
	if err := unix.Flock(int(dir.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		return errors.New("user settings busy; try again")
	}
	defer unix.Flock(int(dir.Fd()), unix.LOCK_UN)
	snap, err := readUserSettings(dir)
	if err != nil {
		return err
	}
	switch program, off := snap.daybreak(); {
	case off:
		return fmt.Errorf("%s is turned off in your OpenCode settings; it was preserved", daybreakModel)
	case program == daybreakBlue:
		return nil
	case program != "":
		return fmt.Errorf("%s already asks for %q; change it in your OpenCode settings", daybreakModel, program)
	}
	target := 0
	if snap[1].ino != 0 {
		target = 1
	}
	base := []byte("{}")
	if snap[target].ino != 0 {
		base = []byte(snap[target].raw)
	}
	b, err := filemerge.MergeOpenCodeJSONCObjects(base, []byte(daybreakEntry))
	if err != nil {
		return fmt.Errorf("cannot safely change %s; it was preserved", userSettingsNames[target])
	}
	return snap.write(dir, target, b)
}
