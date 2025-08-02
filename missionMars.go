package missionmars

import "errors"

type Plateau struct {
	x, y int
}

func NewPlateau(x, y int) (*Plateau, error) {
	if x < 0 || y < 0 {
		return nil, errors.New("cannot create Plateau with negative coordinates")
	}
	plateau := Plateau{x, y}

	return &plateau, nil
}
