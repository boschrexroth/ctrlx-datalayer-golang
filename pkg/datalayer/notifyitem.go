/*
 * SPDX-FileCopyrightText: Bosch Rexroth AG
 *
 * SPDX-License-Identifier: MIT
 */

package datalayer

//#include <stdbool.h>
//#include <stdlib.h>
//#include <system.h>
import "C"
import (
	"time"

	fbs "github.com/boschrexroth/ctrlx-datalayer-golang/v2/pkg/fbs/comm/datalayer"
)

// NotifyItem represents a single notification received from the datalayer.
// It contains the data payload and associated metadata about the notification event.
type NotifyItem struct {
	// Data holds the value of the notified node.
	Data Variant
	info *fbs.NotifyInfoT
}

// Address returns the node address that triggered the notification.
func (ni *NotifyItem) Address() string {
	if ni.info == nil {
		return ""
	}
	return ni.info.Node
}

// NotifyType returns the type of notification (e.g., data change, settings change).
func (ni *NotifyItem) NotifyType() fbs.NotifyType {
	if ni.info == nil {
		return fbs.NotifyTypeData
	}
	return ni.info.NotifyType
}

// Timestamp returns the time at which the notification was generated.
func (ni *NotifyItem) Timestamp() time.Time {
	if ni.info == nil {
		return time.Time{}
	}
	return getTime(int64(ni.info.Timestamp))
}

// EventType returns a string describing the specific event that triggered the notification.
func (ni *NotifyItem) EventType() string {
	if ni.info == nil {
		return ""
	}
	return ni.info.EventType
}

// SequenceNumber returns the monotonically increasing sequence number of the notification,
// which can be used to detect missed or out-of-order notifications.
func (ni *NotifyItem) SequenceNumber() uint64 {
	if ni.info == nil {
		return 0
	}
	return ni.info.SequenceNumber
}

// SourceName returns the name of the source that published the notification.
func (ni *NotifyItem) SourceName() string {
	if ni.info == nil {
		return ""
	}
	return ni.info.SourceName
}

// IsEvent returns true if the notification type is Event.
func (ni *NotifyItem) IsEvent() bool {
	return ni.NotifyType() == fbs.NotifyTypeEvent
}

// IsDataChange returns true if the notification type is Data.
func (ni *NotifyItem) IsDataChange() bool {
	return ni.NotifyType() == fbs.NotifyTypeData
}

// EventInfo returns the event-specific metadata if the notification type is Event.
// Returns nil if not an event or info is missing.
func (ni *NotifyItem) EventInfo() *fbs.EventInfoT {
	if !ni.IsEvent() || ni.info == nil {
		return nil
	}
	// Note: Unpacking event payload requires mapping NotifyInfo to EventInfo
	// This assumes the payload structure follows DLR Event conventions
	return &fbs.EventInfoT{
		EventType:      ni.EventType(),
		SourceNode:     ni.Address(),
		SourceName:     ni.SourceName(),
		Timestamp:      ni.info.Timestamp,
		SequenceNumber: ni.SequenceNumber(),
	}
}
