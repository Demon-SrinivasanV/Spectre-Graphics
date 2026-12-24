package app

import (
	"fmt"
	"sort"
	"strings"

	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/grid"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/pix"
)

func init() {
	commands = []*command{
		{name: "text", args: "TEXT…", about: "write text in big letters (the word \"text\" may be left out)", group: "create", opts: "text color decoration motion output", run: (*ctx).cmdText, also: []string{"write", "banner"},
			examples: []string{"spectre Hello world", "spectre -f slant -c sunset \"Hello world\"", "spectre -c fire -m vertical -p letter Hot", "spectre \"{red}Stop{/} {green}Go{/}\"", "spectre -f doom --shadow --box=double Doom", "date +%H:%M | spectre -f future"}},
		{name: "studio", args: "[TEXT…]", about: "design interactively, with live preview", group: "create", opts: "text color decoration motion", run: (*ctx).cmdStudio, also: []string{"edit", "design"},
			examples: []string{"spectre", "spectre studio -f ansi-shadow My project"}},
		{name: "art", args: "[NAME|WORDS…]", about: "show drawings, sprites, logos and computed pictures", group: "create", opts: "text color decoration motion output", run: (*ctx).cmdArt, also: []string{"gallery", "arts"},
			examples: []string{"spectre art", "spectre art rocket", "spectre art dragon skull castle", "spectre art computed:mandelbrot --size fit", "spectre art ghost -x haunt", "spectre art debian -c rainbow -m diagonal -a"}},
		{name: "image", args: "FILE…", about: "turn a picture or GIF into characters", group: "create", opts: "picture text color decoration output", run: (*ctx).cmdImage, also: []string{"img", "picture", "photo"},
			examples: []string{"spectre image photo.jpg", "spectre image photo.jpg --mode ascii --ramp long", "spectre image cat.gif --width 60", "spectre image photo.jpg --palette gameboy --dither bayer", "spectre image photo.jpg --mode braille --contrast 0.5"}},
		{name: "say", args: "TEXT…", about: "let a drawing speak", group: "create", opts: "say color decoration motion output", run: (*ctx).cmdSay,
			examples: []string{"spectre say Boo!", "fortune | spectre say --who dragon", "spectre say --who cat --bubble think --side right \"Feed me\""}},
		{name: "box", args: "TEXT…", about: "put a frame around text", group: "create", opts: "decoration color motion output", run: (*ctx).cmdBox, also: []string{"boxes", "frame"},
			examples: []string{"spectre box", "spectre box --box=double --title Note \"Back in five minutes\"", "ls | spectre box --box=window --title Files"}},
		{name: "rule", args: "[STYLE] [TITLE…]", about: "draw a dividing line", group: "create", opts: "color motion output", run: (*ctx).cmdRule, also: []string{"line", "divider"},
			examples: []string{"spectre rule", "spectre rule wave", "spectre rule heavy Results -c sunset"}},
		{name: "style", args: "[NAME] [TEXT…]", about: "restyle text with Unicode letters to paste anywhere", group: "create", opts: "color output", run: (*ctx).cmdStyle, also: []string{"styles"},
			examples: []string{"spectre styles", "spectre style script Hello", "spectre style bold+underline Hello"}},

		{name: "play", args: "[SCENE…]", about: "play moving scenes", group: "move", opts: "play color motion output", run: (*ctx).cmdPlay, also: []string{"scenes", "anim", "animate"},
			examples: []string{"spectre play", "spectre play donut", "spectre play fire --secs 10", "spectre play --shuffle --every 30", "spectre play matrix -o matrix.gif --secs 4"}},
		{name: "fx", args: "[EFFECTS] [TEXT…]", about: "bring text to life with effects", group: "move", opts: "motion text color decoration output", run: (*ctx).cmdFx, also: []string{"effects", "effect"},
			examples: []string{"spectre fx", "spectre fx decrypt Top secret", "spectre fx type,neon,burn Goodbye", "spectre fx fire Hot -o hot.gif", "spectre fx all"}},
		{name: "spin", args: "[NAME] [LABEL] [-- COMMAND…]", about: "show a spinner, or keep one turning while a command runs", group: "move", opts: "color output", run: (*ctx).cmdSpin, also: []string{"spinner", "spinners"},
			examples: []string{"spectre spin", "spectre spin dots Thinking", "spectre spin moon Building -- make -j4", "spectre spin moon Building -o moon.gif"}},
		{name: "clock", args: "", about: "a big clock", group: "move", opts: "clock text color decoration", run: (*ctx).cmdClock,
			examples: []string{"spectre clock", "spectre clock --12h --no-seconds -f doom", "spectre clock --zone Asia/Tokyo"}},
		{name: "timer", args: "TIME [MESSAGE…]", about: "count down", group: "move", opts: "clock text color", live: true, run: (*ctx).cmdTimer, also: []string{"countdown"},
			examples: []string{"spectre timer 5m Tea is ready", "spectre timer 1:30"}},
		{name: "stopwatch", args: "", about: "count up, with laps", group: "move", opts: "text color", live: true, run: (*ctx).cmdStopwatch},

		{name: "fonts", args: "[WORDS…]", about: "browse and search the fonts", group: "find", opts: "catalog output", run: (*ctx).cmdFonts, also: []string{"font"},
			examples: []string{"spectre fonts", "spectre fonts gothic", "spectre fonts tag:3d figlet --text Boo", "spectre fonts --system", "spectre fonts --list tdf"}},
		{name: "colors", args: "[NAME|PAINT]", about: "show gradients and colours", group: "find", opts: "output", run: (*ctx).cmdColors, also: []string{"colours", "gradients", "gradient", "palette"},
			examples: []string{"spectre colors", "spectre colors neon", "spectre colors red,gold,#08f"}},
		{name: "maps", args: "[TEXT…]", about: "show the ways colours can run across letters", group: "find", opts: "color text", run: (*ctx).cmdMaps, also: []string{"map", "patterns"},
			examples: []string{"spectre maps", "spectre maps -c sunset Hello"}},
		{name: "looks", args: "[NAME] [TEXT…]", about: "show the ready-made looks", group: "find", opts: "output", run: (*ctx).cmdLooks, also: []string{"look", "presets", "themes"},
			examples: []string{"spectre looks", "spectre looks gold Winner", "spectre -l gold Winner"}},
		{name: "info", args: "[NAME]", about: "details about a font, drawing, scene, effect or gradient", group: "find", opts: "", run: (*ctx).cmdInfo, also: []string{"about"},
			examples: []string{"spectre info", "spectre info slant"}},
		{name: "random", args: "[TEXT…]", about: "surprise me", group: "find", opts: "output", run: (*ctx).cmdRandom, also: []string{"surprise", "lucky"},
			examples: []string{"spectre random", "spectre random Friday"}},
		{name: "demo", args: "[NAME]", about: "a guided tour", group: "find", opts: "", live: true, run: (*ctx).cmdDemo, also: []string{"tour"}},

		{name: "paint", args: "[FILE]", about: "colour the output of other programs", group: "tools", opts: "color motion view output", run: (*ctx).cmdPaint, also: []string{"lolcat", "color"},
			examples: []string{"ls -l | spectre paint", "git log | spectre paint -c ocean -m horizontal", "tail -f log | spectre paint --stream"}},
		{name: "view", args: "FILE…", about: "show ANSI art (ans, nfo, diz, bin, xb, adf, tnd, pcb) and asciinema recordings", group: "tools", opts: "view color motion output", run: (*ctx).cmdView, also: []string{"cat", "ansi"},
			examples: []string{"spectre view art.ans", "spectre view art.ans --baud 9600", "spectre view art.ans -o art.png", "spectre view session.cast --speed 2"}},
		{name: "convert", args: "FONT [FILE]", about: "write any font as a FIGlet font, at any size", group: "tools", opts: "text output", files: true, run: (*ctx).cmdConvert,
			examples: []string{"spectre convert pacifico pacifico.flf --rows 8", "spectre convert my.ttf my.flf --mode ascii"}},
		{name: "config", args: "[set|unset|path]", about: "keep your favourite options", group: "tools", opts: "", run: (*ctx).cmdConfig, also: []string{"settings"},
			examples: []string{"spectre config set font slant", "spectre config set color sunset", "spectre config unset font"}},
		{name: "doctor", args: "", about: "check what this terminal can show", group: "tools", opts: "", run: (*ctx).cmdDoctor, also: []string{"check"}},
		{name: "completion", args: "SHELL", about: "tab completion for bash, zsh, fish or powershell", group: "tools", opts: "", run: (*ctx).cmdCompletion,
			examples: []string{"eval \"$(spectre completion bash)\"", "eval \"$(spectre completion zsh)\"", "spectre completion fish > ~/.config/fish/completions/spectre.fish", "spectre completion powershell | Out-String | Invoke-Expression"}},
		{name: "credits", args: "", about: "the people and licences behind the fonts and art", group: "tools", opts: "", run: (*ctx).cmdCredits, also: []string{"licenses", "licences"}},
		{name: "version", args: "", about: "print the version", group: "tools", opts: "", run: (*ctx).cmdVersion},
		{name: "help", args: "[COMMAND|options|colors|markup|files|fonts]", about: "explain a command or a topic", group: "tools", opts: "", run: (*ctx).help},
		{name: "complete", group: "", run: (*ctx).cmdComplete},
	}
}

var optGroups = [][2]string{
	{"text", "Text"}, {"color", "Colour"}, {"decoration", "Decoration"}, {"motion", "Motion"}, {"picture", "Pictures"}, {"say", "Speech"},
	{"play", "Scenes"}, {"clock", "Clock"}, {"view", "Viewing"}, {"catalog", "Catalogue"}, {"output", "Output"},
}

func (c *ctx) help(args []string) error {
	if len(args) == 0 {
		return c.helpMain()
	}
	switch args[0] {
	case "options", "all":
		for _, g := range optGroups {
			c.helpOpts(g[0], g[1])
		}
		return nil
	case "markup":
		return c.topic("Markup", markupHelp)
	case "colors", "colours", "color", "colour":
		return c.topic("Colour", colorHelp)
	case "files", "formats", "export":
		c.heading("Files", "name one with -o, and the ending decides the format")
		for _, f := range pix.Formats() {
			k := ""
			if f.Moves {
				k = "moves"
			}
			c.p("  %s %s %s\n", c.ink(pad(f.Name, 9), inkName), c.ink(pad(k, 6), inkWarm), c.ink(f.About, inkSoft))
		}
		c.p("\n")
		return c.topic("", filesHelp)
	case "fonts", "font":
		return c.topic("Fonts", fontsHelp)
	}
	k := findCommand(args[0])
	if k == nil || k.group == "" {
		return unknown("command or help topic", args[0], commandNames())
	}
	return c.explain(k)
}

// explain prints the page of one command.
func (c *ctx) explain(k *command) error {
	c.p("%s\n\n  %s %s\n\n", c.ink(strings.ToUpper(k.about[:1])+k.about[1:]+".", inkTitle, grid.Bold), c.ink("spectre "+k.name, inkName, grid.Bold), k.args)
	if len(k.also) > 0 {
		c.p("  %s\n\n", c.ink("also: "+strings.Join(k.also, ", "), inkSoft))
	}
	for i, e := range k.examples {
		if i == 0 {
			c.p("%s\n", c.ink("Examples", inkWarm))
		}
		c.p("  %s\n", c.ink(e, inkGood))
	}
	if len(k.examples) > 0 {
		c.p("\n")
	}
	for _, g := range optGroups {
		for _, w := range strings.Fields(k.opts) {
			if w == g[0] {
				c.helpOpts(g[0], g[1])
			}
		}
	}
	return nil
}

func commandNames() []string {
	var o []string
	for _, k := range commands {
		if k.group != "" {
			o = append(o, k.name)
		}
	}
	return o
}

func (c *ctx) helpOpts(group, title string) {
	c.p("%s\n", c.ink(title, inkWarm))
	for _, o := range options {
		if o.group != group {
			continue
		}
		n := "    --" + o.name
		if o.short != "" {
			n = "-" + o.short + ", --" + o.name
		}
		switch {
		case o.optional():
			n += "[=" + strings.Trim(o.arg, "[]") + "]"
		case o.arg != "":
			n += " " + o.arg
		}
		c.p("  %s ", c.ink(pad(n, 25), inkName))
		c.wrapped(o.about, 28)
	}
	c.p("\n")
}

// wrapped prints a description, continuing below itself.
func (c *ctx) wrapped(s string, indent int) {
	w := max(20, min(c.w, 110)-indent-1)
	line := ""
	for _, f := range strings.Fields(s) {
		if line != "" && grid.StringWidth(line)+1+grid.StringWidth(f) > w {
			c.p("%s\n%s", c.ink(line, inkSoft), strings.Repeat(" ", indent))
			line = ""
		}
		if line != "" {
			line += " "
		}
		line += f
	}
	c.p("%s\n", c.ink(line, inkSoft))
}

func (c *ctx) helpMain() error {
	d, s := *c, fresh()
	d.set = s
	s.fonts, s.paintMap = "calvin-s", nil
	if c.ascii {
		s.fonts = "small"
	}
	if p, err := d.banner("SPECTRE"); err == nil {
		if err := d.print(p.at(0)); err != nil {
			return err
		}
	}
	c.p("%s\n\n", c.ink("Graphics "+Version+" · text, art and animation for the terminal", inkSoft))
	c.p("  %s %s\n  %s %s\n\n", c.ink("spectre", inkName, grid.Bold), "TEXT…  [options]", c.ink("spectre", inkName, grid.Bold), "COMMAND …")
	for _, g := range [][2]string{{"create", "Create"}, {"move", "Set in motion"}, {"find", "Discover"}, {"tools", "Tools"}} {
		c.p("%s\n", c.ink(g[1], inkWarm))
		for _, k := range commands {
			if k.group == g[0] {
				c.p("  %s ", c.ink(pad(k.name, 11), inkName))
				c.wrapped(k.about, 14)
			}
		}
		c.p("\n")
	}
	c.p("%s\n", c.ink("Try", inkWarm))
	for _, e := range []string{"spectre Hello", "spectre -f slant -c sunset Hello", "spectre -l neon Open", "spectre fx decrypt Top secret", "spectre play aquarium", "spectre demo"} {
		c.p("  %s\n", c.ink(e, inkGood))
	}
	c.p("\n%s\n", c.ink("spectre help COMMAND explains one command; spectre help options lists every option.", inkSoft))
	return nil
}

func (c *ctx) topic(title, text string) error {
	if title != "" {
		c.heading(title, "")
	}
	for _, l := range strings.Split(strings.Trim(text, "\n"), "\n") {
		ink := inkSoft
		if strings.HasPrefix(l, "  ") {
			ink = inkGood
		}
		if l == "" {
			c.p("\n")
			continue
		}
		c.p("%s\n", c.ink(l, ink))
	}
	return nil
}

const markupHelp = `
Tags in braces colour part of a text. {/} ends the latest one.

  spectre "{red}Stop{/} and {green}go{/}"
  spectre "{ocean}cool{/} {inferno}hot{/}"
  spectre "{bold}loud{/} {red bold underline}several at once{/}"
  spectre "{bg:navy}{yellow}on blue{/}{/}"
  spectre "{font:slant}two{/} {font:doom}fonts{/}"

Any colour, gradient or attribute (bold dim italic underline blink reverse
strike) works as a tag. {{ is a literal brace. \n starts a new line.
--raw switches all of this off.

Single letters can be coloured without tags:

  spectre --chars "a=red,xyz=gold,!=#f0f" "amazing xyz!"
`

const colorHelp = `
-c takes a gradient, a colour, or a list of colours to blend.

  spectre -c sunset Hello
  spectre -c "#ff8800" Hello
  spectre -c red,gold,white Hello
  spectre -c red,white,blue:hard Hello      bands instead of a blend
  spectre -c sunset:reverse Hello           back to front

-m says how the colours run across the letters.

  spectre -c fire -m vertical Hello         streaks top to bottom
  spectre -c ocean -m diagonal Hello        corner to corner
  spectre -c rainbow -m letter Hello        one colour per letter
  spectre -c pride -m word "one per word"
  spectre -c lava -m plasma Hello

-p starts the colours over for every letter, word or line, so each letter can
carry the whole gradient.

  spectre -c rainbow -m vertical -p letter Hello

-a sets the colours in motion; they stream through the letters.

  spectre -c neon -a Hello
  spectre -c fire -m flames -a=0.8 Hello

-b colours the background, --chars and {tags} colour single letters, --fine
doubles the vertical resolution inside solid blocks.
`

const filesHelp = `
  spectre -c gold Winner -o winner.png
  spectre fx fire Hot -o hot.gif
  spectre play donut --secs 6 -o donut.svg
  spectre -f slant Hello -o banner.go       source code for your own program
  spectre Hello --as html > hello.html

--zoom sets the size of pictures, --bg their background (none is see-through),
--fps and --secs the smoothness and length of animations, --loops how often
they repeat.
`

const fontsHelp = `
  spectre fonts                             overview and search words
  spectre fonts gothic --text Dracula       every match, with your own words
  spectre -f NAME text                      by name; the start is enough
  spectre -f tdf:NAME text                  when several kinds share a name
  spectre -f ./file.ttf text                from a file
  spectre -f big,doom,slant Ransom          a different font for every letter

Files can be flf, tlf, tdf, bdf, psf, hex, jhf, svg fonts, ttf, otf and ttc.
Put them in the folder "fonts" next to your settings (spectre config path) to
use them by name.

Every font can be resized:

  spectre -s 2 Hello                        twice as large; also 1.5 or 50%
  spectre --rows 12 -f pacifico Hello       exact height for scalable fonts
  spectre -s fit Hello                      as wide as the window

Scalable fonts can be drawn in several ways: --mode half, smooth, quad,
sextant, octant, braille, shade, ascii, contour, heavy, double …
`

// ---- completion ------------------------------------------------------------------------------

func (c *ctx) cmdCompletion(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("which shell? bash, zsh, fish or powershell")
	}
	switch args[0] {
	case "bash":
		c.p("%s", bashCompletion)
	case "zsh":
		c.p("%s", zshCompletion)
	case "fish":
		c.p("%s", fishCompletion)
	case "powershell", "pwsh":
		c.p("%s", psCompletion)
	default:
		return unknown("shell", args[0], []string{"bash", "zsh", "fish", "powershell"})
	}
	return nil
}

// Bash 3, which macOS still has, joins the words when IFS is set too early. All versions
// replace only what follows the sign in --font=slant.
const bashCompletion = `_spectre() {
  local me=spectre cur=${COMP_WORDS[COMP_CWORD]} out
  command -v spectre >/dev/null || me=$1
  out=$("$me" complete -- "${COMP_WORDS[@]:1:COMP_CWORD}" 2>/dev/null)
  local IFS=$'\n'
  COMPREPLY=(${out//"${cur%%=*}="/})
}
complete -o default -F _spectre spectre
`

const zshCompletion = `#compdef spectre
_spectre() {
  local me=spectre
  local -a out
  (( $+commands[spectre] )) || me=${~words[1]}
  out=("${(@f)$($me complete -- "${(@)words[2,CURRENT]}" 2>/dev/null)}")
  if [[ ${#out} -gt 0 && -n "${out[1]}" ]]; then compadd -a out; else _files; fi
}
if [ "$funcstack[1]" = "_spectre" ]; then
  _spectre "$@"
else
  (( $+functions[compdef] )) || { autoload -Uz compinit && compinit -i; }
  compdef _spectre spectre
fi
`

const fishCompletion = `complete -c spectre -a '(spectre complete -- (commandline -opc)[2..-1] (commandline -ct) 2>/dev/null)'
`

// Version 5 of PowerShell swallows empty words, hence the quotes.
const psCompletion = `Register-ArgumentCompleter -Native -CommandName spectre -ScriptBlock {
  param($word, $ast, $cursor)
  $words = @($ast.CommandElements | Select-Object -Skip 1 | Where-Object { $_.Extent.StartOffset -lt $cursor } | ForEach-Object {
    $w = if ($_ -is [System.Management.Automation.Language.StringConstantExpressionAst]) { $_.Value } else { "$_" }
    if ($w) { $w } else { '""' }
  })
  if ($word -eq '') { $words += '""' }
  & $ast.GetCommandName() complete -- @words 2>$null | ForEach-Object { [System.Management.Automation.CompletionResult]::new($_) }
}
`

// cmdComplete answers the shell: the last word is the one being typed.
func (c *ctx) cmdComplete(args []string) error {
	if len(args) == 0 {
		args = []string{""}
	}
	cur, before := args[len(args)-1], args[:len(args)-1]
	prefix := ""
	if k, _, has := strings.Cut(cur, "="); has && strings.HasPrefix(k, "--") {
		prefix = k + "="
	}
	// An opening quote does not belong to the word.
	if v := cur[len(prefix):]; strings.HasPrefix(v, `"`) || strings.HasPrefix(v, "'") {
		cur = prefix + strings.Trim(v, v[:1])
	}
	for _, w := range before {
		if w == "--" { // text, or the words of another program
			return nil
		}
	}
	find := func(word string) *opt {
		name := strings.TrimLeft(word, "-")
		if s := spelled[name]; s != "" {
			name = s
		}
		return findOpt(name, len(word) == 2)
	}
	// What is being typed may be the value of an option. Bash hands over --font=sla as three
	// words and wants back only what follows the sign.
	n, name := len(before), strings.TrimSuffix(prefix, "=")
	if name != "" {
	} else if cur == "=" && n > 0 {
		name, cur = before[n-1], ""
	} else if n > 1 && before[n-1] == "=" {
		name = before[n-2]
	} else if n > 0 && strings.HasPrefix(before[n-1], "-") {
		if o := find(before[n-1]); o != nil && o.arg != "" && !o.optional() {
			name = before[n-1]
		}
	}
	verb, first := (*command)(nil), true // whether the next word is the first one, apart from options
	for i := 0; i < n && first; i++ {
		o := find(before[i])
		switch {
		case !strings.HasPrefix(before[i], "-"):
			verb, first = findCommand(before[i]), false
		case i+1 < n && before[i+1] == "=":
			i += 2
		case o != nil && o.arg != "" && !o.optional():
			i++
		}
	}
	var from []string
	switch {
	case name != "":
		if o := find(name); o != nil && o.vals != nil {
			from = o.vals()
		}
	case strings.HasPrefix(cur, "-"):
		for _, o := range options {
			if verb != nil && verb.opts != "" && !strings.Contains(verb.opts+" output", o.group) {
				continue
			}
			from = append(from, "--"+o.name)
		}
	case first:
		from = commandNames()
	case verb != nil:
		switch verb.name {
		case "art":
			from = artNames()
		case "play":
			from = append(sceneNames(), "all", "random")
		case "fx":
			from = append(fxNames(), "all")
		case "style":
			from = styleNames()
		case "spin":
			from = spinNames()
		case "looks":
			from = lookNames()
		case "colors":
			from = gradientNames()
		case "info", "convert":
			from = fontNames()
		case "help":
			from = append(commandNames(), "options", "markup", "colors", "files", "fonts")
		case "rule":
			from = sorted(rules)
		case "completion":
			from = []string{"bash", "zsh", "fish", "powershell"}
		case "config":
			from = []string{"set", "unset", "path"}
		}
	}
	var o []string
	for _, f := range from {
		if f = prefix + f; strings.HasPrefix(f, cur) {
			o = append(o, f)
		}
	}
	sort.Strings(o)
	for i, l := range o {
		if i == 0 || l != o[i-1] {
			c.p("%s\n", l)
		}
	}
	return nil
}
