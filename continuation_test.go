package v8go_test

import (
	"reflect"
	"testing"

	v8 "github.com/joshbuddy/v8go"
)

func TestContinuationTag(t *testing.T) {
	iso := v8.NewIsolate()
	defer iso.Dispose()
	iso.UseExplicitMicrotasks()
	var tags []uint32
	global := v8.NewObjectTemplate(iso)
	if err := global.Set("record", v8.NewFunctionTemplate(iso, func(info *v8.FunctionCallbackInfo) *v8.Value {
		defer info.Release()
		tags = append(tags, iso.ContinuationTag())
		return nil
	})); err != nil {
		t.Fatal(err)
	}
	ctx := v8.NewContext(iso, global)
	defer ctx.Close()
	run := func(tag uint32, script string) {
		t.Helper()
		iso.SetContinuationTag(tag)
		defer iso.SetContinuationTag(0)
		value, err := ctx.RunScript(script, "continuation.js")
		if err != nil {
			t.Fatal(err)
		}
		value.Release()
	}
	run(1, `globalThis.p = new Promise(resolve => globalThis.finish = resolve);`)
	run(2, `(async () => { await p; record(); })();`)
	run(0, `p.then(() => record());`)
	run(3, `p.then(() => { record(); Promise.resolve().then(() => record()); });`)
	run(4, `finish(); record();`)
	if !reflect.DeepEqual(tags, []uint32{4}) {
		t.Fatalf("callbacks before explicit checkpoint: %v", tags)
	}
	ctx.PerformMicrotaskCheckpoint()
	if want := []uint32{4, 2, 0, 3, 3}; !reflect.DeepEqual(tags, want) {
		t.Fatalf("callback tags = %v; want %v", tags, want)
	}
	if got := iso.ContinuationTag(); got != 0 {
		t.Fatalf("checkpoint leaked tag: %d", got)
	}
}
