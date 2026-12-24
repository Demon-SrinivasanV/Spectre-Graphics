package app

import (
	"fmt"
	"strings"
)

// Look is a named bundle of options.
type Look struct {
	Name, About, Args string
	Own               bool // from the user's settings file
}

// Built-in looks. They are ordinary command lines, so "spectre looks NAME"
// doubles as a set of worked examples.
var builtin = []Look{
	{"ghost", "the house style: pale letters over a violet shadow", "-f ansi-shadow -c spectre --map vertical --shadow 2,1,░,#2a2050", false},
	{"synthwave", "chrome sunset over a pink horizon", "-f ansi-shadow -c #fff3b0,#ff9a5a,#ff3a9a,#8a2be2 --map vertical --reflect 0.7 --fine", false},
	{"neon", "glowing glass tubes", "-f ems-nixish --rows 9 --mode quad -c neon --glow 2 --map horizontal", false},
	{"chrome", "polished metal with a horizon in it", "-f ansi-regular -c chrome --map vertical --fine", false},
	{"gold", "cast bullion", "-f delta-corps-priest-1 -c gold --map diagonal", false},
	{"money", "all about the green", "-f big-money-ne -c #d8f8c8,#4ab84a,#1f7a34 --map vertical", false},
	{"bullion", "gold bars with deep sides", "-f ansi-regular -c gold --map vertical --extrude 4", false},
	{"inferno", "flames climbing through every stroke", "-f bloody -c inferno-hot --map flames -a 0.6", false},
	{"blood", "dripping", "-f bloody -c #ff3a3a,#8a0000,#3a0000 --map vertical", false},
	{"glacier", "carved from ice", "-f delta-corps-priest-1 -c ice --map antidiagonal", false},
	{"matrix", "follow the white rabbit", "-f ansi-regular -c matrix --map rain -a", false},
	{"hacker", "green phosphor in a terminal window", "-f future -c phosphor --box window --title root@spectre --pad 2,1 --box-color #2a5a2a", false},
	{"arcade", "insert coin", "-f press-start-2p -c arcade --per letter --map vertical --shadow 1,1", false},
	{"pixel", "eight bits of joy", "-f silkscreen-bold -c pico8 --map letter --shadow 1,1,█,#1d2b53", false},
	{"candy", "striped like a stick of rock", "-f bungee -c #ff3a5a,#ffffff --map stripes", false},
	{"rainbow", "every letter runs through the whole spectrum", "-f ansi-shadow -c rainbow --per letter --map vertical", false},
	{"pride", "six stripes, line after line", "-f ansi-regular -c pride --map vertical", false},
	{"unicorn", "pastels in motion", "-f puffy -c unicorn --map diagonal -a 0.3", false},
	{"ocean", "waves of blue", "-f ogre -c ocean --map wave -a 0.3 --ripple 1", false},
	{"forest", "moss and bark", "-f fender -c forest --map noise", false},
	{"marble", "veined stone with an inscription", "-f vast-shadow -c #f4f0e8,#c8c0b8,#8a8078,#f4f0e8 --map marble", false},
	{"wood", "growth rings, burnt edges", "-f rye -c #3a1f0f,#8a5a2f,#d8a468 --map wood", false},
	{"western", "wanted, dead or alive", "-f ewert -c sepia --map vertical --box double --pad 3,1 --box-color #8a6a3a", false},
	{"comic", "ka-pow!", "-f bangers -c #fff23a,#ff8a1a,#ff2a2a --map vertical --outline heavy", false},
	{"graffiti", "spray paint on brick", "-f graffiti -c miami --map diagonal --attr bold", false},
	{"gothic", "black letter, blood red initials", "-f unifrakturcook-bold -c #f0e8d8,#a89878 --map vertical --initials #e0201a,#8a0a0a", false},
	{"royal", "purple velvet and gold thread", "-f jacquard-12 -c gold --map vertical --box double --pad 3,1 --box-color #6a2a9a --inside #1f0a33", false},
	{"horror", "something is wrong with the letters", "-f creepster -c #c8ff5a,#3a8a2a,#0a2a0a --map vertical --wear 0.08", false},
	{"galaxy", "a window onto deep space", "-f ansi-regular -c galaxy --map plasma -a 0.3 --glow 2", false},
	{"aurora", "northern lights", "-f ansi-shadow -c aurora --map noise -a 0.25 --reflect 0.5", false},
	{"blueprint", "drawn on engineering paper", "-f isometric1 -c #d8ecff --box single --pad 2,1 --box-color #6aa8e8 --inside #0f3a6a", false},
	{"depth", "blocks seen from the corner", "-f larry-3d -c plasma --map diagonal", false},
	{"outline", "just the edges", "-f ansi-regular -c cyan --hollow --outline rounded", false},
	{"minimal", "small, thin, quiet", "-f calvin-s -c #ffffff,#8a90a8 --map horizontal", false},
	{"elegant", "a fine pen", "-f hershey-script-simplex -c rose-gold --map horizontal", false},
	{"signature", "written by hand", "-f pacifico -c rose --map horizontal", false},
	{"newspaper", "extra, extra", "-f georgia11 -c #e8e8e8 --box double-top --pad 2,0", false},
	{"typewriter", "clack clack ding", "-f ibm-pc-vga --mode half -c #e6cfa5 --wear 0.04 -x type", false},
	{"teletext", "page 888", "-f ansi-regular -c teletext --map letter --mode sextant", false},
	{"gameboy", "four shades of green", "-f press-start-2p --mode half -c #0f380f --box block --box-color #306230 --inside #9bbc0f --pad 2,1", false},
	{"vhs", "be kind, rewind", "-f vt323 -c vhs --map vertical -x vhs", false},
	{"glitch", "signal lost", "-f ansi-shadow -c cyberpunk -x glitch", false},
	{"circus", "a different font for every letter", "-f big,doom,bungee,ogre,bulbhead,slant,banner3-d -c neon-rainbow --map letter", false},
	{"ransom", "cut from magazines", "-f big,ansi-regular,georgia11,doom,colossal,roman -c #ffffff --map letter --back #c83a3a,#2a5ac8,#2a8a4a,#8a2a8a,#c88a1a:hard --back-map letter", false},
	{"bbs", "a 1994 login screen", "-f tdf:bleach", false},
	{"blossom", "petals on the wind", "-f calvin-s -c sakura --map diagonal --box vines --pad 3,1 --box-color #8aca8a", false},
	{"warning", "hazard tape", "-f ansi-regular -c #ffd21a --box hazard --box-color #ffd21a --pad 2,1", false},
	{"ember", "still warm", "-f ansi-regular -c ember --map bevel --glow 3", false},
}

// looks are the user's own followed by the built-in ones.
func looks() []Look {
	return append(append([]Look{}, config().looks...), builtin...)
}

func lookNames() []string {
	var o []string
	for _, l := range looks() {
		o = append(o, l.Name)
	}
	return append(o, "random")
}

func findLook(name string) (Look, error) {
	ls := looks()
	if name == "random" {
		return ls[dice.Intn(len(ls))], nil
	}
	for _, l := range ls {
		if strings.EqualFold(l.Name, name) {
			return l, nil
		}
	}
	return Look{}, fmt.Errorf("%w", unknown("look", name, lookNames()))
}
