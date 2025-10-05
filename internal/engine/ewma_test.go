package engine

import (
	"testing"
)

func TestEWMA_Smoothing(t *testing.T) {
	// Alpha = 0.5 for easy calculation
	ewma := NewEWMA(0.5)

	// 1. First value should set the average
	ewma.Add(10)
	if val := ewma.Value(); val != 10 {
		t.Errorf("expected 10, got %f", val)
	}

	// 2. Second value: (0.5 * 20) + (0.5 * 10) = 10 + 5 = 15
	ewma.Add(20)
	if val := ewma.Value(); val != 15 {
		t.Errorf("expected 15, got %f", val)
	}

	// 3. Third value: (0.5 * 30) + (0.5 * 15) = 15 + 7.5 = 22.5
	ewma.Add(30)
	if val := ewma.Value(); val != 22.5 {
		t.Errorf("expected 22.5, got %f", val)
	}
}

func TestEWMA_Responsiveness(t *testing.T) {
	// High alpha = responsive
	fast := NewEWMA(0.9)
	fast.Add(10)
	fast.Add(100)
	// Should be close to 100: 0.9*100 + 0.1*10 = 90 + 1 = 91
	if val := fast.Value(); val != 91 {
		t.Errorf("expected 91, got %f", val)
	}

	// Low alpha = smooth
	slow := NewEWMA(0.1)
	slow.Add(10)
	slow.Add(100)
	// Should be close to 10: 0.1*100 + 0.9*10 = 10 + 9 = 19
	if val := slow.Value(); val != 19 {
		t.Errorf("expected 19, got %f", val)
	}
}
