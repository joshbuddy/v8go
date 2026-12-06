package v8go

/*
#include <stdint.h>
#include "isolate.h"
void IsolateUseExplicitMicrotasks(IsolatePtr);
void IsolateSetContinuationTag(IsolatePtr, uint32_t);
uint32_t IsolateContinuationTag(IsolatePtr);
*/
import "C"

// UseExplicitMicrotasks disables automatic microtask checkpoints for the
// isolate. The embedder must call Context.PerformMicrotaskCheckpoint to run
// the default queue. Set the policy before executing application code.
func (i *Isolate) UseExplicitMicrotasks() {
	C.IsolateUseExplicitMicrotasks(i.ptr)
}

// SetContinuationTag updates private isolate data that V8 captures when
// registering a continuation and restores while running it. Zero denotes no
// tag. The embedder must clear or restore the tag when leaving a guest turn.
func (i *Isolate) SetContinuationTag(tag uint32) {
	C.IsolateSetContinuationTag(i.ptr, C.uint32_t(tag))
}

// ContinuationTag returns the current tag, or zero when no tag is set.
// A tag is not proof of liveness; embedders must validate it separately.
func (i *Isolate) ContinuationTag() uint32 {
	return uint32(C.IsolateContinuationTag(i.ptr))
}
