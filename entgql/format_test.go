// Copyright 2019-present Facebook Inc. All rights reserved.
// This source code is licensed under the Apache 2.0 license found
// in the LICENSE file in the root directory of this source tree.

package entgql

import (
	"path/filepath"
	"testing"

	"entgo.io/ent/entc/gen"
	"github.com/stretchr/testify/require"
)

func TestProcessImportsReportsGoimportsFallback(t *testing.T) {
	path := filepath.Join(t.TempDir(), "p.go")
	_, err := (&Extension{}).processImports(path, []byte("package p\n\nvar _ = fmt.Sprint()\n"))
	require.NoError(t, err)
	require.Contains(t, gen.GoimportsFallbacks(), path+": no import for fmt")
}
