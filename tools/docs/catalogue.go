package main

import (
	"fmt"
	"log"
	"sort"
	"strings"

	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/art"
	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/font"
	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/fx"
	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/scene"
)

// doc is a page of the catalogue.
type doc struct {
	name string
	strings.Builder
}

func (d *doc) p(f string, a ...any) { fmt.Fprintf(d, f, a...) }

// head begins a page with a banner of the README and links to the other pages.
func (d *doc) head(pic, title string) {
	d.p("<p align=\"center\"><img src=\"title-%s.svg\" width=\"100%%\" alt=\"\"></p>\n\n", pic)
	d.p("<p align=\"center\"><a href=\"../README.md\">Spectre Graphics</a> · <a href=\"FONTS.md\">Fonts</a> · ")
	d.p("<a href=\"ART.md\">Art</a> · <a href=\"MOTION.md\">Motion</a></p>\n\n# %s\n\n", title)
}

// fold adds a part that opens and closes with a click.
func (d *doc) fold(open bool, title string, n int, body string) {
	tag := "<details>"
	if open {
		tag = "<details open>"
	}
	d.p("%s\n<summary><b>%s</b> · %s</summary>\n<br>\n\n%s\n</details>\n\n", tag, title, count(n), body)
}

func count(n int) string {
	if n >= 1000 {
		return fmt.Sprintf("%d,%03d", n/1000, n%1000)
	}
	return fmt.Sprint(n)
}

// sheets adds pictures with the tiles, most of them on each, and returns the
// lines that show them on a page.
func sheets(name, alt string, w, per, most int, secs, fps float64, ts []tile) string {
	var b strings.Builder
	many := len(ts) > most
	for i := 1; len(ts) > 0; i++ {
		n := min(most, len(ts))
		if rest := len(ts) - n; rest > 0 && rest < most/3 { // no last picture with a mere handful
			n = (len(ts) + 1) / 2
		}
		s := name
		if many {
			s += fmt.Sprintf("-%d", i)
		}
		p := sheet(s, w, min(per, n), "", secs, fps, ts[:n])
		p.seam, p.thin = secs > 0, 14
		fmt.Fprintf(&b, "<img src=%q width=\"100%%\" alt=%q>\n", s+".svg", alt)
		ts = ts[n:]
	}
	return b.String()
}

// catalogue names the pictures of the catalogue and writes its pages.
func catalogue() []*doc {
	return []*doc{fontPage(), artPage(), motionPage()}
}

// ---- fonts ---------------------------------------------------------------------------

// The words that show a font. The first one it can write is taken.
var trials = []string{"Boo", "BOO", "123", "abc", "ABC"}

// Fonts with lines too fine for a small size.
var large = map[string]string{
	"codystar": " --rows 15", "codystar-light": " --rows 15", "londrina-shadow": " --rows 18",
	"bungee-inline": " --rows 14", "bungee-shade": " --rows 18",
}

func fontTile(i *font.Info, more string) tile {
	f, err := i.Open()
	if err != nil {
		log.Fatal(i.ID, ": ", err)
	}
next:
	for _, w := range trials {
		for _, r := range w {
			if !f.Has(r) {
				continue next
			}
		}
		return tile{i.ID, "spectre -f " + i.Kind.String() + ":" + i.ID + " --width 0 " + more + large[i.ID] + " " + w}
	}
	log.Fatal(i.ID, " cannot write any of the samples")
	return tile{}
}

// shelf puts names in alphabetical order into groups by their first letter. A
// group with fewer than least takes the next letter as well.
func shelf(ids []string, least int) (titles []string, groups [][]string) {
	last := ""
	for _, id := range ids {
		k := strings.ToUpper(id[:1])
		if k < "A" {
			k = "0"
		}
		n := len(groups) - 1
		switch {
		case n >= 0 && k == last:
			groups[n] = append(groups[n], id)
		case n >= 0 && len(groups[n]) < least:
			first, _, _ := strings.Cut(titles[n], " – ")
			titles[n], groups[n] = first+" – "+k, append(groups[n], id)
		default:
			titles, groups = append(titles, k), append(groups, []string{id})
		}
		last = k
	}
	return titles, groups
}

var dash = strings.NewReplacer(" – ", "-", " ", "-")

func fontPage() *doc {
	d := &doc{name: "FONTS.md"}
	kinds := map[string]map[string]*font.Info{}
	for _, i := range font.All() {
		k := i.Kind.String()
		if i.Kind == font.FIG && i.Flags&font.IsUnicode == 0 {
			k = "ascii"
		}
		if kinds[k] == nil {
			kinds[k] = map[string]*font.Info{}
		}
		kinds[k][i.ID] = i
	}
	part := func(kind, title, about, more string, width, least, most int) {
		d.p("## %s\n\n%s\n\n", title, about)
		var ids []string
		for id := range kinds[kind] {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		titles, groups := shelf(ids, least)
		for k, g := range groups {
			var ts []tile
			for _, id := range g {
				ts = append(ts, fontTile(kinds[kind][id], more))
			}
			if kind != "ascii" {
				d.fold(k == 0, titles[k], len(g), sheets("fonts/"+kind+"-"+strings.ToLower(dash.Replace(titles[k])), title+", "+titles[k], width, 0, most, 0, 0, ts))
				continue
			}
			t, err := text(width, ts)
			if err != nil {
				log.Fatal(err)
			}
			d.fold(k == 0, titles[k], len(g), "```text\n"+t+"\n```\n")
		}
	}
	d.head("fonts", "All "+count(len(font.All()))+" fonts")
	d.p("Every font of Spectre Graphics with its name below it. Click a line to open or close it. To use a font, write\n\n")
	d.p("```sh\nspectre -f NAME \"Your text\"\n```\n\n")
	d.p("The first letters of a name are enough. `spectre fonts WORDS` searches, `spectre info NAME` shows all characters\n")
	d.p("of a font and who made it, and everything here comes in [any size and colour](../README.md#fonts).\n\n")
	part("ascii", "FIGlet fonts in plain ASCII", "Made of nothing but the characters on every keyboard, so they work in code, mail, chat and on the oldest\nterminal. This is text, not a picture: copy what you like.", "", full, 12, 0)
	part("figlet", "FIGlet fonts with blocks and lines", "Made of Unicode blocks, boxes and dots.", "-c spectre", wide, 200, 200)
	part("outline", "Outline fonts", "TrueType fonts, drawn anew for every height. Here most are eight rows high.", "-c sunset --rows 8 --mode quad", wide, 200, 200)
	part("stroke", "Pen fonts", "Drawn with single lines, for plotters and engravers, the oldest of them in 1967. Any height as well.", "-c glacier --rows 8", wide, 200, 200)
	part("pixel", "Pixel fonts", "The letters of home computers and terminals, a block for every pixel.", "-c phosphor", 150, 200, 200)
	part("tdf", "TheDraw colour fonts", "The letters of the BBS scene of the 1990s, and of the few who carry on. They bring their own colours; `-c`\ngives them others.", "", 150, 40, 100)
	return d
}

// ---- art -----------------------------------------------------------------------------

func artPage() *doc {
	d := &doc{name: "ART.md"}
	all := map[string][]*art.Piece{}
	for _, p := range art.All() {
		all[p.Kind] = append(all[p.Kind], p)
	}
	// groups calls f for every theme of a kind.
	groups := func(kind string, f func(group string, ps []*art.Piece)) {
		for ps := all[kind]; len(ps) > 0; {
			n := 1
			for n < len(ps) && ps[n].Group == ps[0].Group {
				n++
			}
			f(ps[0].Group, ps[:n])
			ps = ps[n:]
		}
	}
	tiles := func(ps []*art.Piece, more string) (ts []tile) {
		for _, p := range ps {
			ts = append(ts, tile{p.ID, "spectre art -q " + p.Kind + ":" + p.ID + more})
		}
		return ts
	}
	upper := func(s string) string { return strings.ToUpper(s[:1]) + s[1:] }

	d.head("art", "The gallery")
	d.p("%s pieces come with Spectre Graphics. Show one with\n\n", count(len(art.All())))
	d.p("```sh\nspectre art NAME\n```\n\n")
	d.p("Several names stand side by side, `-s 2` and `--width 60` change the size, `-c` the colours, and `-o cat.svg`\nsaves it. `spectre say --who NAME \"…\"` lets a piece speak.\n\n")

	d.p("## Drawings\n\nLine art in colour. The first group is the art of version 1.\n\n")
	groups("drawing", func(g string, ps []*art.Piece) {
		d.fold(true, upper(g), len(ps), sheets("art/drawing-"+g, "Drawings: "+g, 150, 0, 12, 0, 0, tiles(ps, "")))
	})
	d.p("## Computed pictures\n\nDrawn by a formula each time, sharp at any size. `--seed 7` gives another one of its kind.\n\n")
	groups("computed", func(g string, ps []*art.Piece) {
		d.fold(true, upper(g), len(ps), sheets("art/computed-"+g, "Computed pictures: "+g, wide, 3, 12, 0, 0, tiles(ps, " --width 40")))
	})
	d.p("## Sprites\n\nPixel art from the game Dungeon Crawl Stone Soup, %s pieces. These are eight of every theme;\n`spectre art THEME` shows the others.\n\n", count(len(all["sprite"])))
	groups("sprite", func(g string, ps []*art.Piece) {
		var few []*art.Piece
		for i := 0; i < min(8, len(ps)); i++ {
			few = append(few, ps[i*len(ps)/min(8, len(ps))])
		}
		d.fold(g == "ghosts" || g == "dragons" || g == "heroes" || g == "monsters", upper(g), len(ps), sheets("art/sprite-"+g, "Sprites: "+g, 140, 4, 12, 0, 0, tiles(few, "")))
	})
	d.p("## Logos of operating systems\n\nWrite `logo:` before the name, as in `spectre art logo:debian`.\n\n")
	logos := map[string]*art.Piece{}
	var ids []string
	for _, p := range all["logo"] {
		logos[p.ID] = p
		ids = append(ids, p.ID)
	}
	sort.Strings(ids)
	titles, gs := shelf(ids, 20)
	for k, g := range gs {
		var ps []*art.Piece
		for _, id := range g {
			ps = append(ps, logos[id])
		}
		d.fold(k == 0, titles[k], len(g), sheets("art/logo-"+strings.ToLower(dash.Replace(titles[k])), "Logos, "+titles[k], 170, 0, 36, 0, 0, tiles(ps, "")))
	}
	return d
}

// ---- motion --------------------------------------------------------------------------

func motionPage() *doc {
	d := &doc{name: "MOTION.md"}
	d.head("motion", "Everything that moves")
	d.p("%d scenes and %d effects. All pictures here are moving text. Click a line to open or close it.\n\n", len(scene.All()), len(fx.All()))
	d.p("## Scenes\n\n```sh\nspectre play NAME\nspectre --scene NAME \"Text in front of it\"\n```\n\n")
	byGroup := map[string][]tile{}
	var order []string
	for _, s := range scene.All() {
		if byGroup[s.Group] == nil {
			order = append(order, s.Group)
		}
		byGroup[s.Group] = append(byGroup[s.Group], tile{s.Name, "spectre play " + s.Name + " --width 32 --rows 10 --secs 3 --fps 8 --seed 5"})
	}
	sort.Strings(order)
	for _, g := range order {
		ts := byGroup[g]
		sort.Slice(ts, func(i, j int) bool { return ts[i].label < ts[j].label })
		title := strings.ToUpper(g[:1]) + g[1:]
		if g == "3d" {
			title = "3D"
		}
		d.fold(g == "3d" || g == "space" || g == "spooky", title, len(ts), sheets("motion/"+g, "Moving scenes: "+g, 105, 3, 6, 3, 8, ts))
	}
	d.p("## Effects\n\n```sh\nspectre fx NAME Your text\nspectre fx type,neon,burn Come, stay and go\n```\n\n")
	var in, on []tile
	for _, e := range fx.All() {
		t := tile{e.Name, "spectre fx " + e.Name + " Boo -f ansi-regular -c spectre --secs 3 --fps 8 --seed 4"}
		if e.Loop() {
			on = append(on, t)
		} else {
			in = append(in, t)
		}
	}
	d.fold(true, "Entrances", len(in), "They bring text in. As the last of a chain they play backwards and take it away.\n\n"+sheets("motion/entrances", "Effects that bring text in", 120, 3, 12, 3, 8, in))
	d.fold(false, "Loops", len(on), "They keep text moving and can be combined.\n\n"+sheets("motion/loops", "Effects that keep text moving", 120, 3, 12, 3, 8, on))
	return d
}
