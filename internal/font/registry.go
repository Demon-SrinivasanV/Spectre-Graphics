package font

import (
	"errors"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"

	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/assets"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/col"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/grid"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/pack"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/raster"
)

var (
	pakOnce sync.Once
	pak     *pack.Pack
	pakErr  error
)

// Archive opens the bundled archive.
func Archive() (*pack.Pack, error) {
	pakOnce.Do(func() { pak, pakErr = pack.Open(assets.Pak) })
	return pak, pakErr
}

var (
	listOnce sync.Once
	list     []*Info
	byID     map[string]*Info
)

// Decode builds a font from its archived form.
func Decode(k Kind, b []byte) (Font, error) {
	switch k {
	case FIG:
		return asFont(parseFIG(b))
	case TDF:
		r, err := unpackTDF(b)
		if err != nil {
			return nil, err
		}
		return newTDF(r), nil
	case Pixel:
		m, err := unpackBitmap(b)
		if err != nil {
			return nil, err
		}
		return newPixel(m), nil
	case Stroke:
		s, err := unpackStrokes(b)
		if err != nil {
			return nil, err
		}
		return newStroke(s), nil
	case Outline:
		return asFont(parseTTF(b, 0))
	}
	return nil, errors.New("unknown font kind")
}

func asFont[T Font](f T, err error) (Font, error) {
	if err != nil {
		return nil, err
	}
	return f, nil
}

func load() {
	byID = map[string]*Info{}
	p, err := Archive()
	if err == nil {
		for i := range p.Entries {
			e := &p.Entries[i]
			if e.NS != 'f' {
				continue
			}
			n := &Info{ID: e.ID, Name: e.Name, Kind: Kind(e.Kind), Height: int(e.Height), Flags: Flag(e.Flags), Source: e.Meta}
			n.open = func() (Font, error) {
				b, err := p.Read(e)
				if err != nil {
					return nil, err
				}
				f, err := Decode(Kind(e.Kind), b)
				if err != nil {
					return nil, fmt.Errorf("font %s: %w", n.ID, err)
				}
				*f.Info() = *n
				return f, nil
			}
			list = append(list, n)
		}
	}
	list = append(list, &Info{ID: "unifont", Name: "GNU Unifont", Kind: Pixel, Height: 16, Source: "unifont",
		Flags: HasUpper | HasLower | RealCase | HasDigit | HasPunct | HasAccent | IsMono | IsRetro,
		open:  func() (Font, error) { return unifont(), nil }})
	for _, d := range UserDirs() {
		fs, _ := os.ReadDir(d)
		for _, e := range fs {
			path := filepath.Join(d, e.Name())
			if !IsFile(path) {
				continue
			}
			n := &Info{ID: Slug(strings.TrimSuffix(e.Name(), filepath.Ext(e.Name()))), Name: e.Name(), Source: "your fonts", Path: path}
			if fs, err := LoadFile(path); err == nil {
				i := *fs[0].Info()
				n.Kind, n.Height, n.Flags = i.Kind, i.Height, i.Flags
				n.open = func() (Font, error) { fs[0].Info().ID = n.ID; return fs[0], nil }
				list = append(list, n)
			}
		}
	}
	for _, n := range list {
		if _, dup := byID[n.ID]; !dup || n.Path != "" {
			byID[n.ID] = n
		}
	}
}

// UserDirs lists folders scanned for the user's own fonts.
func UserDirs() []string {
	d := filepath.SplitList(os.Getenv("SPECTRE_FONTS"))
	if p := SettingsFile(); p != "" {
		d = append(d, filepath.Join(filepath.Dir(p), "fonts"))
	}
	return d
}

// SettingsFile is the file with the user's settings, or nothing on a system that has no
// place for it. The user's own fonts are next to it.
func SettingsFile() string {
	if p := os.Getenv("SPECTRE_CONFIG"); p != "" {
		return p
	}
	d := os.Getenv("XDG_CONFIG_HOME")
	if d == "" || runtime.GOOS == "windows" {
		var err error
		if d, err = os.UserConfigDir(); err != nil {
			return ""
		}
	}
	return filepath.Join(d, "spectre", "config")
}

// All lists every font, bundled ones first.
func All() []*Info {
	listOnce.Do(load)
	return list
}

// Slug turns a font name into its identifier: lowercase words joined by dashes.
func Slug(s string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(s) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			if dash && b.Len() > 0 {
				b.WriteByte('-')
			}
			dash = false
			b.WriteRune(r)
		} else if r != '\'' {
			dash = true
		}
	}
	return b.String()
}

// Find locates a font by id ("ansi-shadow"), by kind and id ("tdf:bleach"), by
// loose name ("ANSI Shadow"), or by file path.
func Find(q string) (*Info, error) {
	All()
	if n, ok := byID[q]; ok {
		return n, nil
	}
	if IsFile(q) || strings.ContainsAny(q, "/\\") {
		path, idx := q, 0
		if i := strings.LastIndexByte(q, '#'); i > 0 { // file.tdf#3 picks the third font
			fmt.Sscan(q[i+1:], &idx)
			path = q[:i]
			idx--
		}
		fs, err := LoadFile(path)
		if err != nil {
			return nil, err
		}
		f := fs[max(0, min(idx, len(fs)-1))]
		i := *f.Info()
		i.open = func() (Font, error) { return f, nil }
		return &i, nil
	}
	kind := ""
	s := q
	if i := strings.IndexByte(q, ':'); i > 0 {
		kind, s = strings.ToLower(q[:i]), q[i+1:]
	}
	id := Slug(s)
	flat := strings.ReplaceAll(id, "-", "") // nobody remembers where the dashes go
	var pre []*Info
	for _, n := range list {
		if kind != "" && n.Kind.String() != kind {
			continue
		}
		if n.ID == id || Slug(n.Name) == id {
			return n, nil
		}
		if id != "" && (strings.HasPrefix(n.ID, id) || strings.HasPrefix(strings.ReplaceAll(n.ID, "-", ""), flat)) {
			pre = append(pre, n)
		}
	}
	if len(pre) > 0 {
		// The shortest name is meant most likely; the thousands of TheDraw
		// fonts come after all others.
		cost := func(n *Info) int { return len(n.ID) + map[bool]int{true: 100}[n.Kind == TDF] }
		sort.SliceStable(pre, func(i, j int) bool { return cost(pre[i]) < cost(pre[j]) })
		return pre[0], nil
	}
	if p := findSystem(q); p != nil {
		return p, nil
	}
	ids := make([]string, 0, len(list))
	for _, n := range list {
		ids = append(ids, n.ID)
	}
	if m := col.Suggest(id, ids); m != "" {
		return nil, fmt.Errorf("no font called %q (did you mean %q?)", q, m)
	}
	return nil, fmt.Errorf("no font called %q; run \"spectre fonts\" to browse them", q)
}

// Open loads a font listed by All or Find.
func (i *Info) Open() (Font, error) {
	if i.open == nil {
		return nil, errors.New("font cannot be opened")
	}
	return i.open()
}

// Notes returns what the makers of a font wrote into its file: names, dates,
// thanks and terms of use. Many fonts have none.
func Notes(f Font) string {
	s := ""
	switch f := f.(type) {
	case *fig:
		s = f.note
	case *ttf:
		s = f.note()
	}
	var o []string
	for _, l := range strings.Split(s, "\n") {
		if l = strings.TrimRight(grid.Clean(strings.ReplaceAll(l, "\t", "    ")), " "); l != "" || len(o) > 0 && o[len(o)-1] != "" {
			o = append(o, l)
		}
	}
	return strings.TrimRight(strings.Join(o, "\n"), "\n")
}

// Search filters fonts. Every word must match the id, name, source or a tag;
// a leading "-" excludes, and "tag:3d" matches tags only.
func Search(words []string) []*Info {
	var out []*Info
next:
	for _, n := range All() {
		tags := n.Tags()
		for _, w := range words {
			w = strings.ToLower(w)
			not := strings.HasPrefix(w, "-") && len(w) > 1
			w = strings.TrimPrefix(w, "-")
			only := strings.HasPrefix(w, "tag:")
			w = strings.TrimSuffix(strings.TrimPrefix(w, "tag:"), ":")
			hit := false
			for _, t := range tags {
				hit = hit || t == w
			}
			if !only {
				hit = hit || strings.Contains(n.ID, w) || strings.Contains(strings.ToLower(n.Name), w) || strings.Contains(strings.ToLower(n.Source), w)
			}
			if hit == not {
				continue next
			}
		}
		out = append(out, n)
	}
	return out
}

// RandomPick returns one of the favourites.
func RandomPick(r *rand.Rand) *Info {
	p := Search([]string{"tag:pick"})
	if len(p) == 0 {
		p = All()
	}
	return p[r.Intn(len(p))]
}

// IsFile reports whether a name ends like that of a font file.
func IsFile(p string) bool {
	if i := strings.LastIndexByte(p, '#'); i > 0 {
		p = p[:i]
	}
	p = strings.TrimSuffix(strings.ToLower(p), ".gz")
	switch filepath.Ext(p) {
	case ".flf", ".tlf", ".tdf", ".bdf", ".psf", ".psfu", ".hex", ".jhf", ".svg", ".ttf", ".otf", ".ttc", ".otc":
		return true
	}
	return false
}

// LoadFile opens a font file of any supported format. Files that bundle several
// fonts return them all.
func LoadFile(path string) ([]Font, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	fs, err := Parse(b, path)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	for i, f := range fs {
		n := f.Info()
		if n.Name == "" {
			n.Name = strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
		}
		n.ID, n.Path, n.index, n.Source = Slug(n.Name), path, i, "file"
		if n.Flags == 0 {
			n.Flags = Analyse(f)
		}
	}
	return fs, nil
}

// Parse recognises a font by its contents, using the file name only for the
// formats that have no signature.
func Parse(b []byte, name string) ([]Font, error) {
	one := func(f Font, err error) ([]Font, error) {
		if err != nil {
			return nil, err
		}
		return []Font{f}, nil
	}
	ext := filepath.Ext(strings.TrimSuffix(strings.ToLower(name), ".gz"))
	b = gunzip(b)
	switch {
	case len(b) > 4 && (string(b[:4]) == "flf2" || string(b[:4]) == "tlf2" || string(b[:2]) == "PK"), ext == ".flf", ext == ".tlf":
		return one(asFont(parseFIG(b)))
	case strings.HasPrefix(string(b[:min(20, len(b))]), tdfMagic):
		rs, err := ParseTDF(b)
		if err != nil {
			return nil, err
		}
		var out []Font
		for _, r := range rs {
			out = append(out, newTDF(r))
		}
		return out, nil
	case strings.HasPrefix(string(b[:min(9, len(b))]), "STARTFONT"):
		m, err := ParseBDF(b)
		if err != nil {
			return nil, err
		}
		return one(newPixel(m), nil)
	case ext == ".hex":
		m, err := ParseHex(b)
		if err != nil {
			return nil, err
		}
		return one(newPixel(m), nil)
	case ext == ".jhf":
		s, err := ParseJHF(b)
		if err != nil {
			return nil, err
		}
		return one(newStroke(s), nil)
	case ext == ".svg":
		s, err := ParseSVGFont(b)
		if err != nil {
			return nil, err
		}
		return one(newStroke(s), nil)
	case ext == ".psf" || ext == ".psfu":
		m, err := ParsePSF(b)
		if err != nil {
			return nil, err
		}
		return one(newPixel(m), nil)
	}
	_, n := sfntOffset(b, 0)
	var out []Font
	for i := 0; i < max(1, min(n, 64)); i++ {
		f, err := parseTTF(b, i)
		if err != nil {
			if len(out) > 0 {
				break
			}
			return nil, err
		}
		out = append(out, f)
	}
	return out, nil
}

// ---- fonts installed on this computer ---------------------------------------

var sysOnce sync.Once
var sysList []*Info

func systemDirs() []string {
	h, _ := os.UserHomeDir()
	switch runtime.GOOS {
	case "darwin":
		return []string{"/System/Library/Fonts", "/Library/Fonts", filepath.Join(h, "Library/Fonts")}
	case "windows":
		w := os.Getenv("WINDIR")
		if w == "" {
			w = `C:\Windows`
		}
		return []string{filepath.Join(w, "Fonts"), filepath.Join(os.Getenv("LOCALAPPDATA"), `Microsoft\Windows\Fonts`)}
	}
	return []string{"/usr/share/fonts", "/usr/local/share/fonts", "/usr/X11R6/lib/X11/fonts", "/usr/local/lib/X11/fonts",
		"/run/current-system/sw/share/X11/fonts", "/system/fonts", filepath.Join(h, ".local/share/fonts"), filepath.Join(h, ".fonts")}
}

// System lists the TrueType and OpenType fonts installed on this computer.
func System() []*Info {
	sysOnce.Do(func() {
		seen := map[string]bool{}
		for _, d := range systemDirs() {
			if p, err := filepath.EvalSymlinks(d); err == nil { // it does not walk through a link
				d = p
			}
			filepath.WalkDir(d, func(p string, e os.DirEntry, err error) error {
				if err != nil || e.IsDir() {
					return nil
				}
				switch strings.ToLower(filepath.Ext(p)) {
				case ".ttf", ".otf", ".ttc", ".otc":
				default:
					return nil
				}
				for i, n := range peekNames(p) {
					id := Slug(n)
					if n == "" || strings.HasPrefix(n, ".") || seen[id] {
						continue
					}
					seen[id] = true
					p, i := p, i
					inf := &Info{ID: id, Name: n, Kind: Outline, Source: "installed", Path: p, index: i}
					inf.open = func() (Font, error) {
						b, err := os.ReadFile(p)
						if err != nil {
							return nil, err
						}
						f, err := parseTTF(b, i)
						if err != nil {
							return nil, fmt.Errorf("%s: %w", n, err)
						}
						inf.Height, inf.Flags = f.info.Height, Analyse(f)
						f.info = *inf
						return f, nil
					}
					sysList = append(sysList, inf)
				}
				return nil
			})
		}
		sort.Slice(sysList, func(i, j int) bool { return sysList[i].Name < sysList[j].Name })
	})
	return sysList
}

// peekNames reads just the name tables of a font file, not its outlines.
func peekNames(path string) []string {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	read := func(off, n int) buf {
		if n <= 0 || n > 1<<20 {
			return nil
		}
		b := make([]byte, n)
		k, _ := f.ReadAt(b, int64(off))
		return b[:k]
	}
	h := read(0, 12+4*64)
	count := 1
	if len(h) > 12 && string(h[:4]) == "ttcf" {
		count = min(h.u32(8), 64)
	}
	var out []string
	for i := 0; i < count; i++ {
		off, _ := sfntOffset(h, i)
		d := read(off, 12+16*64)
		name := ""
		for t := 0; t < min(d.u16(4), 64); t++ {
			if e := d.sub(12+16*t, 16); e != nil && string(e[:4]) == "name" {
				name = sfntName(read(e.u32(8), e.u32(12)))
			}
		}
		out = append(out, name)
	}
	return out
}

func findSystem(q string) *Info {
	id := Slug(strings.TrimPrefix(q, "system:"))
	if id == "" {
		return nil
	}
	var pre *Info
	for _, n := range System() {
		if n.ID == id {
			return n
		}
		if strings.HasPrefix(n.ID, id) && (pre == nil || len(n.ID) < len(pre.ID)) {
			pre = n
		}
	}
	return pre
}

// ---- bitmap lookups shared by scaling, exports and fallback -------------------

var (
	uniOnce  sync.Once
	uni      *pixel
	uniPage  map[rune]map[rune]BitGlyph
	uniMu    sync.Mutex
	baseOnce sync.Once
	baseBM   *Bitmap
)

// unifont covers nearly all of Unicode; pages of 4096 characters load on demand.
func unifont() *pixel {
	uniOnce.Do(func() {
		uniPage = map[rune]map[rune]BitGlyph{}
		uni = &pixel{bm: &Bitmap{H: 16, Asc: 14, G: map[rune]BitGlyph{}}, info: Info{ID: "unifont", Name: "GNU Unifont", Kind: Pixel, Height: 16}}
		index := map[string]*pack.Entry{}
		p, err := Archive()
		if err == nil {
			for i := range p.Entries {
				if e := &p.Entries[i]; e.NS == 'g' {
					index[e.ID] = e
				}
			}
		}
		uni.page = func(r rune) (BitGlyph, bool) {
			uniMu.Lock()
			defer uniMu.Unlock()
			k := r >> 12
			pg, ok := uniPage[k]
			if !ok {
				pg = map[rune]BitGlyph{}
				if e := index[fmt.Sprintf("%x", k)]; e != nil {
					if b, err := p.Read(e); err == nil {
						if m, err := unpackBitmap(b); err == nil {
							pg = m.G
						}
					}
				}
				uniPage[k] = pg
			}
			g, ok := pg[r]
			return g, ok
		}
		if i := byID["unifont"]; i != nil {
			uni.info = *i
		}
	})
	return uni
}

// Bits returns the 8×16 picture of a character, or 16×16 for wide ones, with
// the leftmost pixel in the top bit.
func Bits(r rune) (b [16]uint16, wide bool) {
	baseOnce.Do(func() {
		if p, err := Archive(); err == nil {
			for i := range p.Entries {
				if e := &p.Entries[i]; e.NS == 'f' && e.ID == "spleen-8x16" {
					if d, err := p.Read(e); err == nil {
						baseBM, _ = unpackBitmap(d)
					}
				}
			}
		}
		if baseBM == nil {
			baseBM = &Bitmap{G: map[rune]BitGlyph{}}
		}
	})
	g, ok := baseBM.G[r]
	if !ok || r > 0x17f {
		if g, ok = unifont().glyph(r); !ok {
			return b, false
		}
	}
	for y := 0; y < g.H; y++ {
		if yy := y + g.Y; yy >= 0 && yy < 16 {
			for x := 0; x < g.W; x++ {
				if g.on(x, y) && x+g.X >= 0 && x+g.X < 16 {
					b[yy] |= 1 << (15 - x - g.X)
				}
			}
		}
	}
	return b, g.Adv > 8
}

var shapeOnce sync.Once
var shapes [95][32]uint8

func init() {
	raster.Shapes = func() *[95][32]uint8 {
		shapeOnce.Do(func() {
			for i := range shapes {
				b, _ := Bits(rune(32 + i))
				for y := 0; y < 8; y++ {
					for x := 0; x < 4; x++ {
						n := 0
						for q := 0; q < 4; q++ {
							n += int(b[y*2+q/2] >> (15 - x*2 - q%2) & 1)
						}
						shapes[i][y*4+x] = uint8(min(255, n*85))
					}
				}
			}
		})
		return &shapes
	}
}

// Analyse works out what a font can do by looking at its glyphs.
func Analyse(f Font) Flag {
	var fl Flag
	count := func(s string) (n int) {
		for _, r := range s {
			if f.Has(r) {
				n++
			}
		}
		return n
	}
	o := &Opts{Scale: 1, Smush: -1, Weight: 1}
	shot := func(r rune) string { return f.Line([]Letter{{R: r, L: 1, W: 1}}, o).String() }
	if count("ABCDEFGHIJKLMNOPQRSTUVWXYZ") >= 20 {
		fl |= HasUpper
	}
	if count("abcdefghijklmnopqrstuvwxyz") >= 20 {
		fl |= HasLower
	}
	if fl&(HasUpper|HasLower) == HasUpper|HasLower {
		diff := 0
		for _, r := range "abdegqrt" {
			if shot(r) != shot(r-32) {
				diff++
			}
		}
		if diff >= 6 {
			fl |= RealCase
		}
	}
	if count("0123456789") == 10 {
		fl |= HasDigit
	}
	if count("!\"#$%&'()*+,-./:;<=>?@") >= 18 {
		fl |= HasPunct
	}
	if count("ÄÖÜäöüéèñç") >= 5 {
		fl |= HasAccent
	}
	ws := map[int]bool{}
	for _, r := range "AIMWilm" {
		g := f.Line([]Letter{{R: r, L: 1, W: 1}}, o)
		if g.W > 0 {
			ws[g.W] = true
		}
		for _, c := range g.C {
			if c.FG.Ok() || c.BG.Ok() {
				fl |= IsColor
			}
			if c.R > 126 && !f.Info().Kind.Scalable() {
				fl |= IsUnicode
			}
		}
	}
	if len(ws) == 1 {
		fl |= IsMono
	}
	return fl
}
