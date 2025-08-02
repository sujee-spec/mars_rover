package missionmars

import "errors"

type Plateau struct {
	X, Y int
}

type direction struct {
	name string
}

var (
	E = direction{name: "East"}
	W = direction{name: "West"}
	N = direction{name: "North"}
	S = direction{name: "South"}
)

type Rover struct {
	A, B      int
	Direction direction
}

func NewPlateau(x, y int) (*Plateau, error) {
	if x < 0 || y < 0 {
		return nil, errors.New("cannot create Plateau with negative coordinates")
	}
	plateau := Plateau{x, y}

	return &plateau, nil
}

func (p *Plateau) NewRover(a, b int, d direction) (*Rover, error) {
	if a < 0 || b < 0 {
		return nil, errors.New("cannot create rover with negative coordinates")
	}

	if a > p.X || b > p.Y {
		return nil, errors.New("rover cannot go beyond plateau")
	}
	return &Rover{A: a, B: b, Direction: d}, nil
}
