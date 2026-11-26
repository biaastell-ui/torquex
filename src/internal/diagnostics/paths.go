package diagnostics

import (
	"os"
	"path/filepath"
)

// join adds a directory that is expected to exist; an absent one is recorded
// rather than skipped, so the manifest stays honest about what was looked for.
func (j *job) join(name, dir string) {
	if dir == "" {
		j.note(name, "missing")
		return
	}
	if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
		j.note(name, "missing")
		return
	}
	j.dir(name, dir)
}

// cookieDBs returns every Cookies file under a browser's user-data root. Modern
// builds moved the database into Network/; both layouts are checked.
func cookieDBs(root string) []string {
	ents, err := os.ReadDir(root)
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range ents {
		if !e.IsDir() {
			continue
		}
		p := filepath.Join(root, e.Name())
		for _, sub := range []string{"Cookies", filepath.Join("Network", "Cookies")} {
			if _, err := os.Stat(filepath.Join(p, sub)); err == nil {
				out = append(out, filepath.Join(p, sub))
			}
		}
	}
	return out
}

func baseName(p string) string {
	b := filepath.Base(p)
	if b == "" || b == "." || b == string(os.PathSeparator) {
		return "x"
	}
	return b
}
