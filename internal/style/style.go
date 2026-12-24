// Package style rewrites text with Unicode's stock of letterlike characters and
// a few old ciphers. The result is ordinary text that can be pasted anywhere.
package style

import (
	"fmt"
	"math/rand"
	"strings"
	"unicode"

	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/col"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/grid"
)

// Style is one way of rewriting text.
type Style struct {
	Name, Group, About string
	F                  func(s string) string
}

// All lists the styles in display order.
func All() []*Style { return list }

// Find returns a style by name, or nil.
func Find(name string) *Style {
	n := strings.ToLower(strings.NewReplacer(" ", "-", "_", "-").Replace(name))
	for _, s := range list {
		if s.Name == n {
			return s
		}
	}
	return nil
}

// Apply rewrites s, or explains what is wrong with the name. Several styles can
// be chained with "+", as in "bold+underline".
func Apply(name, s string) (string, error) {
	for _, n := range strings.Split(name, "+") {
		st := Find(n)
		if st == nil {
			var names []string
			for _, x := range list {
				names = append(names, x.Name)
			}
			if m := col.Suggest(n, names); m != "" {
				return "", fmt.Errorf("no style called %q (did you mean %q?)", n, m)
			}
			return "", fmt.Errorf("no style called %q; run \"spectre styles\" to see them all", n)
		}
		s = st.F(s)
	}
	return s, nil
}

// alpha maps letters and digits to runs of characters; holes lists the letters
// Unicode keeps elsewhere.
func alpha(up, low, dig rune, holes string) func(string) string {
	hole := map[rune]rune{}
	h := []rune(holes)
	for i := 0; i+1 < len(h); i += 2 {
		hole[h[i]] = h[i+1]
	}
	return each(func(r rune) string {
		if v, ok := hole[r]; ok {
			return string(v)
		}
		switch {
		case r >= 'A' && r <= 'Z' && up != 0:
			return string(up + r - 'A')
		case r >= 'a' && r <= 'z' && low != 0:
			return string(low + r - 'a')
		case r >= '0' && r <= '9' && dig != 0:
			return string(dig + r - '0')
		}
		return string(r)
	})
}

func each(f func(r rune) string) func(string) string {
	return func(s string) string {
		var b strings.Builder
		for _, r := range s {
			b.WriteString(f(r))
		}
		return b.String()
	}
}

// swap replaces characters one for one.
func swap(from, to string) func(string) string {
	f, t := []rune(from), []rune(to)
	if len(f) != len(t) {
		panic("style: tables of different length: " + from)
	}
	m := map[rune]rune{}
	for i := range f {
		m[f[i]] = t[i]
	}
	return each(func(r rune) string {
		if v, ok := m[r]; ok {
			return string(v)
		}
		return string(r)
	})
}

// upper is swap for sets that only have capitals.
func upper(from, to string) func(string) string {
	f := swap(from, to)
	return func(s string) string { return f(strings.ToUpper(s)) }
}

// marks adds combining characters after every visible character.
func marks(m string) func(string) string {
	return each(func(r rune) string {
		if r == '\n' || unicode.Is(unicode.Mn, r) {
			return string(r)
		}
		return string(r) + m
	})
}

func lines(s string, f func(l string) string) string {
	l := strings.Split(s, "\n")
	for i := range l {
		l[i] = f(l[i])
	}
	return strings.Join(l, "\n")
}

func reverse(s string) string {
	r := []rune(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}

// words joins the codes of single characters, with sep between letters and gap
// between words.
func words(m map[rune]string, sep, gap string) func(string) string {
	return func(s string) string {
		return lines(s, func(l string) string {
			var out []string
			for _, w := range strings.Fields(l) {
				var o []string
				for _, r := range w {
					if c, ok := m[unicode.ToUpper(r)]; ok {
						o = append(o, c)
					} else {
						o = append(o, string(r))
					}
				}
				out = append(out, strings.Join(o, sep))
			}
			return strings.Join(out, gap)
		})
	}
}

func zalgo(n int) func(string) string {
	up := []rune("̍̎̄̅̿̑̆̐͒͗͑̇̈̊͂̓̈́͊͋͌̃̂̌͐̀́̋̏̒̓̔̽̉ͣͤͥͦͧͨͩͪͫͬͭͮͯ̾͛͆̚")
	mid := []rune("̴̵̶̷̸̡̢̛̀́̕͜͢͝͞͠͡")
	down := []rune("̖̗̘̙̜̝̞̟̠̤̥̦̩̪̫̬̭̮̯̰̱̲̳̹̺̻̼͇͈͉͍͎͓͔͕͖͙͚̣ͅ")
	return each(func(r rune) string {
		if r <= ' ' {
			return string(r)
		}
		b := string(r)
		for i := 0; i < n; i++ {
			b += string(up[rand.Intn(len(up))])
			if i%2 == 0 {
				b += string(down[rand.Intn(len(down))])
			}
			if i%3 == 2 {
				b += string(mid[rand.Intn(len(mid))])
			}
		}
		return b
	})
}

func between(sep string) func(string) string {
	return func(s string) string {
		return lines(s, func(l string) string {
			r := []rune(strings.TrimSpace(l))
			o := make([]string, len(r))
			for i := range r {
				o[i] = string(r[i])
			}
			return strings.Join(o, sep)
		})
	}
}

func around(a, b string) func(string) string {
	return func(s string) string {
		return lines(s, func(l string) string {
			if strings.TrimSpace(l) == "" {
				return l
			}
			return a + l + b
		})
	}
}

func encase(a, b string) func(string) string {
	return each(func(r rune) string {
		if unicode.IsSpace(r) {
			return string(r)
		}
		return a + string(r) + b
	})
}

var morse = map[rune]string{'A': ".-", 'B': "-...", 'C': "-.-.", 'D': "-..", 'E': ".", 'F': "..-.", 'G': "--.", 'H': "....", 'I': "..", 'J': ".---", 'K': "-.-", 'L': ".-..", 'M': "--",
	'N': "-.", 'O': "---", 'P': ".--.", 'Q': "--.-", 'R': ".-.", 'S': "...", 'T': "-", 'U': "..-", 'V': "...-", 'W': ".--", 'X': "-..-", 'Y': "-.--", 'Z': "--..",
	'0': "-----", '1': ".----", '2': "..---", '3': "...--", '4': "....-", '5': ".....", '6': "-....", '7': "--...", '8': "---..", '9': "----.",
	'.': ".-.-.-", ',': "--..--", '?': "..--..", '\'': ".----.", '!': "-.-.--", '/': "-..-.", '(': "-.--.", ')': "-.--.-", '&': ".-...", ':': "---...", ';': "-.-.-.", '=': "-...-", '+': ".-.-.", '-': "-....-", '"': ".-..-.", '@': ".--.-."}

var nato = map[rune]string{'A': "Alfa", 'B': "Bravo", 'C': "Charlie", 'D': "Delta", 'E': "Echo", 'F': "Foxtrot", 'G': "Golf", 'H': "Hotel", 'I': "India", 'J': "Juliett", 'K': "Kilo", 'L': "Lima", 'M': "Mike",
	'N': "November", 'O': "Oscar", 'P': "Papa", 'Q': "Quebec", 'R': "Romeo", 'S': "Sierra", 'T': "Tango", 'U': "Uniform", 'V': "Victor", 'W': "Whiskey", 'X': "X-ray", 'Y': "Yankee", 'Z': "Zulu",
	'0': "Zero", '1': "One", '2': "Two", '3': "Three", '4': "Four", '5': "Five", '6': "Six", '7': "Seven", '8': "Eight", '9': "Nine"}

func pig(s string) string {
	var b strings.Builder
	r := []rune(s)
	for i := 0; i < len(r); {
		if !unicode.IsLetter(r[i]) {
			b.WriteRune(r[i])
			i++
			continue
		}
		j := i
		for j < len(r) && (unicode.IsLetter(r[j]) || r[j] == '\'') {
			j++
		}
		w := string(r[i:j])
		i = j
		k := strings.IndexAny(strings.ToLower(w), "aeiou")
		if y := strings.IndexByte(strings.ToLower(w), 'y'); y > 0 && (k < 0 || y < k) {
			k = y
		}
		if k >= 1 && strings.HasPrefix(strings.ToLower(w[k-1:]), "qu") {
			k++
		}
		out := w + "way"
		if k > 0 {
			out = w[k:] + w[:k] + "ay"
		}
		if c := []rune(w); unicode.IsUpper(c[0]) && (len(c) == 1 || !unicode.IsUpper(c[1])) {
			o := []rune(strings.ToLower(out))
			o[0] = unicode.ToUpper(o[0])
			out = string(o)
		} else if w == strings.ToUpper(w) {
			out = strings.ToUpper(out)
		}
		b.WriteString(out)
	}
	return b.String()
}

func rot(n, m rune, lo, hi rune) func(rune) rune {
	return func(r rune) rune {
		if r >= lo && r <= hi {
			return lo + (r-lo+n)%m
		}
		return r
	}
}

func spelled(verb, sep string) func(string) string {
	return func(s string) string {
		var o []string
		for _, b := range []byte(s) {
			o = append(o, fmt.Sprintf(verb, b))
		}
		return strings.Join(o, sep)
	}
}

const (
	abc   = "abcdefghijklmnopqrstuvwxyz"
	ABC   = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	upDn  = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789.,?!'\"()[]{}<>&_;"
	upDnT = "ɐqɔpǝɟƃɥᴉɾʞlɯuodbɹsʇnʌʍxʎz∀ꓭƆᗡƎℲ⅁HIſꓘ⅂WNOԀꝹꓤS⊥∩ΛMX⅄Z0ƖᄅƐㄣϛ9ㄥ86˙'¿¡,„)(][}{><⅋‾؛"
)

var list = []*Style{
	{"bold", "letters", "serif bold", alpha(0x1D400, 0x1D41A, 0x1D7CE, "")},
	{"italic", "letters", "serif italic", alpha(0x1D434, 0x1D44E, 0, "hℎ")},
	{"bold-italic", "letters", "serif bold italic", alpha(0x1D468, 0x1D482, 0x1D7CE, "")},
	{"script", "letters", "handwriting", alpha(0x1D49C, 0x1D4B6, 0, "BℬEℰFℱHℋIℐLℒMℳRℛeℯgℊoℴ")},
	{"bold-script", "letters", "bold handwriting", alpha(0x1D4D0, 0x1D4EA, 0, "")},
	{"fraktur", "letters", "blackletter", alpha(0x1D504, 0x1D51E, 0, "CℭHℌIℑRℜZℨ")},
	{"bold-fraktur", "letters", "bold blackletter", alpha(0x1D56C, 0x1D586, 0, "")},
	{"double-struck", "letters", "blackboard bold", alpha(0x1D538, 0x1D552, 0x1D7D8, "CℂHℍNℕPℙQℚRℝZℤ")},
	{"sans", "letters", "sans serif", alpha(0x1D5A0, 0x1D5BA, 0x1D7E2, "")},
	{"sans-bold", "letters", "sans serif bold", alpha(0x1D5D4, 0x1D5EE, 0x1D7EC, "")},
	{"sans-italic", "letters", "sans serif italic", alpha(0x1D608, 0x1D622, 0, "")},
	{"sans-bold-italic", "letters", "sans serif bold italic", alpha(0x1D63C, 0x1D656, 0, "")},
	{"monospace", "letters", "typewriter", alpha(0x1D670, 0x1D68A, 0x1D7F6, "")},
	{"fullwidth", "letters", "double-width letters", each(func(r rune) string {
		if r == ' ' {
			return "　"
		}
		if r > ' ' && r < 127 {
			return string(r + 0xFEE0)
		}
		return string(r)
	})},
	{"small-caps", "letters", "small capitals", swap(abc, "ᴀʙᴄᴅᴇꜰɢʜɪᴊᴋʟᴍɴᴏᴘꞯʀꜱᴛᴜᴠᴡxʏᴢ")},
	{"superscript", "letters", "raised", swap(abc+"ABDEGHIJKLMNOPRTUVW0123456789+-=()", "ᵃᵇᶜᵈᵉᶠᵍʰⁱʲᵏˡᵐⁿᵒᵖᑫʳˢᵗᵘᵛʷˣʸᶻᴬᴮᴰᴱᴳᴴᴵᴶᴷᴸᴹᴺᴼᴾᴿᵀᵁⱽᵂ⁰¹²³⁴⁵⁶⁷⁸⁹⁺⁻⁼⁽⁾")},
	{"subscript", "letters", "lowered, where Unicode has the letter", swap("aehijklmnoprstuvx0123456789+-=()", "ₐₑₕᵢⱼₖₗₘₙₒₚᵣₛₜᵤᵥₓ₀₁₂₃₄₅₆₇₈₉₊₋₌₍₎")},
	{"circled", "badges", "letters in circles", alpha(0x24B6, 0x24D0, 0, "0⓪1①2②3③4④5⑤6⑥7⑦8⑧9⑨")},
	{"circled-dark", "badges", "white on black circles", func(s string) string {
		return alpha(0x1F150, 0, 0, "0⓿1❶2❷3❸4❹5❺6❻7❼8❽9❾")(strings.ToUpper(s))
	}},
	{"squared", "badges", "letters in squares", func(s string) string { return alpha(0x1F130, 0, 0, "")(strings.ToUpper(s)) }},
	{"squared-dark", "badges", "white on black squares", func(s string) string { return alpha(0x1F170, 0, 0, "")(strings.ToUpper(s)) }},
	{"parenthesised", "badges", "letters in brackets", alpha(0x1F110, 0x249C, 0, "1⑴2⑵3⑶4⑷5⑸6⑹7⑺8⑻9⑼")},
	{"flags", "badges", "regional indicator letters", func(s string) string {
		return each(func(r rune) string {
			if r >= 'A' && r <= 'Z' { // a zero-width space stops pairs turning into flags
				return string(0x1F1E6+r-'A') + "\u200b"
			}
			return string(r)
		})(strings.ToUpper(s))
	}},
	{"keycaps", "badges", "[k][e][y][s]", encase("[", "]")},
	{"boxed", "badges", "combining boxes", marks("\u20DE")},
	{"ringed", "badges", "combining circles", marks("\u20DD")},
	{"underline", "lines", "line below", marks("\u0332")},
	{"double-underline", "lines", "two lines below", marks("\u0333")},
	{"overline", "lines", "line above", marks("\u0305")},
	{"strike", "lines", "line through", marks("\u0336")},
	{"slash", "lines", "slash through", marks("\u0338")},
	{"wavy", "lines", "wavy line below", marks("\u0330")},
	{"dotted", "lines", "dots below", marks("\u0323")},
	{"arrows", "lines", "arrows below", marks("\u0362")},
	{"zalgo-mild", "lines", "slightly cursed", zalgo(2)},
	{"zalgo", "lines", "cursed", zalgo(6)},
	{"zalgo-max", "lines", "it comes", zalgo(14)},
	{"upside-down", "tricks", "reads the other way up", func(s string) string {
		l := strings.Split(swap(upDn, upDnT)(s), "\n")
		for i := range l {
			l[i] = reverse(l[i])
		}
		for i, j := 0, len(l)-1; i < j; i, j = i+1, j-1 {
			l[i], l[j] = l[j], l[i]
		}
		return strings.Join(l, "\n")
	}},
	{"mirror", "tricks", "for reading in a mirror", func(s string) string {
		return lines(s, func(l string) string {
			return reverse(swap("abcdefghjkpqrstyzBCDEFGJKLNPQRSZ()[]{}<>/\\1234567?", "ɒdɔbɘʇϱʜįʞqpɿƨƚʏƹᙠƆᗡƎᖷӘႱᐴ⅃ИꟼỌЯƧƸ)(][}{><\\/߁ςƐμटმ\u0662⸮")(l))
		})
	}},
	{"reverse", "tricks", "back to front", func(s string) string { return lines(s, reverse) }},
	{"leet", "tricks", "h4x0r", swap("aeiostAEIOST", "431057431057")},
	{"hacker", "tricks", "Cyrillic and Greek stand-ins", swap(ABC+abc, "ДБСDЄFGНІJКLМИОРQЯЅТЦVЩХҰZаъсԁёfgнїјкlмпорqгѕтцvшхуz")},
	{"greek", "tricks", "Greek lookalikes", swap(ABC+abc, "ΑΒϹΔΕϜGΗΙJΚΛΜΝΟΡQΓΣΤΥVΩΧΨΖαβςδεϝgηιjκλμνορqγστυvωχψζ")},
	{"runes", "tricks", "Elder Futhark", upper(ABC, "ᚨᛒᚲᛞᛖᚠᚷᚺᛁᛃᚲᛚᛗᚾᛟᛈᛩᚱᛊᛏᚢᚹᚹᛪᛃᛉ")},
	{"currency", "tricks", "letters worth money", swap(ABC+abc, "₳฿₵ĐɆ₣₲ⱧłJ₭Ⱡ₥₦Ø₱QⱤ₴₮ɄV₩ӾɎⱫ₳฿₵đɇ₣₲ⱨłj₭ⱡ₥₦ø₱qɽ₴₮ʉv₩ӿɏⱬ")},
	{"faux-asian", "tricks", "blocky brush strokes", upper(ABC, "卂乃匚ᗪ乇千Ꮆ卄丨ﾌҜㄥ爪几ㄖ卩Ɋ尺丂ㄒㄩᐯ山乂ㄚ乙")},
	{"accents", "tricks", "ẗöö mücḧ", swap(ABC+abc, "ÄḄĊḊËḞĠḦÏĴḲḶṀṄÖṖQṘṠṪÜṼẄẌŸŻäḅċḋëḟġḧïĵḳḷṁṅöṗqṙṡẗüṽẅẍÿż")},
	{"spaced", "tricks", "w i d e", between(" ")},
	{"dots", "tricks", "w·i·d·e", between("·")},
	{"hearts", "tricks", "l♥i♥k♥e", between("♥")},
	{"sparkles", "tricks", "✧･ﾟ: *✧ text ✧*:･ﾟ✧", around("✧･ﾟ: *✧･ﾟ:* ", " *:･ﾟ✧*:･ﾟ✧")},
	{"stars", "tricks", "★·.·´¯`·.·★ text", around("★·.·´¯`·.·★ ", " ★·.·´¯`·.·★")},
	{"waves", "tricks", "·.¸¸.·´¯`·.¸¸.·", around("·.¸¸.·´¯`·.¸¸.· ", " ·.¸¸.·´¯`·.¸¸.·")},
	{"brackets", "tricks", "【text】", around("【", "】")},
	{"morse", "codes", "dots and dashes", words(morse, " ", " / ")},
	{"nato", "codes", "spelling alphabet", words(nato, " ", "  ")},
	{"braille", "codes", "six-dot braille", func(s string) string {
		const cells = "⠁⠃⠉⠙⠑⠋⠛⠓⠊⠚⠅⠇⠍⠝⠕⠏⠟⠗⠎⠞⠥⠧⠺⠭⠽⠵"
		c := []rune(cells)
		num := false
		var b strings.Builder
		for _, r := range s {
			if r >= '0' && r <= '9' {
				if !num {
					b.WriteRune('⠼')
				}
				num = true
				b.WriteRune(c[(r-'0'+9)%10])
				continue
			}
			if num && r >= 'a' && r <= 'j' {
				b.WriteRune('⠰')
			}
			num = false
			switch {
			case r >= 'A' && r <= 'Z':
				b.WriteRune('⠠')
				b.WriteRune(c[r-'A'])
			case r >= 'a' && r <= 'z':
				b.WriteRune(c[r-'a'])
			default:
				b.WriteString(swap(" ,;:.!?'-", "⠀⠂⠆⠒⠲⠖⠦⠄⠤")(string(r)))
			}
		}
		return b.String()
	}},
	{"binary", "codes", "ones and zeros", spelled("%08b", " ")},
	{"octal", "codes", "base eight", spelled("%03o", " ")},
	{"decimal", "codes", "byte values", spelled("%d", " ")},
	{"hex", "codes", "base sixteen", spelled("%02x", " ")},
	{"rot13", "codes", "turn the alphabet halfway round", each(func(r rune) string {
		return string(rot(13, 26, 'a', 'z')(rot(13, 26, 'A', 'Z')(r)))
	})},
	{"rot47", "codes", "rot13 for every printable character", each(func(r rune) string { return string(rot(47, 94, '!', '~')(r)) })},
	{"atbash", "codes", "alphabet back to front", each(func(r rune) string {
		switch {
		case r >= 'a' && r <= 'z':
			return string('a' + 'z' - r)
		case r >= 'A' && r <= 'Z':
			return string('A' + 'Z' - r)
		}
		return string(r)
	})},
	{"pig-latin", "codes", "igpay atinlay", pig},
	{"upper", "case", "CAPITALS", strings.ToUpper},
	{"lower", "case", "small letters", strings.ToLower},
	{"spongebob", "case", "mOcKiNg", func(s string) string {
		n := 0
		return each(func(r rune) string {
			if !unicode.IsLetter(r) {
				return string(r)
			}
			if n++; n%2 == 1 {
				return string(unicode.ToLower(r))
			}
			return string(unicode.ToUpper(r))
		})(s)
	}},
	{"kebab", "case", "words-with-dashes", func(s string) string { return strings.ToLower(strings.Join(strings.Fields(s), "-")) }},
	{"snake", "case", "words_with_underscores", func(s string) string { return strings.ToLower(strings.Join(strings.Fields(s), "_")) }},
	{"clap", "case", "loud 👏 and 👏 clear", func(s string) string {
		return lines(s, func(l string) string { return strings.Join(strings.Fields(l), " 👏 ") })
	}},
}

// Width is the number of columns the styled text takes.
func Width(s string) int { return grid.StringWidth(s) }
