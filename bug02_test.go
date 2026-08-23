package slotbroker_test

import (
	"testing"
)

func TestBug02_SnapshotIsolate(t *testing.T) {
	brk := newBroker(t)
	regPool(t, brk, "snap/a", 3, defaultPol())
	first := brk.Snapshot()
	second := brk.Snapshot()
	if len(first.Pools) == 0 || len(second.Pools) == 0 {
		t.Fatal("empty snapshot")
	}
	orig := first.Pools[0].Capacity
	first.Pools[0].Capacity = orig + 99
	if second.Pools[0].Capacity == orig+99 {
		t.Fatal("snapshot aliased")
	}
}
