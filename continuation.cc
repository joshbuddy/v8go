#include <stdint.h>

#include "deps/include/v8-isolate.h"
#include "deps/include/v8-locker.h"
#include "deps/include/v8-primitive.h"
#include "isolate.h"

extern "C" {

void IsolateUseExplicitMicrotasks(IsolatePtr iso) {
  v8::Locker locker(iso);
  v8::Isolate::Scope isolate_scope(iso);
  iso->SetMicrotasksPolicy(v8::MicrotasksPolicy::kExplicit);
}

void IsolateSetContinuationTag(IsolatePtr iso, uint32_t tag) {
  v8::Locker locker(iso);
  v8::Isolate::Scope isolate_scope(iso);
  v8::HandleScope handles(iso);
  iso->SetContinuationPreservedEmbedderData(
      tag == 0 ? v8::Local<v8::Value>(v8::Undefined(iso))
               : v8::Local<v8::Value>(v8::Integer::NewFromUnsigned(iso, tag)));
}

uint32_t IsolateContinuationTag(IsolatePtr iso) {
  v8::Locker locker(iso);
  v8::Isolate::Scope isolate_scope(iso);
  v8::HandleScope handles(iso);
  auto value = iso->GetContinuationPreservedEmbedderData();
  return value.IsEmpty() || !value->IsUint32() ? 0
                                              : value.As<v8::Uint32>()->Value();
}

}  // extern "C"
