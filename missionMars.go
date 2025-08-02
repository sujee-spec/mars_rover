package missionmars

type Plateau struct {
	x, y int
}

func NewPlateau(x, y int) (*Plateau, error) {
	plateau := Plateau{x, y}

	return &plateau, nil
}
