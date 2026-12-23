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
	"testing"

	"github.com/stretchr/testify/require"
)

func TestWithMax_SetsMaxPageSize(t *testing.T) {
	t.Parallel()

	ex, err := NewExtension(WithMax(500))
	require.NoError(t, err)
	require.Equal(t, 500, ex.maxPageSize)
}

func TestWithMax_ZeroIsNoop(t *testing.T) {
	t.Parallel()

	ex, err := NewExtension(WithMax(0))
	require.NoError(t, err)
	require.Equal(t, 0, ex.maxPageSize)
}

func TestWithMax_NegativeReturnsError(t *testing.T) {
	t.Parallel()

	_, err := NewExtension(WithMax(-1))
	require.Error(t, err)
}

func TestWithMax_DefaultIsZero(t *testing.T) {
	t.Parallel()

	ex, err := NewExtension()
	require.NoError(t, err)
	require.Equal(t, 0, ex.maxPageSize)
}
