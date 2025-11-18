package main

import "testing"

func TestSum(t *testing.T) {
	result := sum(2, 3)
	expected := 5

	if result != expected {
		t.Errorf("sum(2, 3) = %d; want %d", result, expected)
	}
}

func TestSumNegative(t *testing.T) {
	result := sum(-2, -3)
	expected := -5

	if result != expected {
		t.Errorf("sum(-2, -3) = %d; want %d", result, expected)
	}
}

func TestSumMixed(t *testing.T) {
	result := sum(-2, 3)
	expected := 1

	if result != expected {
		t.Errorf("sum(-2, 3) = %d; want %d", result, expected)
	}
}

func TestSumZero(t *testing.T) {
	result := sum(0, 0)
	expected := 0

	if result != expected {
		t.Errorf("sum(0, 0) = %d; want %d", result, expected)
	}
}
