package missionmars

import "errors"

type Plateau struct {
	X, Y int
}

type Rover struct {
	A, B int
}

func NewPlateau(x, y int) (*Plateau, error) {
	if x < 0 || y < 0 {
		return nil, errors.New("cannot create Plateau with negative coordinates")
	}
	plateau := Plateau{x, y}

	return &plateau, nil
}

func (p *Plateau) NewRover(a, b int) (*Rover, error) {
	if a < 0 || b < 0 {
		return nil, errors.New("cannot create rover with negative coordinates")
	}

	if a > p.X || b > p.Y {
		return nil, errors.New("rover cannot go beyond plateau")
	}
	return &Rover{A: a, B: b}, nil
}
