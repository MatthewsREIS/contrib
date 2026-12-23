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

	"github.com/stretchr/testify/require"
	"golang.org/x/tools/imports"
)

func TestPruneUnusedImports(t *testing.T) {
	src := `package p

import (
	"fmt"
	"strings"
	u "github.com/google/uuid"
	_ "embed"
	. "math"
)

func f() string { return fmt.Sprint(u.Nil, Pi) }
`
	out, ok := pruneUnusedImports("p.go", []byte(src), nil)
	require.True(t, ok)
	s := string(out)
	require.NotContains(t, s, `"strings"`)
	require.Contains(t, s, `"fmt"`)
	require.Contains(t, s, `u "github.com/google/uuid"`)
	require.Contains(t, s, `_ "embed"`)
	require.Contains(t, s, `. "math"`)
}

func TestPruneUnusedImportsMissingQualifier(t *testing.T) {
	_, ok := pruneUnusedImports("p.go", []byte("package p\n\nfunc f() { fmt.Println() }\n"), nil)
	require.False(t, ok)
}

func TestPruneUnusedImportsShadowedQualifier(t *testing.T) {
	src := "package p\n\nimport \"strings\"\n\ntype T struct{ Builder int }\n\nfunc f(strings T) int { return strings.Builder }\n"
	out, ok := pruneUnusedImports("p.go", []byte(src), nil)
	require.True(t, ok)
	require.NotContains(t, string(out), `"strings"`)
}

func TestFormatSourceMatchesGoimports(t *testing.T) {
	src := "package p\n\nimport (\n\t\"strings\"\n\t\"github.com/google/uuid\"\n\t\"fmt\"\n)\n\nfunc f() string { return fmt.Sprint(uuid.Nil) }\n"
	want, err := imports.Process("p.go", []byte(src), nil)
	require.NoError(t, err)
	got, err := formatSource("p.go", []byte(src), nil)
	require.NoError(t, err)
	require.Equal(t, string(want), string(got))
}

func TestAssumedPackageName(t *testing.T) {
	for in, want := range map[string]string{
		"fmt":                               "fmt",
		"database/sql/driver":               "driver",
		"github.com/lib/pq":                 "pq",
		"github.com/lestrrat-go/jwx/v2/jwt": "jwt",
		"github.com/jackc/pgx/v5":           "pgx",
		"gopkg.in/yaml.v3":                  "yaml",
		"github.com/foo/go-bar":             "bar",
	} {
		require.Equal(t, want, assumedPackageName(in), in)
	}
}

func TestPruneUnusedImportsSeveral(t *testing.T) {
	src := "package p\n\nimport (\n\t\"bytes\"\n\t\"fmt\"\n\t\"io\"\n\t\"os\"\n\t\"strings\"\n)\n\nfunc f() string { return fmt.Sprint(os.Args) }\n"
	out, ok := pruneUnusedImports("p.go", []byte(src), nil)
	require.True(t, ok)
	s := string(out)
	for _, gone := range []string{`"bytes"`, `"io"`, `"strings"`} {
		require.NotContains(t, s, gone)
	}
	require.Contains(t, s, `"fmt"`)
	require.Contains(t, s, `"os"`)
}

func TestPruneUnusedImportsSiblingValueQualifier(t *testing.T) {
	src := "package p\n\nimport \"fmt\"\n\nfunc f() string { return fmt.Sprint(Field.ID) }\n"
	_, ok := pruneUnusedImports("p.go", []byte(src), nil)
	require.False(t, ok)
	_, ok = pruneUnusedImports("p.go", []byte(src), map[string]map[string]bool{"q": {"Field": true}})
	require.False(t, ok, "a name declared by another package in the directory does not count")
	out, ok := pruneUnusedImports("p.go", []byte(src), map[string]map[string]bool{"p": {"Field": true}})
	require.True(t, ok)
	require.Contains(t, string(out), `"fmt"`)
}

func TestPruneUnusedImportsUppercasePackageQualifier(t *testing.T) {
	src := "package p\n\nimport \"example.com/sdk\"\n\nfunc f() { SDK.Value() }\n"
	_, ok := pruneUnusedImports("p.go", []byte(src), nil)
	require.False(t, ok)
}

func TestPruneUnusedImportsKeepsCgoImport(t *testing.T) {
	src := "package p\n\n// #include <stdio.h>\nimport \"C\"\n\nimport \"fmt\"\n\nfunc f() {}\n"
	out, ok := pruneUnusedImports("p.go", []byte(src), nil)
	require.True(t, ok)
	require.Contains(t, string(out), `import "C"`)
	require.NotContains(t, string(out), `"fmt"`)
}

func TestPackageLevelNames(t *testing.T) {
	src := "package p\n\nimport \"fmt\"\n\nvar A, b = 1, 2\n\nconst C = 1\n\ntype T struct{}\n\nfunc F() { fmt.Println() }\n\nfunc (T) M() {}\n"
	pkg, names := packageLevelNames("p.go", []byte(src))
	require.Equal(t, "p", pkg)
	require.Equal(t, []string{"A", "b", "C", "T", "F"}, names)
	pkg, names = packageLevelNames("p.go", []byte("not go"))
	require.Equal(t, "", pkg)
	require.Nil(t, names)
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
