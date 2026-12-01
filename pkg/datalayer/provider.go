// MIT License
//
// Copyright (c) 2021-2022 Bosch Rexroth AG
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

package datalayer

//#include <stdbool.h>
//#include <stdlib.h>
//#include <provider.h>
import "C"
import (
	"time"
	"unsafe"

	fbs "github.com/boschrexroth/ctrlx-datalayer-golang/v2/pkg/fbs/comm/datalayer"
	flatbuffers "github.com/google/flatbuffers/go"
)

// Provider interface to manage provider nodes.
type Provider struct {
	this C.DLR_PROVIDER
}

// DeleteProvider deletes the provider instance.
func DeleteProvider(p *Provider) {
	if p == nil {
		return
	}
	if p.this == nil {
		return
	}
	_ = p.Stop()
	C.DLR_providerDelete(p.this)
	p.this = nil
}

// RegisterType registers a type to the ctrlX Data Layer.
// Parameter address is an address of the node to register (no wildcards allowed).
// Parameter pathname is a path to flatbuffer bfbs.
// It returns the status of function call.
func (p *Provider) RegisterType(address string, pathname string) Result {
	caddress := C.CString(address)
	defer C.free(unsafe.Pointer(caddress))
	cpath := C.CString(pathname)
	defer C.free(unsafe.Pointer(cpath))
	return Result(C.DLR_providerRegisterType(p.this, caddress, cpath))
}

// RegisterTypeVariant registers a type to the ctrlX Data Layer.
// Parameter address is an address of the node to register (no wildcards allowed).
// Parameter data is a variant which contains the flatbuffer bfbs.
// It returns the status of function call.
func (p *Provider) RegisterTypeVariant(address string, data *Variant) Result {
	caddress := C.CString(address)
	defer C.free(unsafe.Pointer(caddress))
	return Result(C.DLR_providerRegisterTypeVariant(p.this, caddress, data.this))
}

// UnregisterType unregisters a node to the ctrlX Data Layer.
// Parameter address is an address of the node to unregister (wildcards allowed).
// It returns the status of function call.
func (p *Provider) UnregisterType(address string) Result {
	caddress := C.CString(address)
	defer C.free(unsafe.Pointer(caddress))
	return Result(C.DLR_providerUnregisterType(p.this, caddress))
}

// RegisterNode registers a node to the ctrlX Data Layer.
// Parameter address is an address of the node to register (wildcards allowed).
// Parameter node ia a node to register.
// It returns the status of function call.
func (p *Provider) RegisterNode(address string, node *ProviderNode) Result {
	caddress := C.CString(address)
	defer C.free(unsafe.Pointer(caddress))
	return Result(C.DLR_providerRegisterNode(p.this, caddress, node.this))
}

// UnregisterNode unregisters a node from the ctrlX Data Layer.
// Parameter address is an address of the node to unregister (wildcards allowed).
// Parameter node ia a node to register.
// It returns the status of function call.
func (p *Provider) UnregisterNode(address string) Result {
	caddress := C.CString(address)
	defer C.free(unsafe.Pointer(caddress))
	return Result(C.DLR_providerUnregisterNode(p.this, caddress))
}

// SetTimeoutNode sets timeout for a node for asynchron requests (default value is 1000ms).
// Parameter node is a node to set timeout.
// Parameter timeoutMS is a timeout in milliseconds for this node.
// It returns the status of function call.
func (p *Provider) SetTimeoutNode(node *ProviderNode, timeoutMS uint) Result {
	return Result(C.DLR_providerSetTimeoutNode(p.this, node.this, C.uint(timeoutMS)))
}

// Start starts the provider.
// It returns the status of function call.
func (p *Provider) Start() Result {
	return Result(C.DLR_providerStart(p.this))
}

// Stop stops the provider.
// It returns the status of function call.
func (p *Provider) Stop() Result {
	return Result(C.DLR_providerStop(p.this))
}

// IsConnected returns whether provider is connected or not.
// It returns the status of the connection.
func (p *Provider) IsConnected() bool {
	return bool(C.DLR_providerIsConnected(p.this))
}

// GetToken returns the current token of the current request.You can call this function during your onRead, onWrite, ... methods of your ProviderNodes. If there is no current request the method return an empty token.
// It returns the current token.
func (p *Provider) GetToken() *Variant {
	ptr := C.DLR_providerGetToken(p.this)
	return &Variant{this: ptr}
}

// GetRegisteredType get the variant of a registered type
// Parameter address is address of the type to get type (no wildcards allowed).
// It returns the status of function call and variant to stored type (Result, Variant).
func (p *Provider) GetRegisteredType(address string) (Result, *Variant) {
	caddress := C.CString(address)
	defer C.free(unsafe.Pointer(caddress))
	data := NewVariant()
	r := Result(C.DLR_providerGetRegisteredType(p.this, caddress, data.this))
	return r, data
}

// GetRegisteredNodePaths return the current registered node paths.
// It returns the status of function call and  list of registered node paths.
func (p *Provider) GetRegisteredNodePaths() (Result, []string) {
	data := NewVariant()
	defer DeleteVariant(data)
	r := Result(C.DLR_providerGetRegisteredNodePaths(p.this, data.this))
	if r != ResultOk {
		return r, []string{}
	}
	return r, data.GetArrayString()
}

// GetRejectedNodePaths return the current rejected node paths.
// It returns the status of function call and  list of rejected node paths.
func (p *Provider) GetRejectedNodePaths() (Result, []string) {
	data := NewVariant()
	defer DeleteVariant(data)
	r := Result(C.DLR_providerGetRejectedNodePaths(p.this, data.this))
	if r != ResultOk {
		return r, []string{}
	}
	return r, data.GetArrayString()
}

// PublishEvent publishes an event
// Parameter data is the payload data of the event. Has to match the type, that is given in the notifyInfo.
// Parameter eventtype contains additional info about the event with type event_info.fbs.
// It returns the status of function call.
func (p *Provider) PublishEvent(data, eventtype *Variant) Result {
	r := Result(C.DLR_providerPublishEvent(p.this, data.this, eventtype.this))
	return r
}

// PublishEventDetailed publishes an event by constructing the EventInfo payload.
// Parameter address is the address of the provider node.
// Parameter eventType is the event type string.
// Parameter sourceName is the source name.
// Parameter payload is the payload data.
func (p *Provider) PublishEventDetailed(address string, eventType string, sourceName string, payload *Variant) Result {
	eventInfo := &fbs.EventInfoT{
		EventType:      eventType,
		SourceNode:     address,
		SourceName:     sourceName,
		Timestamp:      toFiletime(time.Now()),
		SequenceNumber: 0, // Should be managed if auto-increment is not sufficient
	}

	builder := flatbuffers.NewBuilder(4096)
	eventInfoPack := eventInfo.Pack(builder)
	builder.Finish(eventInfoPack)

	eventInfoVariant := NewVariant()
	defer DeleteVariant(eventInfoVariant)
	eventInfoVariant.SetFlatbuffers(builder.FinishedBytes())

	return p.PublishEvent(payload, eventInfoVariant)
}
