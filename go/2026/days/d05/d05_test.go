package main

import "testing"

// Rename t_rs and adapt it to test a helper of dNN.go, then call it from Test.
func TestHelpers(t *testing.T) {
	t.Run("/2", func(t *testing.T) {
		v := Value{99}
		v.Press(Button{'/', 2, 0, "/2"})
		if v.Get() != 49 {
			t.Errorf("\nexp= %v, got= %v", 49, v.Get())
		}
	})
	t.Run("123", func(t *testing.T) {
		v := Value{0}
		v.Set(123)
		if v.Get() != 123 {
			t.Errorf("\nexp= %v, got= %v, %v", 123, v.Get(), v)
		}
	})
	t.Run("[9][oct]", func(t *testing.T) {
		expected := 11
		v := Value{9}
		v.Press(Button{'o', 0, 0, "oct"})
		if v.Get() != expected {
			t.Errorf("\nexp= %v, got= %v, %v", expected, v.Get(), v)
		}
	})
	t.Run("[49][bksp]", func(t *testing.T) {
		expected := 4
		v := Value{4, 9}
		v.Press(Button{'b', 0, 0, "bksp"})
		if v.Get() != expected {
			t.Errorf("\nexp= %v, got= %v, %v", expected, v.Get(), v)
		}
	})
	t.Run("[101][1->8]", func(t *testing.T) {
		expected := 808
		v := Value{1,0,1}
		v.Press(Button{'>', 1, 8, "1->8"})
		if v.Get() != expected {
			t.Errorf("\nexp= %v, got= %v, %v", expected, v.Get(), v)
		}
	})
}
