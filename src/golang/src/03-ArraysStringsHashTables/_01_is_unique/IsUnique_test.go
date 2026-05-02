package isunique

import "testing"

func TestIsUnique(t *testing.T) {
	if !IsUnique("abcde") {
		t.Fatal("'abcde' Debe ser true")
	}
	if !IsUnique("aAbBcCdDeE") {
		t.Fatal("'aAbBcCdDeE' Debe ser true")
	}

	if IsUnique("abcded") {
		t.Fatal("'abcded' Debe de ser false")
	}
}
