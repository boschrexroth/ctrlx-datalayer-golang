/*
 * SPDX-FileCopyrightText: Bosch Rexroth AG
 *
 * SPDX-License-Identifier: MIT
 */

package datalayer

// #include <stdbool.h>
// #include <stdlib.h>
// #include <factory.h>
// #include <owner.h>
import "C"
import (
	"unsafe"

	fbs "github.com/boschrexroth/ctrlx-datalayer-golang/v2/pkg/fbs/comm/datalayer"
	flatbuffers "github.com/google/flatbuffers/go"
)

// Owner provides exclusive write access to a shared real-time memory region.
// Obtain an Owner via the Factory and close it with DeleteOwner when done.
type Owner struct {
	factory C.DLR_FACTORY
	this    C.DLR_OWNER
	data 	*C.uint8_t
	slice   []byte
}

// BeginAccess grants write access to the shared memory.
// The returned []byte slice directly references the shared memory — no copy is made.
// Write to the slice to modify the memory in place.
// Call EndAccess when done.
func (o *Owner) BeginAccess(revision uint32) (Result, []byte) {
	result, size := o.GetSize()
	if result != ResultOk {
		return result, nil
	}
	r := C.DLR_ownerBeginAccess(o.this, &o.data, C.uint32_t(revision))
	if Result(r) != ResultOk {
		return Result(r), nil
	}
	// unsafe.Slice wraps the C pointer without copying — direct shared memory access
	o.slice = unsafe.Slice((*byte)(unsafe.Pointer(o.data)), size)
	return Result(r), o.slice
}

// EndAccess releases write access to the shared memory.
func (o *Owner) EndAccess() Result {
	if o.data == nil {
		return ResultOk
	}
	o.data = nil
	o.slice = nil
	r := C.DLR_ownerEndAccess(o.this)
	return Result(r)
}

// GetSize returns the size of the shared memory in bytes.
func (o *Owner) GetSize() (Result, uint64) {
	size := C.size_t(0)
	r := C.DLR_ownerGetSize(o.this, &size)
	return Result(r), uint64(size)
}

// GetType returns the type of the shared memory (e.g. Input, Output, Shared).
func (o *Owner) GetType() (Result, fbs.MemoryType) {
	ctype := C.DLR_MEMORYTYPE(0)
	r := C.DLR_ownerGetType(o.this, &ctype)
	return Result(r), fbs.MemoryType(ctype)
}

// SetMemoryMap writes the memory map for the owned memory.
// The memory map defines the data layout and revision used by users.
func (o *Owner) SetMemoryMap(t *fbs.MemoryMapT) Result {
	if t == nil {
		return ResultInvalidValue
	}
	builder := flatbuffers.NewBuilder(0)
	ti := t.Pack(builder)
	builder.Finish(ti)
	v := NewVariant()
	defer DeleteVariant(v)
	v.SetFlatbuffers(builder.FinishedBytes())
	r := C.DLR_ownerSetMemoryMap(o.this, v.this)
	return Result(r)
}

// GetMemoryMap returns the current memory map of the owned memory.
func (o *Owner) GetMemoryMap() (Result, *fbs.MemoryMapT) {
	v := NewVariant()
	defer DeleteVariant(v)
	r := C.DLR_ownerGetMemoryMap(o.this, v.this)
	if Result(r) != ResultOk {
		return Result(r), nil
	}
	t := fbs.GetRootAsMemoryMap(v.GetFlatbuffers(), 0)
	return Result(r), t.UnPack()
}

// DeleteOwner releases the native owner handle and frees the associated shared memory.
// It is safe to call with a nil pointer.
func DeleteOwner(owner *Owner) {
	if owner == nil {
		return
	}
	if owner.this == nil {
		return
	}
	C.DLR_factoryDeleteMemorySync(owner.factory, owner.this)
	owner.this = nil
	owner.factory = nil
}
