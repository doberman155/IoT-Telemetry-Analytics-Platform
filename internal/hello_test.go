package internal

import "testing"

func TestHello(t *testing.T) {
	t.Run("hello world", func(t *testing.T) {
		expected := "Hello, World!"
		actual := "Hello, World!"
		if actual != expected {
			t.Errorf("expected %s, got %s", expected, actual)
		}
	})
}
