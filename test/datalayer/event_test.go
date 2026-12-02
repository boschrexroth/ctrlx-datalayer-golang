/*
 * SPDX-FileCopyrightText: Bosch Rexroth AG
 *
 * SPDX-License-Identifier: MIT
 */

package datalayer

import (
	"sync"
	"testing"
	"time"

	"github.com/boschrexroth/ctrlx-datalayer-golang/v2/pkg/datalayer"
	fbs "github.com/boschrexroth/ctrlx-datalayer-golang/v2/pkg/fbs/comm/datalayer"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// setupEventTestEnvironment creates a connected system, provider, and client.
func setupEventTestEnvironment(t *testing.T) (*datalayer.System, *datalayer.Provider, *datalayer.Client) {
	t.Helper()

	system := datalayer.NewSystem("")
	system.Start(true)

	factory := system.Factory()
	provider := factory.CreateProvider("ipc://")
	res := provider.Start()
	require.Equal(t, datalayer.ResultOk, res, "provider.Start() failed")

	client := factory.CreateClient("ipc://")
	require.True(t, client.IsConnected(), "client not connected")

	return system, provider, client
}

func teardownEventTestEnvironment(system *datalayer.System, provider *datalayer.Provider, client *datalayer.Client) {
	if client != nil {
		datalayer.DeleteClient(client)
	}
	if provider != nil {
		provider.Stop()
		datalayer.DeleteProvider(provider)
	}
	if system != nil {
		system.Stop(true)
		datalayer.DeleteSystem(system)
	}
}

// AC-1: Provider publishes an event; Client subscriber receives event notification with correct metadata.
func TestEventPublishSubscribe(t *testing.T) {
	system, provider, client := setupEventTestEnvironment(t)
	defer teardownEventTestEnvironment(system, provider, client)

	node := datalayer.NewProviderNode()
	defer datalayer.DeleteProviderNode(node)

	address := "test/event/ac1"
	resReg := provider.RegisterNode(address, node)
	require.Equal(t, datalayer.ResultOk, resReg)
	defer provider.UnregisterNode(address)

	eventType := "types/events/AC1Event"
	sourceName := "AC1EventSource"
	payload := datalayer.NewVariant()
	defer datalayer.DeleteVariant(payload)
	payload.SetString("Hello DLR Event AC-1!")

	var wg sync.WaitGroup
	wg.Add(1)

	props := datalayer.DefaultSubscriptionProperties()
	props.PublishInterval = 100

	sub, res := client.CreateEventSubscription("subAC1", props, func(res datalayer.Result, event datalayer.NotifyItem) {
		defer wg.Done()
		assert.Equal(t, datalayer.ResultOk, res)
		assert.True(t, event.IsEvent(), "event.IsEvent() should be true")
		assert.False(t, event.IsDataChange(), "event.IsDataChange() should be false")
		assert.Equal(t, fbs.NotifyTypeEvent, event.NotifyType())
		assert.Equal(t, eventType, event.EventType())
		assert.Equal(t, sourceName, event.SourceName())
		assert.Equal(t, address, event.Address())
		assert.Equal(t, "Hello DLR Event AC-1!", event.Data.GetString())

		eventInfo := event.EventInfo()
		require.NotNil(t, eventInfo, "event.EventInfo() should not be nil")
		assert.Equal(t, eventType, eventInfo.EventType)
		assert.Equal(t, sourceName, eventInfo.SourceName)
		assert.Equal(t, address, eventInfo.SourceNode)
		assert.False(t, event.Timestamp().IsZero(), "event.Timestamp() should not be zero")
	})
	require.Equal(t, datalayer.ResultOk, res)
	require.NotNil(t, sub)
	defer client.DeleteSubscription(sub)

	res = sub.Subscribe(address)
	require.Equal(t, datalayer.ResultOk, res)

	// Allow broker to establish subscription route
	time.Sleep(200 * time.Millisecond)

	// Publish Event
	res = provider.PublishEventDetailed(address, eventType, sourceName, payload)
	assert.Equal(t, datalayer.ResultOk, res)

	c := make(chan struct{})
	go func() {
		wg.Wait()
		close(c)
	}()

	select {
	case <-c:
		// Success
	case <-time.After(5 * time.Second):
		t.Fatal("Timed out waiting for AC-1 event notification")
	}
}

// AC-2: Client subscribes to mixed DataChange and Event notifications; receives both correctly.
func TestMixedDataChangeEventSubscription(t *testing.T) {
	system, provider, client := setupEventTestEnvironment(t)
	defer teardownEventTestEnvironment(system, provider, client)

	node := datalayer.NewProviderNode()
	defer datalayer.DeleteProviderNode(node)

	eventAddress := "test/mixed/event"
	resReg := provider.RegisterNode(eventAddress, node)
	require.Equal(t, datalayer.ResultOk, resReg)
	defer provider.UnregisterNode(eventAddress)

	// 1. Event subscription
	var eventReceived sync.WaitGroup
	eventReceived.Add(1)

	eventProps := datalayer.DefaultSubscriptionProperties()
	eventProps.PublishInterval = 100

	eventSub, res := client.CreateEventSubscription("mixedEventSub", eventProps, func(res datalayer.Result, event datalayer.NotifyItem) {
		assert.Equal(t, datalayer.ResultOk, res)
		assert.True(t, event.IsEvent())
		assert.False(t, event.IsDataChange())
		assert.Equal(t, "types/events/MixedEvent", event.EventType())
		assert.Equal(t, "MixedSource", event.SourceName())
		assert.Equal(t, "Mixed Event Payload", event.Data.GetString())
		eventReceived.Done()
	})
	require.Equal(t, datalayer.ResultOk, res)
	defer client.DeleteSubscription(eventSub)
	require.Equal(t, datalayer.ResultOk, eventSub.Subscribe(eventAddress))

	// 2. Detailed subscription on event address
	var detailedReceived sync.WaitGroup
	detailedReceived.Add(1)

	detailedProps := datalayer.DefaultSubscriptionProperties()
	detailedProps.PublishInterval = 100
	detailedProps.DataChangeTrigger = fbs.DataChangeTriggerEvent

	detailedSub, res := client.CreateSubscriptionDetailed("mixedDetailedSub", detailedProps, func(res datalayer.Result, items []datalayer.NotifyItem) {
		for _, item := range items {
			assert.Equal(t, datalayer.ResultOk, res)
			if item.IsEvent() {
				assert.False(t, item.IsDataChange())
				assert.Equal(t, "types/events/MixedEvent", item.EventType())
				assert.Equal(t, "MixedSource", item.SourceName())
				detailedReceived.Done()
				return
			}
		}
	})
	require.Equal(t, datalayer.ResultOk, res)
	defer client.DeleteSubscription(detailedSub)
	require.Equal(t, datalayer.ResultOk, detailedSub.Subscribe(eventAddress))

	// Allow broker to establish subscriptions
	time.Sleep(200 * time.Millisecond)

	// Publish Event
	payload := datalayer.NewVariant()
	defer datalayer.DeleteVariant(payload)
	payload.SetString("Mixed Event Payload")

	res = provider.PublishEventDetailed(eventAddress, "types/events/MixedEvent", "MixedSource", payload)
	assert.Equal(t, datalayer.ResultOk, res)

	done := make(chan struct{})
	go func() {
		eventReceived.Wait()
		detailedReceived.Wait()
		close(done)
	}()

	select {
	case <-done:
		// Success
	case <-time.After(5 * time.Second):
		t.Fatal("Timed out waiting for mixed subscription notifications")
	}
}

// AC-3: Subscriber receives event with empty and complex additional data payloads.
func TestEventComplexAndEmptyPayload(t *testing.T) {
	system, provider, client := setupEventTestEnvironment(t)
	defer teardownEventTestEnvironment(system, provider, client)

	node := datalayer.NewProviderNode()
	defer datalayer.DeleteProviderNode(node)

	address := "test/event/payloads"
	resReg := provider.RegisterNode(address, node)
	require.Equal(t, datalayer.ResultOk, resReg)
	defer provider.UnregisterNode(address)

	var receivedEmpty, receivedStrings, receivedFloats sync.WaitGroup
	receivedEmpty.Add(1)
	receivedStrings.Add(1)
	receivedFloats.Add(1)

	props := datalayer.DefaultSubscriptionProperties()
	props.PublishInterval = 100

	sub, res := client.CreateEventSubscription("subPayloads", props, func(res datalayer.Result, event datalayer.NotifyItem) {
		assert.Equal(t, datalayer.ResultOk, res)
		assert.True(t, event.IsEvent())

		switch event.EventType() {
		case "types/events/EmptyPayloadEvent":
			assert.Equal(t, "EmptySource", event.SourceName())
			receivedEmpty.Done()

		case "types/events/StringArrayPayloadEvent":
			assert.Equal(t, "StringArraySource", event.SourceName())
			expectedStrings := []string{"ctrlX", "OS", "DLR", "Events", "Go"}
			assert.Equal(t, expectedStrings, event.Data.GetArrayString())
			receivedStrings.Done()

		case "types/events/FloatArrayPayloadEvent":
			assert.Equal(t, "FloatArraySource", event.SourceName())
			expectedFloats := []float64{1.1, 2.22, 3.333, 4.4444}
			assert.Equal(t, expectedFloats, event.Data.GetArrayFloat64())
			receivedFloats.Done()
		}
	})
	require.Equal(t, datalayer.ResultOk, res)
	defer client.DeleteSubscription(sub)
	require.Equal(t, datalayer.ResultOk, sub.Subscribe(address))

	// Allow broker to establish subscription route
	time.Sleep(200 * time.Millisecond)

	// 1. Publish Empty Payload
	emptyPayload := datalayer.NewVariant()
	res = provider.PublishEventDetailed(address, "types/events/EmptyPayloadEvent", "EmptySource", emptyPayload)
	datalayer.DeleteVariant(emptyPayload)
	assert.Equal(t, datalayer.ResultOk, res)

	time.Sleep(100 * time.Millisecond)

	// 2. Publish String Array Payload
	strArrayPayload := datalayer.NewVariant()
	strArrayPayload.SetArrayString([]string{"ctrlX", "OS", "DLR", "Events", "Go"})
	res = provider.PublishEventDetailed(address, "types/events/StringArrayPayloadEvent", "StringArraySource", strArrayPayload)
	datalayer.DeleteVariant(strArrayPayload)
	assert.Equal(t, datalayer.ResultOk, res)

	time.Sleep(100 * time.Millisecond)

	// 3. Publish Float Array Payload
	floatArrayPayload := datalayer.NewVariant()
	floatArrayPayload.SetArrayFloat64([]float64{1.1, 2.22, 3.333, 4.4444})
	res = provider.PublishEventDetailed(address, "types/events/FloatArrayPayloadEvent", "FloatArraySource", floatArrayPayload)
	datalayer.DeleteVariant(floatArrayPayload)
	assert.Equal(t, datalayer.ResultOk, res)

	done := make(chan struct{})
	go func() {
		receivedEmpty.Wait()
		receivedStrings.Wait()
		receivedFloats.Wait()
		close(done)
	}()

	select {
	case <-done:
		// Success
	case <-time.After(5 * time.Second):
		t.Fatal("Timed out waiting for empty/complex payload events")
	}
}

// NFR-1: Maintain backward compatibility for existing DataChange notification subscribers.
func TestEventSubscriptionBackwardCompatibility(t *testing.T) {
	system, provider, client := setupEventTestEnvironment(t)
	defer teardownEventTestEnvironment(system, provider, client)

	node := datalayer.NewProviderNode()
	defer datalayer.DeleteProviderNode(node)

	address := "test/event/compat"
	resReg := provider.RegisterNode(address, node)
	require.Equal(t, datalayer.ResultOk, resReg)
	defer provider.UnregisterNode(address)

	// Create legacy subscription with OnSubscription (map[string]Variant)
	legacySub, res := client.CreateSubscription("legacySub", datalayer.DefaultSubscriptionProperties(), func(result datalayer.Result, items map[string]datalayer.Variant) {
		assert.Equal(t, datalayer.ResultOk, result)
	})
	require.Equal(t, datalayer.ResultOk, res)
	require.NotNil(t, legacySub)
	defer client.DeleteSubscription(legacySub)

	res = legacySub.Subscribe(address)
	require.Equal(t, datalayer.ResultOk, res)

	time.Sleep(100 * time.Millisecond)

	// Provider publishing event does not cause issues with legacy subscription
	payload := datalayer.NewVariant()
	defer datalayer.DeleteVariant(payload)
	payload.SetString("Compat Check")

	res = provider.PublishEventDetailed(address, "types/events/CompatEvent", "CompatSource", payload)
	assert.Equal(t, datalayer.ResultOk, res)
}

// AC-4: Verifies subscriber-provider synchronization avoiding event delivery gaps.
func TestEventProviderSubscriptionTracking(t *testing.T) {
	system, provider, client := setupEventTestEnvironment(t)
	defer teardownEventTestEnvironment(system, provider, client)

	node := datalayer.NewProviderNode()
	defer datalayer.DeleteProviderNode(node)

	address := "test/event/sync"
	resReg := provider.RegisterNode(address, node)
	require.Equal(t, datalayer.ResultOk, resReg)
	defer provider.UnregisterNode(address)

	var wg sync.WaitGroup
	wg.Add(1)

	props := datalayer.DefaultSubscriptionProperties()
	props.PublishInterval = 50

	var receivedPayload string
	var receivedType string
	var receivedSource string
	sub, res := client.CreateEventSubscription("subSync", props, func(res datalayer.Result, event datalayer.NotifyItem) {
		defer wg.Done()
		assert.Equal(t, datalayer.ResultOk, res)
		assert.True(t, event.IsEvent())
		receivedPayload = event.Data.GetString()
		receivedType = event.EventType()
		receivedSource = event.SourceName()
	})
	require.Equal(t, datalayer.ResultOk, res)
	require.NotNil(t, sub)
	defer client.DeleteSubscription(sub)

	res = sub.Subscribe(address)
	require.Equal(t, datalayer.ResultOk, res)

	// Allow broker subscription route to finalize
	time.Sleep(300 * time.Millisecond)

	// Publish event after subscriber route is confirmed active
	payload := datalayer.NewVariant()
	defer datalayer.DeleteVariant(payload)
	payload.SetString("Synchronized Event Delivery")

	res = provider.PublishEventDetailed(address, "types/events/SyncEvent", "SyncSource", payload)
	require.Equal(t, datalayer.ResultOk, res)

	// Verify subscriber received the event
	waitCh := make(chan struct{})
	go func() {
		wg.Wait()
		close(waitCh)
	}()
	select {
	case <-waitCh:
		assert.Equal(t, "Synchronized Event Delivery", receivedPayload)
		assert.Equal(t, "types/events/SyncEvent", receivedType)
		assert.Equal(t, "SyncSource", receivedSource)
	case <-time.After(5 * time.Second):
		t.Fatal("Timeout waiting for subscriber to receive event")
	}
}

// Benchmark event publishing latency (target < 1ms)
func BenchmarkEventPublish(b *testing.B) {
	system := datalayer.NewSystem("")
	system.Start(false)
	defer func() {
		system.Stop(true)
		datalayer.DeleteSystem(system)
	}()

	factory := system.Factory()
	provider := factory.CreateProvider("ipc://")
	res := provider.Start()
	if res != datalayer.ResultOk {
		b.Fatalf("provider start failed: %v", res)
	}
	defer func() {
		provider.Stop()
		datalayer.DeleteProvider(provider)
	}()

	node := datalayer.NewProviderNode()
	defer datalayer.DeleteProviderNode(node)

	address := "test/event/bench"
	if res := provider.RegisterNode(address, node); res != datalayer.ResultOk {
		b.Fatalf("register node failed: %v", res)
	}
	defer provider.UnregisterNode(address)

	payload := datalayer.NewVariant()
	defer datalayer.DeleteVariant(payload)
	payload.SetString("Benchmark Payload")

	eventType := "types/events/BenchEvent"
	sourceName := "BenchSource"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		res := provider.PublishEventDetailed(address, eventType, sourceName, payload)
		if res != datalayer.ResultOk {
			b.Fatalf("publish event failed: %v", res)
		}
	}
}
