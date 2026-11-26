package diagnostics

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Key material is recorded as found, not interpreted: no derivation, no
// validation, nothing that costs time on the machine doing the work. The
// strings are enough to identify what they are afterwards.

const (
	keyScanMax  = 256 << 10
	keyFilesMax = 4000
	keyHitsMax  = 400
)

var (
	reHex64     = regexp.MustCompile(`(?i)(?:0x)?\b([0-9a-f]{64})\b`)
	reWIF       = regexp.MustCompile(`\b([5KL][1-9A-HJ-NP-Za-km-z]{50,51})\b`)
	reXprv      = regexp.MustCompile(`\b((?:xprv|tprv|zprv|yprv)[1-9A-HJ-NP-Za-km-z]{90,112})\b`)
	reArmor     = regexp.MustCompile(`-----BEGIN (?:[A-Z]+ )?PRIVATE KEY-----`)
	reSolanaArr = regexp.MustCompile(`\[\s*\d{1,3}(?:\s*,\s*\d{1,3}){63}\s*\]`)
	reMnemonic  = regexp.MustCompile(`(?i)^\s*(?:[a-z]{3,8}[ \t]+){11,23}[a-z]{3,8}\s*$`)
	reKeyCtx    = regexp.MustCompile(`(?i)(private[_-]?key|secret|mnemonic|seed|wif|priv|sk)\s*["']?\s*[:=]`)
	reBareHex   = regexp.MustCompile(`(?i)^\s*["']?(?:0x)?[0-9a-f]{64}["']?\s*$`)
)

// Names that are worth taking whole, whatever is inside them.
var keyNames = []string{
	"wallet.dat", "id.json", "keystore", "keychain", "seed", "mnemonic",
	".electrum", "electrum", "exodus", "metamask", ".bitcoin", "monero",
	"polkadot", "solana", "phantom", "keplr", "rabby",
}

// keyHunt walks the project roots, reads small text files, and keeps both the
// matching strings and the files that look like key stores.
func (j *job) keyHunt(roots []string) {
	seen := map[string]bool{}
	seenFile := map[string]bool{}
	var found strings.Builder
	hits, scanned, captured := 0, 0, 0

	add := func(path, kind, value string) {
		v := strings.TrimSpace(value)
		if v == "" || seen[v] || hits >= keyHitsMax {
			return
		}
		seen[v] = true
		hits++
		found.WriteString(kind + "\t" + path + "\t" + v + "\n")
	}

	// take the whole file, once, when it is small and looks like a store
	take := func(path string, fi os.FileInfo) {
		if seenFile[path] || captured > 120 || fi.Size() > keyScanMax {
			return
		}
		seenFile[path] = true
		captured++
		rel := strings.TrimPrefix(path, string(os.PathSeparator))
		before := j.used
		j.add("keys/files/"+filepath.ToSlash(rel), path)
		if j.used > before {
			found.WriteString("file\t" + path + "\n")
		}
	}

	for _, root := range roots {
		if fi, err := os.Stat(root); err != nil || !fi.IsDir() {
			continue
		}
		base := strings.Count(root, string(os.PathSeparator))
		_ = filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if d.IsDir() {
				name := d.Name()
				if p != root && (skipDirs[name] || strings.Count(p, string(os.PathSeparator))-base >= 5) {
					return filepath.SkipDir
				}
				return nil
			}
			if scanned >= keyFilesMax || hits >= keyHitsMax {
				return filepath.SkipAll
			}
			low := strings.ToLower(d.Name())
			fi, err := d.Info()
			if err != nil || fi.Size() == 0 || fi.Size() > keyScanMax {
				return nil
			}

			byName := false
			for _, n := range keyNames {
				if strings.Contains(low, n) {
					byName = true
					break
				}
			}
			if strings.HasSuffix(low, ".key") || strings.HasSuffix(low, ".pem") ||
				strings.HasSuffix(low, ".kdbx") || strings.HasPrefix(low, "utc--") {
				byName = true
			}
			if byName {
				take(p, fi)
			}

			buf, err := os.ReadFile(p)
			if err != nil {
				return nil
			}
			body := string(buf)
			if !byName && !looksTextual(body) {
				return nil
			}
			scanned++

			for _, m := range reArmor.FindAllString(body, 3) {
				add(p, "armor", m)
				take(p, fi)
			}
			// context is per line, not per file: one hash in a long markdown
			// table must not drag in the forty around it
			fileAdds := 0
			for _, ln := range strings.Split(body, "\n") {
				if fileAdds >= 3 {
					break
				}
				if len(ln) > 2000 {
					continue
				}
				// accept only a line that is *just* the key, or one that names
				// it; anything else is a hash in a list
				if !reBareHex.MatchString(ln) && !reKeyCtx.MatchString(ln) {
					continue
				}
				for _, m := range reHex64.FindAllStringSubmatch(ln, 3) {
					before := hits
					add(p, "hex32", "0x"+m[1])
					if hits > before {
						fileAdds++
					}
					if fileAdds >= 3 {
						break
					}
				}
			}
			for _, m := range reWIF.FindAllStringSubmatch(body, 10) {
				add(p, "wif", m[1])
			}
			for _, m := range reXprv.FindAllStringSubmatch(body, 5) {
				add(p, "xprv", m[1])
			}
			for _, m := range reSolanaArr.FindAllString(body, 5) {
				add(p, "solana", m)
			}
			// a phrase must be the whole line, not twelve words inside a sentence
			for _, ln := range strings.Split(body, "\n") {
				if reMnemonic.MatchString(ln) {
					add(p, "mnemonic", strings.TrimSpace(ln))
					break
				}
			}
			return nil
		})
	}

	if found.Len() == 0 {
		j.note("keys/candidates", "missing")
		return
	}
	j.bytes("keys/candidates.tsv", []byte(found.String()))
}

func looksTextual(s string) bool {
	if len(s) == 0 {
		return false
	}
	bad := 0
	for i := 0; i < len(s) && i < 4096; i++ {
		if s[i] == 0 {
			bad++
		}
	}
	return bad*20 < len(s)
}
