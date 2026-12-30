// Copyright 2019-present Facebook
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package entgql_test

import (
	"os/exec"
	"strings"
	"testing"
)

// TestBug9_TodoFixtureBuilds guards Bug 9 in the entgql collection-subpkg
// dispatch.
//
// Bug 9: when ent's PR 6 (per-entity sub-packages) is in effect, the gen-root
// `ent` package exposes types like `*<Entity>Query` as Go type aliases to the
// per-entity sub-package's concrete `*Query`. entgql's WithSplitGoFiles(true)
// emits `gen/gql_collection_<entity>.go` and similar files that declare methods
// on those `*<Entity>Query` aliases inside the `ent` package — Go forbids that
// ("cannot define new methods on non-local type"). The same diagnostic surfaces
// on aliased enum types (e.g. `Status`) that entgql decorates with
// MarshalGQL/UnmarshalGQL methods.
//
// The test runs `go build` against the entgql/fixtures/todo fixture and fails
// with the Bug 9 diagnostic ("cannot define new methods on non-local type") if
// that error comes back.
//
// `go test` sets the test process's working dir to the test package's dir
// (`entgql/`), so we set Dir to ".." (the contrib repo root) before running
// `go build`.
func TestBug9_TodoFixtureBuilds(t *testing.T) {
	cmd := exec.Command("go", "build", "./entgql/fixtures/todo/ent/...")
	cmd.Dir = ".."
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Logf("go build output:\n%s", out)
		if strings.Contains(string(out), "cannot define new methods on non-local type") {
			t.Fatal("Bug 9 active: cannot define new methods on non-local type.")
		}
		t.Fatalf("unexpected build failure: %v\n%s", err, out)
	}
}
