// Command pack builds assets/spectre.pak from raw font and art collections.
//
//	go run ./tools/pack             refresh our own drawings, spinners, picks and credits
//	go run ./tools/pack -src DIR    rebuild everything from the raw collections
//	go run ./tools/pack -add FILE   put one more TrueType font into the archive
//
// You only need this tool to change what is bundled; building Spectre Graphics
// itself does not run it. DIR holds these collections, credited in
// assets/CREDITS.md:
//
//	figletjs/      github.com/patorjk/figlet.js
//	xero/          github.com/xero/figlet-fonts
//	cmatsuoka/     github.com/cmatsuoka/figlet-fonts
//	toilet/        github.com/cacalabs/toilet
//	tdfiglet/      github.com/xero/tdfiglet
//	spleen/        github.com/fcambus/spleen
//	unscii/        github.com/viznut/unscii
//	unifont/       unifont_all-*.hex.gz from ftp.gnu.org/gnu/unifont
//	hershey/       github.com/kamalmostafa/hershey-fonts
//	hersheyjs/     github.com/techninja/hersheytextjs
//	gfonts/ttf/    the .ttf files wanted from github.com/google/fonts
//	dejavu/        DejaVuSansMono.ttf from github.com/dejavu-fonts/dejavu-fonts
//	crawltiles/    github.com/crawl/tiles
//	fastfetch/     github.com/fastfetch-cli/fastfetch
package main

import (
	"bytes"
	"crypto/sha1"
	"flag"
	"fmt"
	"image"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/font"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/pack"
)

type item struct {
	id, name, src string
	kind          font.Kind
	height        int
	flags         font.Flag
	data          []byte
}

var (
	src   = flag.String("src", "", "folder holding the raw collections")
	out   = flag.String("out", "assets/spectre.pak", "archive to write")
	picks = flag.String("picks", "tools/pack/picks.txt", "list of hand-picked fonts")
	extra = flag.String("add", "", "TrueType file to put into the archive as well")
	mu    sync.Mutex
	items []item
	skip  = map[string]int{}
)

func main() {
	log.SetFlags(0)
	flag.Parse()
	if *src == "" {
		refresh()
		return
	}
	figlet("figletjs/fonts", "figlet.js")
	figlet("xero", "xero/figlet-fonts")
	figlet("cmatsuoka/ours", "figlet")
	figlet("cmatsuoka/contributed", "figlet contributed")
	figlet("cmatsuoka/international", "figlet international")
	figlet("cmatsuoka/jave", "jave")
	figlet("toilet/fonts", "toilet")
	figlet("cmatsuoka/C64-fonts", "c64")
	figlet("cmatsuoka/bdffonts", "x11")
	figlet("assets/own", "spectre")
	fig := dedupe(items)
	items = nil
	thedraw("tdfiglet/fonts")
	tdf := dedupe(items)
	items = nil
	bitmaps()
	strokes()
	outlines()
	rest := dedupe(items)
	all := append(append(fig, tdf...), rest...)
	name(all)
	mark(all)
	b := &pack.Builder{BlockSize: 256 << 10}
	for _, i := range all {
		b.Add(pack.Entry{NS: 'f', ID: i.id, Name: i.name, Kind: uint8(i.kind), Height: uint8(min(i.height, 255)), Flags: uint32(i.flags), Meta: i.src}, i.data)
	}
	fmt.Printf("fonts      %5d  (figlet %d, tdf %d, other %d)\n", len(all), len(fig), len(tdf), len(rest))
	unifont(b)
	drawings(b)
	sprites(b)
	logos(b)
	docs(b)
	save(b)
}

// refresh rewrites the archive from itself: third-party material is copied
// over, everything that lives in this repository is read again.
func refresh() {
	old, err := os.ReadFile(*out)
	if err != nil {
		log.Fatal(err)
	}
	p, err := pack.Open(string(old))
	if err != nil {
		log.Fatal(err)
	}
	var all []item
	var keep []int
	for n := range p.Entries {
		e := &p.Entries[n]
		d, err := p.Read(e)
		if err != nil {
			log.Fatal(err)
		}
		if e.NS != 'f' {
			if e.NS != 'a' && e.NS != 'd' { // both are read again below
				keep = append(keep, n)
			}
			continue
		}
		if e.Meta == "spectre" {
			if own, err := os.ReadFile("assets/own/" + e.ID + ".flf"); err == nil {
				d = own
			}
		}
		all = append(all, item{e.ID, e.Name, e.Meta, font.Kind(e.Kind), int(e.Height), font.Flag(e.Flags) &^ font.IsPick, d})
	}
	if *extra != "" {
		d, err := os.ReadFile(*extra)
		if err != nil {
			log.Fatal(err)
		}
		outline(*extra, d)
		for _, i := range items {
			i.id = font.Slug(i.name)
			for n := range all {
				if all[n].id == i.id {
					all = append(all[:n], all[n+1:]...)
					break
				}
			}
			all = append(all, i)
		}
	}
	mark(all)
	b := &pack.Builder{BlockSize: 256 << 10}
	for _, i := range all {
		b.Add(pack.Entry{NS: 'f', ID: i.id, Name: i.name, Kind: uint8(i.kind), Height: uint8(min(i.height, 255)), Flags: uint32(i.flags), Meta: i.src}, i.data)
	}
	fmt.Printf("fonts      %5d\n", len(all))
	drawings(b)
	for _, n := range keep {
		e := p.Entries[n]
		d, _ := p.Read(&e)
		b.Add(e, d)
	}
	docs(b)
	save(b)
}

func save(b *pack.Builder) {
	d := b.Bytes()
	if err := os.WriteFile(*out, d, 0o644); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("archive    %5d entries, %.2f MB\n", b.Len(), float64(len(d))/1e6)
	for k, n := range skip {
		fmt.Printf("skipped    %5d  %s\n", n, k)
	}
}

func files(dir string, exts ...string) []string {
	var o []string
	root := filepath.Join(*src, dir)
	if strings.HasPrefix(dir, "assets/") { // our own work lives in the repository
		root = dir
	}
	filepath.WalkDir(root, func(p string, e os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if e.IsDir() && e.Name() == ".git" {
			return filepath.SkipDir
		}
		for _, x := range exts {
			if strings.EqualFold(filepath.Ext(p), x) {
				o = append(o, p)
			}
		}
		return nil
	})
	sort.Strings(o)
	return o
}

func each(fs []string, f func(p string, b []byte)) {
	sem := make(chan struct{}, max(1, runtime.NumCPU()-2))
	var wg sync.WaitGroup
	for _, p := range fs {
		wg.Add(1)
		sem <- struct{}{}
		go func(p string) {
			defer func() { <-sem; wg.Done() }()
			b, err := os.ReadFile(p)
			if err != nil {
				log.Fatal(err)
			}
			f(p, b)
		}(p)
	}
	wg.Wait()
}

func add(i item) {
	mu.Lock()
	items = append(items, i)
	mu.Unlock()
}

func drop(why string) {
	mu.Lock()
	skip[why]++
	mu.Unlock()
}

// Lucida bitmaps (Lucida Sans, Bright, Typewriter) carry terms that restrict
// modification, so they stay out.
var lucida = regexp.MustCompile(`^x?(brite|sans|sbook|tty)(b|i|bi)?$`)

var x11Name = map[string]string{
	"5x7": "X11 5x7", "5x8": "X11 5x8", "6x9": "X11 6x9", "6x10": "X11 6x10",
}

func figlet(dir, source string) {
	each(files(dir, ".flf", ".tlf"), func(p string, b []byte) {
		base := strings.TrimSuffix(filepath.Base(p), filepath.Ext(p))
		if dir == "xero" && strings.Contains(p, ".git") {
			return
		}
		if source == "x11" && lucida.MatchString(base) {
			drop("Lucida bitmap fonts (restrictive notice)")
			return
		}
		fs, err := font.Parse(b, p)
		if err != nil {
			drop("unreadable FIGlet files")
			return
		}
		f := fs[0]
		fl := font.Analyse(f)
		if fl&(font.HasUpper|font.HasLower|font.HasDigit) == 0 {
			drop("FIGlet files without usable letters")
			return
		}
		name := pretty(base, source)
		b, _ = font.Unzip(b) // it was read once already
		b = bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n"))
		if !utf8.Valid(b) { // store everything as UTF-8 so old fonts keep their accents
			r := make([]rune, len(b))
			for i, c := range b {
				r[i] = rune(c)
			}
			b = []byte(string(r))
		}
		add(item{name: name, src: source, kind: font.FIG, height: f.Info().Height, flags: fl, data: b})
	})
}

// pretty makes a display name from a file name.
func pretty(s, source string) string {
	if n, ok := x11Name[s]; ok {
		return n
	}
	if source == "c64" {
		s = strings.Trim(strings.ReplaceAll(s, "_", " "), " ")
		return "C64 " + strings.Join(strings.Fields(s), " ")
	}
	if source == "x11" {
		return "X11 " + s
	}
	s = strings.ReplaceAll(s, "_", " ")
	if strings.ToLower(s) == s && source != "figlet.js" {
		w := strings.Fields(s)
		for i := range w {
			w[i] = strings.ToUpper(w[i][:1]) + w[i][1:]
		}
		s = strings.Join(w, " ")
	}
	return s
}

func thedraw(dir string) {
	each(files(dir, ".tdf"), func(p string, b []byte) {
		rs, err := font.ParseTDF(b)
		if err != nil {
			drop("unreadable TheDraw files")
			return
		}
		base := strings.TrimSuffix(filepath.Base(p), filepath.Ext(p))
		for i, r := range rs {
			f, err := font.Decode(font.TDF, r.Pack())
			if err != nil {
				log.Fatalf("%s: %v", p, err)
			}
			n := strings.TrimSpace(strings.Map(func(c rune) rune {
				if c < 32 || c > 126 {
					return -1
				}
				return c
			}, r.Name))
			if font.Slug(n) == "" {
				n = base
				if i > 0 {
					n = fmt.Sprintf("%s %d", base, i+1)
				}
			}
			fl := font.Analyse(f) | font.IsRetro
			if fl&(font.HasUpper|font.HasLower|font.HasDigit) == 0 {
				drop("TheDraw fonts with almost no letters")
				continue
			}
			add(item{name: n, src: "thedraw", kind: font.TDF, height: f.Info().Height, flags: fl, data: r.Pack()})
		}
	})
}

// dedupe drops fonts whose glyphs are identical, keeping the first seen by
// source order, then sorts by name.
func dedupe(in []item) []item {
	order := map[string]int{"spectre": 0, "figlet.js": 1, "xero/figlet-fonts": 2, "figlet": 3, "toilet": 4, "figlet contributed": 5, "jave": 6, "figlet international": 7}
	sort.SliceStable(in, func(i, j int) bool {
		a, b := order[in[i].src], order[in[j].src]
		if a != b {
			return a < b
		}
		return in[i].name < in[j].name
	})
	seen := map[[20]byte]bool{}
	names := map[string]bool{}
	var o []item
	for _, i := range in {
		d := i.data
		if i.kind == font.FIG { // ignore comments: same letters, same font
			d = sample(i)
		}
		h := sha1.Sum(d)
		if seen[h] {
			drop("exact duplicates")
			continue
		}
		seen[h] = true
		// The same name from a second FIGlet collection is an older copy.
		k := strings.ReplaceAll(font.Slug(i.name), "-", "")
		if i.kind == font.FIG && i.src != "c64" && i.src != "x11" {
			if names[k] {
				drop("older copies of the same font")
				continue
			}
			names[k] = true
		}
		o = append(o, i)
	}
	return o
}

func sample(i item) []byte {
	f, err := font.Decode(i.kind, i.data)
	if err != nil {
		return i.data
	}
	o := &font.Opts{Scale: 1, Smush: -1, Weight: 1}
	var b strings.Builder
	for _, s := range []string{"ABCDEFGHIJKLM", "NOPQRSTUVWXYZ", "abcdefghijklm", "nopqrstuvwxyz", "0123456789", "!@#$%&*()?+-="} {
		b.WriteString(f.Line(font.Number([]rune(s)), o).String())
	}
	return []byte(b.String())
}

// name gives every font a unique id.
func name(all []item) {
	used := map[string]int{}
	for i := range all {
		id := font.Slug(all[i].name)
		if id == "" {
			id = "font"
		}
		used[id]++
		if n := used[id]; n > 1 {
			for {
				t := fmt.Sprintf("%s-%d", id, n)
				if used[t] == 0 {
					used[t] = 1
					id = t
					break
				}
				n++
			}
		}
		all[i].id = id
	}
}

var traits = []struct {
	re *regexp.Regexp
	f  font.Flag
}{
	{regexp.MustCompile(`script|cursive|callig|calig|invita|pacifico|allure|lobster`), font.IsScript},
	{regexp.MustCompile(`goth|fraktur|jacquard|blackletter|bfraktur|unifraktur`), font.IsGothic},
	{regexp.MustCompile(`slant|italic|oblique|lean|larry|diagonal|tilt`), font.IsSlant},
	{regexp.MustCompile(`3-?d|isometric|money|relief|henry|impossible|block3d`), font.Is3D},
	{regexp.MustCompile(`shadow|shade|shadw`), font.IsShadow},
	{regexp.MustCompile(`outline|hollow|bubble|puffy|contour|inline`), font.IsHollow},
	{regexp.MustCompile(`^(binary|octal|decimal|hex|morse|morse2|rot13|mnemonic|term|keyboard|small-keyboard|efti-wall|efti-chess|cards|hieroglyphs|dancing-font|katakana|tengwar|small-tengwar|runic|runyc|jerusalem|mshebrew210|ivrit|tsalagi|nt-greek|greek|usa-flag|b1ff|astrology|markers|mathlow|mathupp|meteorology|music|symbolic|cyrillic|cyrilc-1|wow|dwhistled|letters|alphabet|moscow|js-.*|horizontal-.*|mirror|flipped|reverse|rotated)$`), font.IsNovel},
	{regexp.MustCompile(`c64|atari|amiga|topaz|spectrum|bbc|cpc|pet|arcade|vga|cga|press-start|vt323`), font.IsRetro},
}

func mark(all []item) {
	want := map[string]bool{}
	if b, err := os.ReadFile(*picks); err == nil {
		for _, l := range strings.Split(string(b), "\n") {
			l, _, _ = strings.Cut(l, "#")
			for _, w := range strings.Fields(l) {
				want[w] = true
			}
		}
	}
	for i := range all {
		if _, err := font.Decode(all[i].kind, all[i].data); err != nil {
			log.Fatalf("%s from %s would not open: %v", all[i].id, all[i].src, err)
		}
		for _, t := range traits {
			if t.re.MatchString(all[i].id) {
				all[i].flags |= t.f
			}
		}
		if want[all[i].id] {
			all[i].flags |= font.IsPick
			delete(want, all[i].id)
		}
	}
	for w := range want {
		fmt.Println("no such pick:", w)
	}
}

func bitmap(m *font.Bitmap, name, source string) {
	m.Name = name
	f, err := font.Decode(font.Pixel, m.Pack())
	if err != nil {
		log.Fatalf("%s: %v", name, err)
	}
	add(item{name: name, src: source, kind: font.Pixel, height: m.H, flags: font.Analyse(f), data: m.Pack()})
}

var unsciiSets = []struct{ file, name string }{
	{"font-c64.txt", "C64 System"}, {"font-topaz.txt", "Amiga Topaz"}, {"font-atari8.txt", "Atari 8-bit"},
	{"font-st.txt", "Atari ST"}, {"font-spectrum.txt", "ZX Spectrum"}, {"font-bbcg.txt", "BBC Micro"},
	{"font-cpc.txt", "Amstrad CPC"}, {"font-pet.txt", "Commodore PET"}, {"font-pc8.txt", "IBM PC CGA"},
	{"font-pc16.txt", "IBM PC VGA"}, {"font-arcade.txt", "Arcade"},
}

func bitmaps() {
	for _, p := range files("spleen", ".bdf") {
		b, _ := os.ReadFile(p)
		base := strings.TrimSuffix(filepath.Base(p), ".bdf")
		if !regexp.MustCompile(`^spleen-\d+x\d+$`).MatchString(base) {
			continue
		}
		m, err := font.ParseBDF(b)
		if err != nil {
			log.Fatal(p, err)
		}
		bitmap(m, base, "spleen")
	}
	for _, s := range []struct{ f, n string }{{"unscii-8", "Unscii 8"}, {"unscii-8-alt", "Unscii Alt"}, {"unscii-8-fantasy", "Unscii Fantasy"},
		{"unscii-8-mcr", "Unscii MCR"}, {"unscii-8-thin", "Unscii Thin"}, {"unscii-16", "Unscii 16"}} {
		b, err := os.ReadFile(filepath.Join(*src, "unscii/fontfiles", s.f+".hex"))
		if err != nil {
			log.Fatal(err)
		}
		m, err := font.ParseHex(b)
		if err != nil {
			log.Fatal(err)
		}
		for r := range m.G { // text only: symbols come from Unifont
			if r > 0x24f && (r < 0x370 || r > 0x52f) && (r < 0x16a0 || r > 0x16ff) {
				delete(m.G, r)
			}
		}
		bitmap(m, s.n, "unscii")
	}
	for _, s := range unsciiSets {
		b, err := os.ReadFile(filepath.Join(*src, "unscii/src", s.file))
		if err != nil {
			log.Fatal(err)
		}
		if m := unsciiText(string(b)); len(m.G) > 30 {
			bitmap(m, s.name, "unscii")
		} else {
			fmt.Println("too few glyphs:", s.file, len(m.G))
		}
	}
}

// unsciiText reads the dot-matrix source format of the Unscii project.
func unsciiText(s string) *font.Bitmap {
	m := &font.Bitmap{G: map[rune]font.BitGlyph{}}
	var cur []rune
	var rows []byte
	flush := func() {
		if len(cur) > 0 && len(rows) >= 8 {
			for _, r := range cur {
				if _, dup := m.G[r]; !dup {
					m.G[r] = font.BitGlyph{Adv: 8, W: 8, H: len(rows), Bits: rows}
					m.H = max(m.H, len(rows))
				}
			}
		}
		cur, rows = nil, nil
	}
	uni := regexp.MustCompile(`U\+([0-9A-Fa-f]{4,6})`)
	for _, ln := range strings.Split(s, "\n") {
		if strings.HasPrefix(ln, "U+") {
			if len(rows) > 0 {
				flush()
			}
			for _, h := range uni.FindAllStringSubmatch(ln, -1) {
				var r rune
				fmt.Sscanf(h[1], "%x", &r)
				cur = append(cur, r)
			}
			continue
		}
		f := strings.Fields(ln)
		if len(f) == 0 {
			if len(rows) > 0 {
				flush()
			}
			continue
		}
		if len(f[0]) == 8 && strings.Trim(f[0], ".#") == "" && len(cur) > 0 {
			var b byte
			for i := 0; i < 8; i++ {
				if f[0][i] == '#' {
					b |= 0x80 >> i
				}
			}
			rows = append(rows, b)
		}
	}
	flush()
	m.Asc = m.H - 1
	return m
}

var hershey = map[string]string{
	"astrology": "Hershey Astrology", "cursive": "Hershey Cursive", "cyrilc_1": "Hershey Cyrillic 1", "cyrillic": "Hershey Cyrillic",
	"futural": "Hershey Sans", "futuram": "Hershey Sans Bold", "gothgbt": "Hershey Gothic German", "gothgrt": "Hershey Gothic Grotesque",
	"gothiceng": "Hershey Gothic English", "gothicger": "Hershey Fraktur", "gothicita": "Hershey Gothic Lombardic", "gothitt": "Hershey Gothic Italian",
	"greek": "Hershey Greek", "greekc": "Hershey Greek Complex", "greeks": "Hershey Greek Simplex", "markers": "Hershey Markers",
	"mathlow": "Hershey Math Lower", "mathupp": "Hershey Math Upper", "meteorology": "Hershey Meteorology", "music": "Hershey Music",
	"rowmand": "Hershey Roman Duplex", "rowmans": "Hershey Roman Simplex", "rowmant": "Hershey Roman Triplex", "scriptc": "Hershey Script Complex",
	"scripts": "Hershey Script Simplex", "symbolic": "Hershey Symbolic", "timesg": "Hershey Times Greek", "timesi": "Hershey Times Italic",
	"timesib": "Hershey Times Bold Italic", "timesr": "Hershey Times", "timesrb": "Hershey Times Bold",
}

func strokes() {
	put := func(s *font.Strokes, name, source string) {
		f, err := font.Decode(font.Stroke, s.Pack())
		if err != nil {
			log.Fatal(name, err)
		}
		rows := 9
		if strokesPerLetter(s) > 26 { // double and triple strokes need room
			rows = 13
		}
		add(item{name: name, src: source, kind: font.Stroke, height: rows, flags: font.Analyse(f), data: s.Pack()})
	}
	for _, p := range files("hershey/hershey-fonts", ".jhf") {
		n := hershey[strings.TrimSuffix(filepath.Base(p), ".jhf")]
		if n == "" {
			drop("Hershey sets not in ASCII order")
			continue
		}
		b, _ := os.ReadFile(p)
		s, err := font.ParseJHF(b)
		if err != nil {
			log.Fatal(p, err)
		}
		put(s, n, "hershey")
	}
	for _, p := range files("hersheyjs/svg_fonts", ".svg") {
		if !strings.HasPrefix(filepath.Base(p), "EMS") {
			continue
		}
		b, _ := os.ReadFile(p)
		s, err := font.ParseSVGFont(b)
		if err != nil {
			log.Fatal(p, err)
		}
		n := strings.TrimSuffix(filepath.Base(p), ".svg")
		n = "EMS " + regexp.MustCompile(`([a-z])([A-Z])`).ReplaceAllString(n[3:], "$1 $2")
		put(s, n, "ems")
	}
}

func strokesPerLetter(s *font.Strokes) int {
	n, k := 0, 0
	for _, r := range "aeghmnoprstEGHRS" {
		if g, ok := s.G[r]; ok {
			k++
			for _, p := range g.Paths {
				n += len(p)
			}
		}
	}
	return n / max(k, 1)
}

// Outline fonts whose letters are full of holes or fine lines start taller.
var tall = regexp.MustCompile(`(?i)monoton|codystar|ewert|eater|butcherman|shadow|shade|inline|geostar|jacquard|unifraktur|vast|metal|rye|wallpoet|nosifer|megrim`)

func outlines() {
	each(files("gfonts/ttf", ".ttf"), outline)
	each(files("dejavu", ".ttf"), outline)
}

func outline(p string, b []byte) {
	f, err := font.Decode(font.Outline, b)
	if err != nil {
		drop("unreadable TrueType files")
		fmt.Println(p, err)
		return
	}
	n, from := strings.TrimSuffix(f.Info().Name, " Book"), "google fonts"
	if strings.HasPrefix(n, "DejaVu") {
		// Saved pictures cut their letters out of this one. The programs that fit
		// letters to coarse screens are half its size and of no use here.
		var all []rune
		for r := rune(0x20); r < 0xfb00; r++ {
			if f.Has(r) {
				all = append(all, r)
			}
		}
		if b, err = font.Subset(b, all, n); err != nil {
			log.Fatal(err)
		}
		from = "dejavu"
	}
	rows := 8
	if tall.MatchString(n) {
		rows = 14
	}
	add(item{name: n, src: from, kind: font.Outline, height: rows, flags: font.Analyse(f), data: b})
}

func unifont(b *pack.Builder) {
	fs := files("unifont", ".gz")
	for _, p := range fs {
		if !strings.Contains(p, "unifont_all") {
			continue
		}
		d, _ := os.ReadFile(p)
		m, err := font.ParseHex(d)
		if err != nil {
			log.Fatal(err)
		}
		pages := map[rune]*font.Bitmap{}
		n := 0
		for r, g := range m.G {
			// Leave out private-use areas and the largest rare CJK extensions.
			if r >= 0xd800 && r < 0xf900 || r >= 0x20000 {
				continue
			}
			k := r >> 12
			if pages[k] == nil {
				pages[k] = &font.Bitmap{H: 16, Asc: 14, G: map[rune]font.BitGlyph{}}
			}
			pages[k].G[r] = g
			n++
		}
		var ks []int
		for k := range pages {
			ks = append(ks, int(k))
		}
		sort.Ints(ks)
		for _, k := range ks {
			b.Add(pack.Entry{NS: 'g', ID: fmt.Sprintf("%x", k)}, pages[rune(k)].Pack())
		}
		fmt.Printf("unifont    %5d characters in %d pages\n", n, len(ks))
	}
}

// drawings bundles the text art kept in assets/art.
func drawings(b *pack.Builder) {
	fs := files("assets/art", ".art")
	for _, p := range fs {
		d, _ := os.ReadFile(p)
		b.Add(pack.Entry{NS: 'a', ID: strings.TrimSuffix(filepath.Base(p), ".art")}, bytes.TrimRight(d, "\n"))
	}
	fmt.Printf("drawings   %5d\n", len(fs))
}

// Folders of the CC0 tile set worth showing on their own, and the group each
// one is listed under. Wall and floor textures, blood splats and the paper-doll
// layers are left out.
var spriteDirs = []struct{ dir, group string }{
	{"mon/dragons", "dragons"}, {"mon/animals", "animals"}, {"player/felids", "animals"}, {"mon/aquatic", "animals"},
	{"mon/undead", "undead"}, {"mon/undead/skeletons", "undead"}, {"mon/undead/zombies", "undead"}, {"mon/undead/spectrals", "ghosts"},
	{"mon/demons", "demons"}, {"mon/demonspawn", "demons"}, {"mon/unique", "heroes"}, {"mon/holy", "heroes"}, {"mon/draco", "dragons"},
	{"mon/eyes", "monsters"}, {"mon/fungi_plants", "plants"}, {"mon/spriggan", "monsters"}, {"mon/vault", "monsters"}, {"mon/nonliving", "golems"},
	{"mon/statues", "statues"}, {"mon/abyss", "monsters"}, {"mon/amorphous", "monsters"}, {"mon/aberr", "monsters"}, {"mon", "monsters"},
	{"item/weapon", "weapons"}, {"item/weapon/artefact", "weapons"}, {"item/weapon/ranged", "weapons"}, {"item/armour", "armour"},
	{"item/armour/artefact", "armour"}, {"item/armour/headgear", "armour"}, {"item/armour/shields", "armour"}, {"item/potion", "potions"},
	{"item/food", "food"}, {"item/book", "books"}, {"item/book/artefact", "books"}, {"item/amulet", "jewels"}, {"item/ring", "jewels"},
	{"item/gold", "treasure"}, {"item/misc", "treasure"}, {"item/misc/runes", "treasure"}, {"item/staff", "magic"}, {"item/rod", "magic"},
	{"item/wand", "magic"}, {"item/scroll", "magic"}, {"gui/spells/air", "spells"}, {"gui/spells/conjuration", "spells"},
	{"gui/spells/earth", "spells"}, {"gui/spells/fire", "spells"}, {"gui/spells/ice", "spells"}, {"gui/spells/necromancy", "spells"},
	{"gui/spells/poison", "spells"}, {"gui/spells/summoning", "spells"}, {"gui/invocations", "spells"}, {"dngn/altars", "places"},
	{"dngn/gateways", "places"}, {"dngn/statues", "statues"}, {"dngn/trees", "plants"}, {"dngn/shops", "places"}, {"effect", "effects"},
}

func sprites(b *pack.Builder) {
	root := filepath.Join(*src, "crawltiles")
	unknown := map[string]bool{}
	d, err := os.ReadFile(filepath.Join(root, "TILES_UNDER_UNKNOWN_LICENSE.md"))
	if err != nil {
		log.Fatal(err)
	}
	for _, ln := range strings.Split(string(d), "\n") {
		unknown[strings.TrimSpace(strings.TrimPrefix(ln, "-"))] = true
	}
	used := map[string]bool{}
	seen := map[[20]byte]bool{}
	n := 0
	for _, sd := range spriteDirs {
		fs, _ := filepath.Glob(filepath.Join(root, "releases/Nov-2015", sd.dir, "*.png"))
		sort.Strings(fs)
		for _, p := range fs {
			base := filepath.Base(p)
			if unknown[base] {
				drop("sprites with unclear ownership")
				continue
			}
			fh, err := os.Open(p)
			if err != nil {
				log.Fatal(err)
			}
			im, err := png.Decode(fh)
			fh.Close()
			if err != nil {
				log.Fatal(p, err)
			}
			d := packSprite(im)
			h := sha1.Sum(d)
			if len(d) < 60 || seen[h] {
				continue
			}
			seen[h] = true
			id := font.Slug(strings.TrimPrefix(strings.TrimSuffix(base, ".png"), "dngn_"))
			if used[id] {
				id = font.Slug(filepath.Base(sd.dir)) + "-" + id
			}
			for k := 2; used[id]; k++ {
				id = fmt.Sprintf("%s-%d", strings.TrimRight(id, "-0123456789"), k)
			}
			used[id] = true
			b.Add(pack.Entry{NS: 's', ID: id, Meta: sd.group}, d)
			n++
		}
	}
	fmt.Printf("sprites    %5d\n", n)
}

func packSprite(im image.Image) []byte {
	r := im.Bounds()
	x0, y0, x1, y1 := r.Max.X, r.Max.Y, r.Min.X-1, r.Min.Y-1
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if _, _, _, a := im.At(x, y).RGBA(); a > 0x7fff {
				x0, x1, y0, y1 = min(x0, x), max(x1, x), min(y0, y), max(y1, y)
			}
		}
	}
	pal := map[uint32]byte{}
	var cols []uint32
	var px []byte
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			r, g, bl, a := im.At(x, y).RGBA()
			if a <= 0x7fff {
				px = append(px, 0)
				continue
			}
			c := r*0xff/a<<16 | g*0xff/a<<8 | bl*0xff/a
			i, ok := pal[c]
			if !ok {
				if len(cols) == 255 {
					i = 1
				} else {
					cols = append(cols, c)
					i = byte(len(cols))
				}
				pal[c] = i
			}
			px = append(px, i)
		}
	}
	o := []byte{byte(x1 - x0 + 1), byte(y1 - y0 + 1), byte(len(cols))}
	for _, c := range cols {
		o = append(o, byte(c>>16), byte(c>>8), byte(c))
	}
	return append(o, px...)
}

var (
	logoRe  = regexp.MustCompile(`(?s)#ifdef FASTFETCH_DATATEXT_LOGO_(\w+)(.*?)#endif`)
	namesRe = regexp.MustCompile(`(?s)\.names\s*=\s*\{(.*?)\}`)
	colsRe  = regexp.MustCompile(`(?s)\.colors\s*=\s*\{(.*?)\}`)
	strRe   = regexp.MustCompile(`"([^"]*)"`)
	colRe   = regexp.MustCompile(`FF_COLOR_FG_(\w+)(?:\s*"([^"]*)")?`)
)

// logos bundles the operating-system logos from fastfetch. $1..$9 in the art
// switch to the colours listed in the entry's Meta, after the display name.
func logos(b *pack.Builder) {
	meta := map[string]string{}
	for _, p := range files("fastfetch/src/logo/ascii", ".inc") {
		d, _ := os.ReadFile(p)
		for _, m := range logoRe.FindAllStringSubmatch(string(d), -1) {
			name := ""
			if q := namesRe.FindStringSubmatch(m[2]); q != nil {
				if q := strRe.FindStringSubmatch(q[1]); q != nil {
					name = q[1]
				}
			}
			var cs []string
			if q := colsRe.FindStringSubmatch(m[2]); q != nil {
				for _, c := range colRe.FindAllStringSubmatch(q[1], -1) {
					switch c[1] {
					case "256":
						cs = append(cs, "x"+c[2])
					case "RGB":
						cs = append(cs, "r"+c[2])
					default:
						cs = append(cs, strings.ToLower(c[1]))
					}
				}
			}
			meta[strings.ToLower(m[1])] = name + "\x1f" + strings.Join(cs, ",")
		}
	}
	n, plain := 0, 0
	for _, p := range files("fastfetch/src/logo/ascii", ".txt") {
		d, _ := os.ReadFile(p)
		base := strings.TrimSuffix(filepath.Base(p), ".txt")
		m, ok := meta[strings.ToLower(base)]
		if !ok {
			plain++
		}
		b.Add(pack.Entry{NS: 'l', ID: strings.ReplaceAll(strings.ToLower(base), "_", "-"), Meta: m}, bytes.TrimRight(d, "\n"))
		n++
	}
	fmt.Printf("logos      %5d  (%d without colours)\n", n, plain)
}

func docs(b *pack.Builder) {
	for _, f := range [][2]string{{"credits", "assets/CREDITS.md"}, {"spinners", "assets/spinners.txt"}} {
		d, err := os.ReadFile(f[1])
		if err != nil {
			fmt.Println("missing", f[1])
			continue
		}
		b.Add(pack.Entry{NS: 'd', ID: f[0]}, d)
	}
}
