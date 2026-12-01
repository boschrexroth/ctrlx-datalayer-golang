package datalayer_test

import (
	"testing"
	"time"

	"github.com/boschrexroth/ctrlx-datalayer-golang/v2/pkg/datalayer"
	fbs "github.com/boschrexroth/ctrlx-datalayer-golang/v2/pkg/fbs/comm/datalayer"
	"github.com/stretchr/testify/assert"
)

func TestOwnerUser(t *testing.T) {
	s := datalayer.NewSystem("")
	defer datalayer.DeleteSystem(s)
	assert.NotNil(t, s)
	s.Start(true)

	f := s.Factory()
	assert.NotNil(t, f)

	p := f.CreateProvider("ipc://")
	defer datalayer.DeleteProvider(p)
	assert.NotNil(t, p)

	r := p.Start()
	assert.Equal(t, datalayer.ResultOk, r)
	assert.True(t, p.IsConnected())

	r, o := f.CreateMemory("go/realtime", p, 100, fbs.MemoryTypeInput)
	assert.Equal(t, datalayer.ResultOk, r)
	assert.NotNil(t, o)
	defer datalayer.DeleteOwner(o)

	mm := fbs.MemoryMapT{Revision: 1701}
	r = o.SetMemoryMap(&mm)
	assert.Equal(t, datalayer.ResultOk, r)

	r, mmv := o.GetMemoryMap()
	assert.Equal(t, datalayer.ResultOk, r)
	assert.NotNil(t, mmv)
	assert.Equal(t, uint32(1701), mmv.Revision)

	r, size := o.GetSize()
	assert.Equal(t, datalayer.ResultOk, r)
	assert.Equal(t, uint64(100), size)

	r, mt := o.GetType()
	assert.Equal(t, datalayer.ResultOk, r)
	assert.Equal(t, fbs.MemoryTypeInput, mt)

	r, ptr := o.BeginAccess(1701)
	assert.Equal(t, datalayer.ResultOk, r)
	assert.NotNil(t, ptr)
	assert.Equal(t, 100, len(ptr))

	for i := 0; i < len(ptr); i++ {
		ptr[i] = byte(i + 1)
	}

	r = o.EndAccess()
	assert.Equal(t, datalayer.ResultOk, r)

	/*
		func() {
			r, ptr := o.BeginAccess(1701)
			defer o.EndAccess()
			for i := 0; i < len(ptr); i++ {
				ptr[i] = byte(i + 1)
			}
		}()
	*/

	r, u := f.OpenMemory("go/realtime")
	assert.Equal(t, datalayer.ResultOk, r)
	assert.NotNil(t, u)
	defer datalayer.DeleteUser(u)

	for i := 0; i < 500; i++ {
		r, mmv := u.GetMemoryMap()
		if r != datalayer.ResultOk {
			t.Logf("GetMemoryMap failed with %v", r)
			time.Sleep(10 * time.Millisecond)
			continue
		}
		assert.NotNil(t, mmv)
		assert.Equal(t, uint32(1701), mmv.Revision)
		break
	}

	r, size = u.GetSize()
	assert.Equal(t, datalayer.ResultOk, r)
	assert.Equal(t, uint64(100), size)

	r, mt = u.GetType()
	assert.Equal(t, datalayer.ResultOk, r)
	assert.Equal(t, fbs.MemoryTypeInput, mt)

	r, ptr = u.BeginAccess(1701)
	assert.Equal(t, datalayer.ResultOk, r)
	assert.NotNil(t, ptr)
	assert.Equal(t, 100, len(ptr))

	for i := 0; i < len(ptr); i++ {
		assert.Equal(t, byte(i+1), ptr[i])
	}

	r = u.EndAccess()
	assert.Equal(t, datalayer.ResultOk, r)
}
