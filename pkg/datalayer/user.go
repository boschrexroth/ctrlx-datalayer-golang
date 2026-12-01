/*
 * SPDX-FileCopyrightText: Bosch Rexroth AG
 *
 * SPDX-License-Identifier: MIT
 */

package datalayer

// #include <stdbool.h>
// #include <stdlib.h>
// #include <factory.h>
// #include <user.h>
import "C"
import (
	"unsafe"

	fbs "github.com/boschrexroth/ctrlx-datalayer-golang/v2/pkg/fbs/comm/datalayer"
)

// User provides read access to a shared real-time memory region.
// Obtain a User via the Factory and close it with DeleteUser when done.
type User struct {
	factory C.DLR_FACTORY
	this    C.DLR_USER
}

// EndAccess releases read access to the shared memory acquired by BeginAccess.
func (u *User) EndAccess() Result {
	r := C.DLR_userEndAccess(u.this)
	return Result(r)
}

// BeginAccess requests read access to the shared memory.
// revision must match the revision number from the memory map.
// The returned []byte is a copy of the shared memory at the time of access.
// Call EndAccess when done.
func (u *User) BeginAccess(revision uint32) (Result, []byte) {
	result, size := u.GetSize()
	if result != ResultOk {
		return result, nil
	}
	var data *C.uint8_t
	cr := C.DLR_userBeginAccess(u.this, &data, C.uint32_t(revision))
	if Result(cr) != ResultOk {
		return Result(cr), nil
	}
	slice := C.GoBytes(unsafe.Pointer(data), C.int(size))
	return Result(cr), slice
}

// GetSize returns the size of the shared memory in bytes.
func (u *User) GetSize() (Result, uint64) {
	size := C.size_t(0)
	r := C.DLR_userGetSize(u.this, &size)
	return Result(r), uint64(size)
}

// GetType returns the type of the shared memory (e.g. Input, Output, Shared).
func (u *User) GetType() (Result, fbs.MemoryType) {
	ctype := C.DLR_MEMORYTYPE(0)
	r := C.DLR_userGetType(u.this, &ctype)
	return Result(r), fbs.MemoryType(ctype)
}

// GetMemoryMap returns the memory map of the shared memory.
// The memory map describes the data layout and the current revision.
func (u *User) GetMemoryMap() (Result, *fbs.MemoryMapT) {
	v := NewVariant()
	defer DeleteVariant(v)
	r := C.DLR_userGetMemoryMap(u.this, v.this)
	if Result(r) != ResultOk {
		return Result(r), nil
	}
	t := fbs.GetRootAsMemoryMap(v.GetFlatbuffers(), 0)
	return Result(r), t.UnPack()
}

// DeleteUser closes the native user handle and releases the associated resources.
// It is safe to call with a nil pointer.
func DeleteUser(user *User) {
	if user == nil {
		return
	}
	if user.this == nil {
		return
	}
	C.DLR_factoryCloseMemory(user.factory, user.this)
	user.this = nil
	user.factory = nil
}
