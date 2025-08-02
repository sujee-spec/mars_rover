package missionmars

import "errors"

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
	if r.Direction == E {
		r.A = r.A + 1
		return r
	}
	if r.Direction == N {
		r.B = r.B + 1
		return r
	}
	if r.Direction == W {
		r.A = r.A - 1
		return r
	}
	r.B = r.B - 1

	return r
}

func (r *Rover) MoveRover(inst string) (*Rover, error) {

	for i := 0; i < len(inst); i++ {
		switch inst[i] {
		case 'L':
			//move 90 anticlock
			r.Direction = (r.Direction + 1) % 4
			return r, nil
		case 'R':
			r.Direction = (r.Direction + 3) % 4
			return r, nil
		case 'M':
			r.moveForward()
			return r, nil
		}
	}
	return nil, nil
}
