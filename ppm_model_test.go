package rardecode

import (
	"errors"
	"testing"
	"unsafe"
)

func TestPPMModelAllocationLimit(t *testing.T) {
	var model subAllocator
	if err := model.init(1, 0); err != nil {
		t.Fatal(err)
	}
	size := int64(len(model.states)) * int64(unsafe.Sizeof(state{}))
	var limited subAllocator
	if err := limited.init(1, size-1); !errors.Is(err, ErrPPMModelTooLarge) || limited.states != nil {
		t.Fatalf("below allocation size: states %d, error %v", len(limited.states), err)
	}
	if err := limited.init(1, size); err != nil || len(limited.states) != len(model.states) {
		t.Fatalf("exact allocation size: states %d, error %v", len(limited.states), err)
	}
}
