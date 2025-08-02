package missionmars

import (
	"errors"
	"fmt"
)

type Plateau struct {
	X, Y int
}

type direction int

const (
	E direction = iota
	N
	W
	S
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

func (r *Rover) moveForward() *Rover {

	switch r.Direction {
	case E:
		r.A = r.A + 1
	case N:
		r.B = r.B + 1
	case W:
		r.A = r.A - 1
	case S:
		r.B = r.B - 1
	}

	return r
}

func (p *Plateau) MoveRover(r *Rover, inst string) (*Rover, error) {

	for i := 0; i < len(inst); i++ {
		switch inst[i] {
		case 'L':
			//move 90 anticlock
			r.Direction = (r.Direction + 1) % 4
		case 'R':
			r.Direction = (r.Direction + 3) % 4
		case 'M':
			if r.A < p.X && r.B < p.Y && r.A > 0 && r.B > 0 {
				r.moveForward()
			}
		default:
			return r, fmt.Errorf("invalid instruction: %c", inst[i])
		}
	}
	return r, nil
}
