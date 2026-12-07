package lorem

import "testing"

func TestRetrierWaitZeroMax(t *testing.T) {
	if _, ok := (Retrier{Max: 0}).Wait(0); ok {
		t.Fatal("Max 0 allows no retry")
	}
}
