package deco

import (
	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/col"
	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/grid"
)

// Bubbles lists the speech bubbles; every frame style works as one too.
var Bubbles = []string{"say", "think", "shout", "whisper", "cow"}

type balloon struct {
	frame string
	tail  [3]rune // from the bubble down to the speaker
	point rune    // when the bubble is at the speaker's side
}

func balloonFor(style string) balloon {
	switch style {
	case "", "say":
		return balloon{"rounded", [3]rune{'╲', '╲', '╲'}, '◄'}
	case "think":
		return balloon{"rounded", [3]rune{'○', '∘', '·'}, '∘'}
	case "shout":
		return balloon{"zigzag", [3]rune{'╲', '╲', '╲'}, '◄'}
	case "whisper":
		return balloon{"dotted", [3]rune{'·', '·', '·'}, '·'}
	case "cow", "ascii":
		return balloon{"", [3]rune{'\\', '\\', '\\'}, '<'}
	}
	return balloon{style, [3]rune{'╲', '╲', '╲'}, '◄'}
}

// Say gives the speaker something to say. side is "top" or "right".
func Say(text, who *grid.Grid, style, side string, fill *col.Gradient) *grid.Grid {
	b := balloonFor(style)
	var bub *grid.Grid
	if b.frame == "" {
		bub = cow(text, fill)
	} else {
		bub = Box(text, Frame{Style: b.frame, PadX: 1, Fill: fill})
	}
	line := col.C(0)
	if fill != nil {
		line = fill.At(0.5)
	}
	who = who.Trim()
	if who.W == 0 {
		return bub
	}
	if side == "right" {
		mouth := min(who.H-1, max(1, who.H/3))
		top := max(0, mouth-bub.H/2)
		out := grid.New(who.W+3+bub.W, max(who.H, top+bub.H))
		drop := 0
		if out.H > who.H { // a long speech: stand on the ground
			drop = out.H - who.H
		}
		out.Blit(who, 0, drop)
		out.Blit(bub, who.W+3, top)
		out.Set(who.W+1, min(out.H-1, min(top+bub.H-2, max(top+1, mouth+drop))), b.point, line)
		return out
	}
	// The tail comes down to the middle of whatever is on the speaker's top row.
	sum, n := 0, 0
	for x := 0; x < who.W; x++ {
		if c := who.Row(0)[x]; !c.Empty() && c.R != ' ' {
			sum, n = sum+x, n+1
		}
	}
	at := who.W / 2
	if n > 0 {
		at = sum / n
	}
	move := max(0, 7-at)
	at += move
	x0 := max(0, at-3-max(3, bub.W/3))
	if at-3 > x0+bub.W-3 {
		x0 = at - bub.W
	}
	out := grid.New(max(who.W+move, x0+bub.W), bub.H+2+who.H)
	out.Blit(bub, x0, 0)
	for i := 0; i < 2; i++ {
		out.Set(at-3+i, bub.H+i, b.tail[i], line)
	}
	out.Blit(who, move, bub.H+2)
	return out
}

// cow draws the bubble every Unix user knows.
func cow(text *grid.Grid, fill *col.Gradient) *grid.Grid {
	h := max(1, text.H)
	out := grid.New(text.W+4, h+2)
	c := func(x int) col.C {
		if fill == nil {
			return 0
		}
		return fill.At(float64(x) / float64(out.W))
	}
	for x := 1; x < out.W-1; x++ {
		out.Set(x, 0, '_', c(x))
		out.Set(x, out.H-1, '-', c(x))
	}
	for y := 0; y < h; y++ {
		l, r := '|', '|'
		switch {
		case h == 1:
			l, r = '<', '>'
		case y == 0:
			l, r = '/', '\\'
		case y == h-1:
			l, r = '\\', '/'
		}
		out.Set(0, y+1, l, c(0))
		out.Set(out.W-1, y+1, r, c(out.W-1))
	}
	out.Blit(text, 2, 1)
	return out
}
