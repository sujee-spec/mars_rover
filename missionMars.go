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

func NewRover(a, b int) (Rover, error) {
	return Rover{a, b}, nil
}
