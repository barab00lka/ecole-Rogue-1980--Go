package domain

import "testing"

func TestGetPoints(t *testing.T) {
	r := NewRectangle(Position{1, 1}, Position{4, 4})
	p := r.GetPoints()
	if len(p) != 16 {
		t.Errorf("Expected 16 points, got %d", len(p))
	}
}

func TestEdge(t *testing.T) {
	r := NewRectangle(Position{1, 1}, Position{4, 4})
	p := r.GetEdge(r.GetBottomLeft(), r.GetTopLeft())
	if len(p) != 4 {
		t.Errorf("Expected 4 points, got %d", len(p))
	}
}

func TestMinRectangle(t *testing.T) {
	r := NewRectangle(Position{1, 1}, Position{3, 3})
	expected := Position{2, 2}
	if r.GetCenter() != expected {
		t.Errorf("Expected center at 2,2, got %d %d", expected.X, expected.Y)
	}
}
