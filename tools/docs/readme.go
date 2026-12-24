package main

import (
	"fmt"
	"log"
	"math"
	"strings"

	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/app"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/col"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/deco"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/grid"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/pix"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/spin"
)

// inFonts makes a tile for every "font|text|options" and names the font below it.
func inFonts(more string, list string) (ts []tile) {
	for _, l := range strings.Split(strings.TrimSpace(list), "\n") {
		f := strings.Split(strings.TrimSpace(l), "|")
		t := tile{f[0], `spectre --width 0 ` + more + ` -f ` + f[0] + ` "` + f[1] + `"`}
		if len(f) > 2 {
			t.line += " " + f[2]
		}
		ts = append(ts, t)
	}
	return ts
}

// with makes a tile for every "label|command".
func with(more string, list string) (ts []tile) {
	for _, l := range strings.Split(strings.TrimSpace(list), "\n") {
		a, b, _ := strings.Cut(strings.TrimSpace(l), "|")
		ts = append(ts, tile{a, "spectre " + b + " " + more})
	}
	return ts
}

// list names all pictures.
func list() {
	add("hero", func() (*pix.Shot, error) { return film("spectre play logo --width 132 --rows 20 --secs 6 --fps 12") })

	// Section titles.
	for _, t := range [][2]string{
		{"install", "spectre -f larry-3d -c mint -m diag -a=0.25 --secs 4 --fps 12 Install"},
		{"start", "spectre fx type,shine Hello! -f ansi-shadow -c ocean --secs 6 --fps 12"},
		{"fonts", "spectre -f bloody,larry-3d,doom,pagga,isometric1,ansi-shadow --font-per letter -c neon-rainbow -m letter Fonts"},
		{"colour", "spectre -f delta-corps -c rainbow -m diag -a=0.25 --secs 4 --fps 12 Colour"},
		{"depth", "spectre -f ansi-regular -c sunset --extrude=3 Depth"},
		{"looks", "spectre -l neon --secs 4 --fps 12 Looks"},
		{"art", "spectre -f big-money-ne -c forest --with cat Art"},
		{"motion", "spectre fx wave Motion -f ansi-shadow -c laser --secs 3 --fps 12"},
		{"studio", "spectre -l synthwave Studio"},
		{"unicode", "spectre -f calvin-s -c gold Unicode"},
		{"save", "spectre -l pixel Save"},
		{"reference", "spectre -l newspaper Manual"},
	} {
		line := t[1]
		add("title-"+t[0], func() (*pix.Shot, error) {
			s, err := film(line)
			if err != nil {
				return nil, err
			}
			o := &pix.Shot{Delay: s.Delay}
			for _, f := range s.Frames {
				if f.W > full {
					return nil, fmt.Errorf("%d columns", f.W)
				}
				g := grid.New(full, f.H+2)
				g.Blit(f, (full-f.W)/2, 1)
				o.Frames = append(o.Frames, g)
			}
			return o, nil
		})
	}

	// At a glance.
	shot("glance-colour", third, 11, "spectre -c rainbow -a Boo!", "-f ansi-shadow --secs 4 --fps 12")
	shot("glance-aquarium", third, 11, "spectre play aquarium", "--width 40 --rows 11 --secs 6 --fps 8 --seed 5").seam = true
	shot("glance-effect", third, 11, "spectre fx decrypt,neon Boo", "-f ansi-regular -c spectre --secs 5 --fps 12 --seed 4").seam = true
	shot("glance-art", third, 15, "spectre art pumpkin", "")
	shot("glance-donut", third, 15, "spectre play donut", "--width 40 --rows 15 --secs 6 --fps 10").seam = true
	shot("glance-say", third, 15, "spectre say --who boo", "\"Any text. Any colour. Any terminal.\" --width 32")

	// Fonts.
	sheet("fonts-figlet", full, 0, "spectre fonts figlet", 0, 0, inFonts("", `
		slant|Slant|-c sunset
		doom|Doom!|-c fire
		epic|Epic|-c ocean
		larry-3d|Larry|-c candy
		poison|Acid|-c toxic
		rusto|Rusto|-c copper
		isometric1|Iso|-c ice -m vertical
		crawford|Craw|-c peach
		wet-letter|Wet|-c lagoon
		whimsy|Whim|-c lavender
		swamp-land|Bog|-c moss
		ogre|Ogre|-c forest
		star-wars|Wars|-c gold -m vertical
		graffiti|Tag|-c miami
		calvin-s|Calvin|-c rose-gold
		big-money-ne|Cash|-c mint
		puffy|Puffy|-c cotton-candy
		stforek|Forek|-c sherbet`))
	sheet("fonts-blocks", full, 0, "spectre fonts unicode", 0, 0, inFonts("", `
		ansi-shadow|Ansi|-c rainbow
		delta-corps-priest-1|Boo|-c spectre
		elite|Elite|-c laser
		bloody|Ooze|-c blood -m vertical
		electronic|Neo|-c cyberpunk
		pagga|Pagga|-c mango
		dos-rebel|DOS|-c silver -m vertical
		the-edge|Edge|-c synthwave
		future|Future|-c glacier
		linguaholic-neon|Neon|-c neon
		kompaktblk|Kompakt|-c steel`))
	sheet("fonts-thedraw", full, 0, "spectre fonts tdf", 0, 0, inFonts("", `
		argdn-fire|Fire
		blocktronics|Block
		nightmare|Night
		beyond1org|Beyond
		pushead|Push
		royfour|Roy
		rozzy|Rozzy
		code-red|Code
		font-59-cyn|Boo
		chaosengpurp|Chaos
		evolution-re|Evo
		cybercrbppl|Crime
		sabotage-col|Sabo
		hardwired-pl|Wire
		exile|Exile`))
	sheet("fonts-outline", full, 0, "spectre fonts outline", 0, 0, inFonts("--rows 7 --mode quad", `
		pacifico|Pacifico|-c sunset
		unifrakturcook-bold|Gothic|-c gold -m vertical
		butcherman|Cut|-c blood -m vertical
		monoton|Neon|-c neon
		rye|Saloon|-c copper -m vertical
		creepster|Creepy|-c toxic -m vertical
		righteous|Groovy|-c rainbow
		audiowide|Audio|-c synthwave
		vast-shadow|Vast|-c peach
		stalinist-one|Red|-c ember -m vertical
		press-start-2p|Go!|-c arcade
		metal-mania|Metal|-c steel -m vertical
		fascinate-inline|Deco|-c rose-gold
		geostar|Go|-c galaxy`))
	sheet("fonts-stroke", half, 0, "spectre fonts stroke", 0, 0, inFonts("--rows 7", `
		hershey-script-complex|Script|-c sunrise
		hershey-gothic-english|Goth|-c silver
		ems-allure|Allure|-c lavender
		hershey-times-italic|Ital|-c lagoon`)).tall = 36
	sheet("fonts-pixel", half, 0, "spectre fonts pixel", 0, 0, inFonts("", `
		ibm-pc-vga|VGA|-c amber
		c64-system|C64|-c c64
		amiga-topaz|Amiga|-c amiga
		spleen-8x16|Spleen|-c hacker
		zx-spectrum|ZX|-c zx-spectrum
		atari-8-bit|Atari|-c atari`)).tall = 33
	sheet("fonts-sizes", half, 0, "spectre -s SIZE -f doom Boo", 0, 0, with("-f doom -c spectre --width 0 Boo", `
		-s 50%|-s 50%
		-s 1|-s 1
		-s 1.5|-s 1.5
		-s 2|-s 2`)).tall = 33
	sheet("fonts-modes", half, 0, "spectre --mode MODE -f pacifico Boo", 0, 0, with("-f pacifico --rows 7 -c ocean Boo", `
		half|--mode half
		quad|--mode quad
		octant|--mode octant
		braille|--mode braille
		ascii|--mode ascii
		ink|--mode ink
		contour|--mode contour
		double|--mode double
		shade|--mode shade`)).tall = 36

	// Colour.
	for _, c := range [][3]string{
		{"across", "spectre -c rainbow -a Boo", "-f ansi-shadow"},
		{"down", "spectre -c fire -m down -a Boo", "-f delta-corps"},
		{"diagonal", "spectre -c ocean -m diag -a Boo", "-f ansi-regular"},
		{"letter", "spectre -c neon -m letter -a Boo", "-f big-money-ne"},
		{"plasma", "spectre -c lava -m plasma -a Boo", "-f delta-corps"},
		{"radial", "spectre -c candy -m radial -a Boo", "-f dos-rebel"},
		{"per", "spectre -p letter -m down -a Boo", "-c galaxy -f doom"},
		{"words", "spectre --chars B=red,o=gold Boo", "-f larry-3d"},
		{"back", "spectre -b sunset -c black -a Boo", "-f slant --pad 1"},
	} {
		shot("colour-"+c[0], third, 11, c[1], c[2]+" --secs 4 --fps 12")
	}
	add("gradients", func() (*pix.Shot, error) { return colours("spectre gradients", 0) }).bar = true
	add("colours", func() (*pix.Shot, error) { return colours("spectre colors", 1) }).bar = true
	sheet("maps", full, 5, "spectre maps OK", 4, 10, mapTiles())

	// Decoration and looks.
	sheet("decorate", wide, 4, "spectre --shadow Boo", 0, 0, with("Boo", `
		--shadow|--shadow -f ansi-regular -c sunset
		--extrude=3|--extrude=3 -f ansi-regular -c ocean
		--outline|--outline -f ansi-regular -c candy
		--hollow|--hollow -f ansi-regular -c neon
		--glow|--glow -f slant -c laser
		--reflect|--reflect -f ansi-shadow -c glacier
		--box=double|--box=double -f slant -c gold
		--wear|--wear -f ansi-regular -c copper
		--ripple|--ripple -f ansi-regular -c lagoon
		--fill boo|--fill boo -f ansi-regular -c toxic
		--back sunset|--back sunset -c black -f slant --pad 1
		--rotate 180|--rotate 180 -f ansi-shadow -c lavender`))
	sheet("looks", 150, packed, "spectre looks", 0, 0, lookTiles())
	sheet("frames", 136, 8, "spectre box --box=NAME", 0, 0, frameTiles())

	// Art.
	sheet("art-drawings", wide, 0, "spectre art drawing", 0, 0, with("", `
		dragon|art dragon -q
		owl|art owl -q
		cat|art cat -q
		castle|art castle -q
		wizard|art wizard -q
		robot|art robot -q
		steam-train|art steam-train -q
		octopus|art octopus -q
		skull|art skull -q`))
	sheet("art-computed", wide, 3, "spectre art computed", 0, 0, with("--width 40 -q", `
		ringed-planet|art ringed-planet
		galaxy|art galaxy
		nautilus|art nautilus
		mandala|art mandala
		moon|art moon
		stained-glass|art stained-glass
		sunset-mountains|art sunset-mountains
		snowflake|art snowflake
		spirograph|art spirograph`))
	sheet("art-sprites", 140, 0, "spectre art sprite", 0, 0, with("-q", `
		golden-dragon|art golden-dragon
		ice-dragon|art ice-dragon
		storm-dragon|art storm-dragon
		shadow-dragon|art shadow-dragon
		death-knight|art death-knight
		orc-knight|art orc-knight
		spectral-dragon|art spectral-dragon
		ancient-lich|art ancient-lich
		air-elemental|art air-elemental
		apple|art apple
		gem-glass|art gem-glass
		sun-demon|art sun-demon`))
	sheet("art-logos", wide, 0, "spectre art logo", 0, 0, with("-q", `
		logo:debian|art logo:debian
		logo:arch|art logo:arch
		logo:fedora|art logo:fedora
		logo:ubuntu|art logo:ubuntu
		logo:macos|art logo:macos
		logo:nixos|art logo:nixos`))
	shot("say-owl", third, 24, "spectre say --who owl", "\"Who? You.\" --width 38")
	shot("say-cat", third, 24, "spectre say --bubble think", "--who cat \"Feed me\" --width 38")
	shot("say-robot", third, 24, "spectre say --bubble shout", "--who robot \"Beep!\" --width 38")

	// Motion.
	for _, n := range []string{"ghosts", "matrix", "fireworks", "campfire", "train", "black-hole", "synthwave", "tesseract", "planet", "spectre", "torus-knot", "invaders"} {
		shot("scene-"+n, third, 14, "spectre play "+n, "--width 40 --rows 14 --secs 6 --fps 8 --seed 5").seam = true
	}
	for _, e := range [][2]string{{"type", "ansi-regular"}, {"burn", "ansi-regular"}, {"rain,wave", "ansi-regular"}, {"matrix,shine", "ansi-regular"}, {"glitch", "ansi-shadow"}, {"vortex", "ansi-regular"}, {"black-hole", "ansi-regular"}, {"wave", "ansi-shadow"}, {"spotlight", "ansi-regular"}} {
		shot("effect-"+strings.ReplaceAll(e[0], ",", "-"), third, 11, "spectre fx "+e[0]+" Boo", "-c spectre -f "+e[1]+" --secs 5 --fps 12 --seed 4").seam = true
	}
	add("spinners", spinners).bar = true

	// A session in the studio, recorded in a real terminal.
	add("studio", func() (*pix.Shot, error) {
		s, err := film("spectre view tools/docs/studio.cast --fps 10")
		if err != nil {
			return nil, err
		}
		s.Frames, s.Delay = s.Frames[4:165], s.Delay[4:165] // without the way in and out
		return window("spectre studio", full, 0, s), nil
	}).bar = true
}

// names is what "spectre KIND --list" prints.
func names(kind string, more ...string) []string {
	b, err := app.Render(full, 40, strings.NewReader(""), append([]string{kind, "--list"}, more...))
	if err != nil {
		log.Fatal(err)
	}
	return strings.Fields(string(b))
}

func mapTiles() (ts []tile) {
	for _, m := range names("maps") {
		ts = append(ts, tile{m, "spectre -c rainbow -a=0.25 -f ansi-regular -m " + m + " OK"})
	}
	return ts
}

func frameTiles() (ts []tile) {
	for _, b := range deco.BoxOrder {
		ts = append(ts, tile{"", "spectre box -c rainbow --box=" + b + " --pad 1,0 " + b})
	}
	return ts
}

func lookTiles() (ts []tile) {
	smaller := map[string]string{"western": " --rows 9", "royal": " --rows 9", "marble": " --rows 8"}
	for _, l := range names("looks") {
		ts = append(ts, tile{l, "spectre -l " + l + smaller[l] + " Boo"})
	}
	return ts
}

// spinners shows all of them at once. Their speed is changed by a hair, so that
// each one gets through a whole number of turns.
func spinners() (*pix.Shot, error) {
	const secs, fps, cols, wide = 6.0, 12.0, 4, 108
	all := spin.All()
	rows := (len(all) + cols - 1) / cols
	line := "spectre spin"
	o := &pix.Shot{Title: line}
	gr := col.Get("neon-rainbow")
	cut := func(s string, w int) string {
		n := 0
		for i, r := range s {
			if n += grid.StringWidth(string(r)); n > w {
				return s[:i]
			}
		}
		return s
	}
	for i := 0; i < secs*fps; i++ {
		g := grid.New(wide, rows)
		for k, s := range all {
			turn := float64(len(s.Frames)) * s.Step.Seconds()
			turn = secs / math.Max(1, math.Round(secs/turn))
			n := int(float64(i)/fps/turn*float64(len(s.Frames))+1e-6) % len(s.Frames)
			x := k / rows * (wide / cols)
			w := min(s.Width, 9)
			g.Put(x, k%rows, cut(s.Frames[n], w), gr.At(float64(k)/float64(len(all))))
			g.Put(x+w+1, k%rows, cut(s.Name, wide/cols-w-2), soft)
		}
		o.Frames, o.Delay = append(o.Frames, g), append(o.Delay, 1/fps)
	}
	return window(line, wide, 0, o), nil
}

// colours is one half of what "spectre colors" prints: the gradients or the names.
func colours(line string, half int) (*pix.Shot, error) {
	s, err := film("spectre colors")
	if err != nil {
		return nil, err
	}
	f := s.Frames[0]
	cut := 1
	for cut < f.H && !strings.HasPrefix(f.Sub(0, cut, f.W, 1).String(), "Colours") {
		cut++
	}
	if cut == f.H {
		return nil, fmt.Errorf("the names of the colours are missing")
	}
	if half == 0 {
		s.Frames[0] = f.Sub(0, 0, f.W, cut-1)
	} else {
		s.Frames[0] = f.Sub(0, cut, f.W, f.H-cut)
	}
	return window(line, full, 0, s), nil
}
