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
	plateau, _ := NewPlateau(5, 6)
	_, error := plateau.NewRover(1, 2, N)

	if error != nil {
		t.Errorf("rover must exist with 1,2 coordinates")
	}
}

func TestCannotCreateRoverWithNegXCoordinate(t *testing.T) {
	plateau, _ := NewPlateau(5, 6)
	_, error := plateau.NewRover(-1, 0, N)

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
	plateau, _ := NewPlateau(5, 6)
	_, error := plateau.NewRover(-1, -2, N)

	if error == nil {
		t.Errorf("rover cannot be created with negative X and Y coordinate")
	}
}

func TestCheckRoverCannotGoBeyondPlateauRange(t *testing.T) {
	plateau, _ := NewPlateau(5, 5)
	_, err := plateau.NewRover(6, 2, N)

	if err == nil {
		t.Errorf("cannot create rover with coordinates (6,5) going beyong plateau")
	}
}

func TestCreateRoverWithEastDirection(t *testing.T) {
	plateau, _ := NewPlateau(4, 5)
	_, err := plateau.NewRover(1, 3, E)

	if err != nil {
		t.Errorf("rover should be created with east direction")
	}
}

func TestCreateRoverWithWestDirection(t *testing.T) {
	plateau, _ := NewPlateau(6, 9)
	_, err := plateau.NewRover(5, 2, W)

	if err != nil {
		t.Errorf("rover should be created with west direction")
	}
}
func TestCreateRoverWithNorthDirection(t *testing.T) {
	plateau, _ := NewPlateau(4, 5)
	_, err := plateau.NewRover(1, 3, N)

	if err != nil {
		t.Errorf("rover should be created with north direction")
	}
}
func TestCreateRoverWithSouthDirection(t *testing.T) {
	plateau, _ := NewPlateau(10, 20)
	_, err := plateau.NewRover(1, 3, S)

	if err != nil {
		t.Errorf("rover should be created with south direction")
	}
}

func TestCheckDirectionNameForSouth(t *testing.T) {
	plateau, _ := NewPlateau(5, 5)
	rover, _ := plateau.NewRover(2, 4, S)

	if rover.Direction != 3 {
		t.Errorf("the int value for south direction should be 3")
	}
}

func TestMoveRoverToLeftDirection(t *testing.T) {
	plateau, _ := NewPlateau(5, 5)
	rover, _ := plateau.NewRover(2, 4, S)

	plateau.MoveRover(rover, "L")

	if rover.Direction != E {
		t.Errorf("rover should move form south to east on instruction 'L'")
	}
}
func TestMoveRoverToRightDirection(t *testing.T) {
	plateau, _ := NewPlateau(5, 5)
	rover, _ := plateau.NewRover(2, 4, S)

	plateau.MoveRover(rover, "R")
	if rover.Direction != W {
		t.Errorf("rover should move from south to west on instruction 'R'")
	}
}
func TestMoveRoverForwardInEastDirection(t *testing.T) {
	plateau, _ := NewPlateau(5, 5)
	rover, _ := plateau.NewRover(1, 2, E)

	plateau.MoveRover(rover, "M")
	if rover.A != 2 {
		t.Errorf("on command 'M' with direction 'E' x coordinate should become 2")
	}
}
func TestMoveRoverForwardInNorthDirection(t *testing.T) {
	plateau, _ := NewPlateau(5, 5)
	rover, _ := plateau.NewRover(1, 2, N)

	plateau.MoveRover(rover, "M")
	if rover.B != 3 {
		t.Errorf("on command 'M' with direction '1,2,N' coordinates should become '1,3,N'")
	}
}
func TestMoveRoverForwardInWestDirection(t *testing.T) {
	plateau, _ := NewPlateau(5, 5)
	rover, _ := plateau.NewRover(1, 2, W)

	plateau.MoveRover(rover, "M")
	if rover.A != 0 {
		t.Errorf("on command 'M' with direction '1,2,W' coordinates should become '0,2,W'")
	}
}
func TestMoveRoverForwardInSouthDirection(t *testing.T) {
	plateau, _ := NewPlateau(5, 5)
	rover, _ := plateau.NewRover(1, 2, S)

	plateau.MoveRover(rover, "M")
	if rover.B != 1 {
		t.Errorf("on command 'M' with direction '1,2,S' coordinates should become '1,1,S'")
	}
}

func TestMoveRoverForwardMultipleTimeWithDirectionChangeAtLast(t *testing.T) {
	plateau, _ := NewPlateau(5, 5)
	rover, _ := plateau.NewRover(0, 0, E)

	_, err := plateau.MoveRover(rover, "MMMML")

	if err != nil {
		t.Errorf("rover's direction should change from east to west")
	}
}
func TestCheckForInvalidInstruction(t *testing.T) {
	plateau, _ := NewPlateau(5, 5)
	rover, _ := plateau.NewRover(0, 0, E)

	_, err := plateau.MoveRover(rover, "MKMML")

	if err == nil {
		t.Errorf("'MKMML' is an invalid instruction")
	}
}
