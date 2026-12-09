/*
Copyright 2026 The Kubernetes Authors All rights reserved.
Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at
    http://www.apache.org/licenses/LICENSE-2.0
Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package discovery

import (
	"testing"

	"k8s.io/apimachinery/pkg/runtime/schema"
)

// TestReproNoopCRDUpdateTriggersRebuild demonstrates OCPBUGS-138357 / upstream
// #3128 on unfixed code: an annotation/status-only CRD update must not stop
// reflectors or mark the cache dirty (which rebuilds every store).
//
// This test only uses APIs that exist on OpenShift main before #3135. It replays
// the pre-fix UpdateFunc (RemoveFromMap + AppendToMap with identical GVKPs,
// then WasUpdated = true). Expect FAIL on unfixed main; do not keep this as a
// permanent regression on the fix branch (call applyCRDUpdate there instead).
func TestReproNoopCRDUpdateTriggersRebuild(t *testing.T) {
	gvkp := groupVersionKindPlural{
		GroupVersionKind: schema.GroupVersionKind{Group: "example.com", Version: "v1", Kind: "Foo"},
		Plural:           "foos",
	}
	r := &CRDiscoverer{}
	r.AppendToMap(gvkp)
	ch := r.GVKToReflectorStopChanMap[gvkp.GroupVersionKind.String()]

	// Same steps as the pre-fix UpdateFunc, with identical old/new GVKs.
	r.SafeWrite(func() {
		r.RemoveFromMap(gvkp)
		r.AppendToMap(gvkp)
		r.WasUpdated = true
	})

	select {
	case <-ch:
		t.Error("BUG: no-op CRD update closed the live reflector stop channel")
	default:
	}
	if r.WasUpdated {
		t.Error("BUG: no-op CRD update marked the cache dirty -> full store rebuild")
	}
}
