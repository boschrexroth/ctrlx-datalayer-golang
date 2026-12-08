package datalayer_test

import (
	"github.com/boschrexroth/ctrlx-datalayer-golang/v2/pkg/datalayer"
	fbs "github.com/boschrexroth/ctrlx-datalayer-golang/v2/pkg/fbs/comm/datalayer"
)

func ExampleOwner_GetMemoryMap() {
	// Initialize and destroy the owner
	var o *datalayer.Owner
	defer datalayer.DeleteOwner(o)

	// GetMemoryMap returns the memory map of the shared memory.
	r, mm := o.GetMemoryMap()
	if r != datalayer.ResultOk {
		return
	}

	println(mm.Revision)
}

func ExampleOwner_SetMemoryMap() {
	// Initialize and destroy the owner
	var o *datalayer.Owner
	defer datalayer.DeleteOwner(o)

	mm := fbs.MemoryMapT{Revision: 1234}
	r := o.SetMemoryMap(&mm)

	if r != datalayer.ResultOk {
		return
	}

	println(mm.Revision)
}

func ExampleOwner_GetSize() {
	// Initialize and destroy the owner
	var o *datalayer.Owner
	defer datalayer.DeleteOwner(o)

	// GetSize returns the size of the shared memory in bytes.
	r, size := o.GetSize()
	if r != datalayer.ResultOk {
		return
	}

	println(size)
}

func ExampleOwner_GetType() {
	// Initialize and destroy the owner
	var o *datalayer.Owner
	defer datalayer.DeleteOwner(o)

	// GetType returns the type of the shared memory (e.g. Input, Output, Shared).
	r, rt := o.GetType()
	if r != datalayer.ResultOk {
		return
	}

	println(rt)
}

func ExampleOwner_BeginAccess() {
	// Initialize and destroy the owner
	var o *datalayer.Owner
	defer datalayer.DeleteOwner(o)

	r, mm := o.GetMemoryMap()

	// BeginAccess requests read access to the shared memory.
	r, ptr := o.BeginAccess(mm.Revision)
	// EndAccess releases read access to the shared memory acquired by BeginAccess.
	// defer o.EndAccess()

	if r != datalayer.ResultOk {
		return
	}

	// The returned []byte slice directly references the shared memory — no copy is made.
	// Write to the slice to modify the memory in place.
	for i := 0; i < len(ptr); i++ {
		ptr[i] = byte(i + 1)
	}

	// EndAccess releases read access to the shared memory acquired by BeginAccess.
	_ = o.EndAccess()
}
