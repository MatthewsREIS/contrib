// Copyright 2019-present Facebook Inc. All rights reserved.
// This source code is licensed under the Apache 2.0 license found
// in the LICENSE file in the root directory of this source tree.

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
