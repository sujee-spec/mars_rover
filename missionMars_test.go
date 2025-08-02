package missionmars

import (
	"testing"
)

func TestNewPlateau(t *testing.T) {
	_, err := NewPlateau(5, 5)

	if err != nil {
		t.Errorf("Plateau struct should be created with 5,5 co-ordinates")
	}
}

func TestCannotCreatePlateauWithNegXCoordinate(t *testing.T) {
	_, error := NewPlateau(-1, 0)

	if error == nil {
		t.Errorf("plateau cannot be created with negative x coordinate")
	}
}

func TestCannotCreatePlateauWithNegYCoordinate(t *testing.T) {
	_, error := NewPlateau(3, -2)

	if error == nil {
		t.Errorf("plateau cannot be created with negative Y coordinate")
	}
}

func TestCannotCreatePlateauWithNegXAndYCoordinate(t *testing.T) {
	_, error := NewPlateau(-1, -2)

	if error == nil {
		t.Errorf("plateau cannot be created with negative X and Y coordinate")
	}
}

func TestCreateNewRover(t *testing.T) {
	_, error := NewRover(1, 2)

	if error != nil {
		t.Errorf("rover must exist with 1,2 coordinates")
	}
}

func TestCannotCreateRoverWithNegXCoordinate(t *testing.T) {
	_, error := NewRover(-1, 0)

	if error == nil {
		t.Errorf("rover cannot be created with negative x coordinate")
	}
}

func TestCannotCreateRoverWithNegYCoordinate(t *testing.T) {
	_, error := NewPlateau(3, -2)

	if error == nil {
		t.Errorf("rover cannot be created with negative Y coordinate")
	}
}

func TestCannotCreateRoverWithNegXAndYCoordinate(t *testing.T) {
	_, error := NewRover(-1, -2)

	if error == nil {
		t.Errorf("rover cannot be created with negative X and Y coordinate")
	}
}
