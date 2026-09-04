// Package assistant orchestrates conversations, cache, and prompt execution.
package assistant

import (
	"context"
	"errors"

	"github.com/omarluq/librecode/internal/compaction"
	"github.com/omarluq/librecode/internal/database"
)

const (
	compactionSourceCore      = "core"
	compactionSourceExtension = "extension"
)

var errNoCompactionDecision = errors.New("no compaction lifecycle decision")

type compactionLifecycleDecision struct {
	Details          map[string]any
	Summary          string
	FirstKeptEntryID string
	FromHook         bool
}

func (runtime *Runtime) dispatchBeforeCompaction(
	_ context.Context,
	_ string,
	_ string,
	_ *compaction.Plan,
	_ compaction.Operation,
) (*compactionLifecycleDecision, error) {
	return nil, errNoCompactionDecision
}

func (runtime *Runtime) dispatchAfterCompaction(
	_ context.Context,
	_ string,
	_ string,
	_ *database.EntryEntity,
	_ *compaction.Plan,
	_ compaction.Operation,
	_ bool,
) {
}
