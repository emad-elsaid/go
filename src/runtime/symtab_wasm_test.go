// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package runtime_test

import (
	"runtime"
	"testing"
)

func TestWasmFuncForPC(t *testing.T) {
	start, end := runtime.WasmTextRange()
	if runtime.FuncForPC(start-1) != nil || runtime.FuncForPC(end) != nil {
		t.Fatal("found a function outside the module")
	}
	for entry := start; entry < end; entry += 1 << 16 {
		last := min(entry+1<<16, end) - 1
		for _, pc := range []uintptr{entry, last} {
			f := runtime.FuncForPC(pc)
			if f == nil || f.Entry() != entry {
				t.Fatalf("FuncForPC(%#x) = %v, want entry %#x", pc, f, entry)
			}
		}
	}
}
