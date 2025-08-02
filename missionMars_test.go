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
