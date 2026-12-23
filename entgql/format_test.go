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

package entgql

import (
	"os"
	"path/filepath"
	"testing"

	"entgo.io/ent/entc/gen"
	"github.com/stretchr/testify/require"
)

func TestProcessImportsReportsGoimportsFallback(t *testing.T) {
	target, staging := t.TempDir(), t.TempDir()
	e := &Extension{importsDir: target, splitTmpDir: staging}
	src := []byte("package p\n\nvar _ = fmt.Sprint()\n")
	for path, want := range map[string]string{
		filepath.Join(staging, "p.go"):            filepath.Join(target, "p.go"),
		filepath.Join(target, "gqledges", "p.go"): filepath.Join(target, "gqledges", "p.go"),
	} {
		_, err := e.processImports(path, src)
		require.NoError(t, err)
		require.Contains(t, gen.GoimportsFallbacks(), want+": no import for fmt")
	}
}

func TestPackageNamesReadsPromotedDirectory(t *testing.T) {
	target := t.TempDir()
	write := func(name, src string) {
		require.NoError(t, os.WriteFile(filepath.Join(target, name), []byte(src), 0644))
	}
	write("todo.go", "package todo\n\nvar Field struct{ ID int }\n")
	write("todo_test.go", "package todo_test\n\nvar time = 1\n")
	write("notes.txt", "Field")
	staging := t.TempDir()
	e := &Extension{importsDir: target, splitTmpDir: staging}
	require.Equal(t, map[string]map[string]bool{"todo": {"Field": true}}, e.packageNames(filepath.Join(staging, "gql_pagination.go")))
	write("later.go", "package todo\n\nvar Edge int\n")
	require.False(t, e.packageNames(filepath.Join(target, "x.go"))["todo"]["Edge"], "a directory is read once")
}
