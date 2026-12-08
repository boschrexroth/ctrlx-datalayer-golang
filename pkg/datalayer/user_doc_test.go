package datalayer_test

import (
	"github.com/boschrexroth/ctrlx-datalayer-golang/v2/pkg/datalayer"
)

func ExampleUser_GetMemoryMap() {
	// Initialize and destroy the user
	var u *datalayer.User
	defer datalayer.DeleteUser(u)

	// GetMemoryMap returns the memory map of the shared memory.
	r, mm := u.GetMemoryMap()
	if r != datalayer.ResultOk {
		return
	}

	println(mm.Revision)
}

func ExampleUser_GetSize() {
	// Initialize and destroy the user
	var u *datalayer.User
	defer datalayer.DeleteUser(u)

	// GetSize returns the size of the shared memory in bytes.
	r, size := u.GetSize()
	if r != datalayer.ResultOk {
		return
	}

	println(size)
}

func ExampleUser_GetType() {
	// Initialize and destroy the user
	var u *datalayer.User
	defer datalayer.DeleteUser(u)

	// GetType returns the type of the shared memory (e.g. Input, Output, Shared).
	r, rt := u.GetType()
	if r != datalayer.ResultOk {
		return
	}

	println(rt)
}

func ExampleUser_BeginAccess() {
	// Initialize and destroy the user
	var u *datalayer.User
	defer datalayer.DeleteUser(u)

	r, mm := u.GetMemoryMap()

	// BeginAccess grants access to the shared memory for reading and writing.
	r, ptr := u.BeginAccess(mm.Revision)
	if r != datalayer.ResultOk {
		return
	}

	// The returned []byte directly references the shared memory and can be modified.
	for i := 0; i < len(ptr); i++ {
		println(ptr[i])
	}

	// EndAccess releases read access to the shared memory acquired by BeginAccess.
	_ = u.EndAccess()
}
