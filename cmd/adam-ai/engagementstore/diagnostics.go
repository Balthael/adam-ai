package engagementstore

import (
	"errors"
	"fmt"
)

var ErrCleanupPending = errors.New("cleanup pending")
var ErrSyncUnconfirmed = errors.New("durability unconfirmed")

// RejectedEntries accompanies only a completed directory scan. The returned
// summaries are verified; callers must not present this as a complete list.
type RejectedEntries int

func (n RejectedEntries) Error() string {
	if n == 1 {
		return "1 unverified entry omitted"
	}
	return fmt.Sprintf("%d unverified entries omitted", n)
}
