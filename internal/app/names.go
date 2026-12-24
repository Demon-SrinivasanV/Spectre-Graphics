package app

import (
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/spin"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/style"
)

func styleNames() []string {
	var o []string
	for _, s := range style.All() {
		o = append(o, s.Name)
	}
	return o
}

func spinNames() []string {
	var o []string
	for _, s := range spin.All() {
		o = append(o, s.Name)
	}
	return o
}
