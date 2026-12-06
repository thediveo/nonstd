// Copyright 2026 Harald Albrecht.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//    http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package sets

import (
	"slices"

	"golang.org/x/exp/collection/set"
)

// Set of elements of type E, which must be comparable; it is now an alias for
// golang's experimental Set type.
//
// Deprecated: use type [set.Set] directly.
type Set[E comparable] set.Set[E]

// New returns a new set for elements of type E, optionally initialized with the
// passed elements.
//
// Deprecated: use [set.Of] instead.
//
//go:fix inline
func New[E comparable](es ...E) Set[E] {
	return Set[E](set.Of(es...))
}

// Add an element to the set. It is no error to add the same element multiple
// times.
//
// Deprecated: use [set.Set.Insert] instead.
//
//go:fix inline
func (s Set[E]) Add(e E) {
	_ = set.Set[E](s).Insert(e)
}

// Delete an element from the set.
//
// Deprecated: use [set.Set.Delete]
//
//go:fix inline
func (s Set[E]) Delete(e E) {
	_ = set.Set[E](s).Delete(e)
}

// Contains returns true if the set contains the specified element, otherwise
// false.
//
// Deprecated: use [set.Set.Contains]
//
//go:fix inline
func (s Set[E]) Contains(e E) bool {
	return set.Set[E](s).Contains(e)
}

// Elements returns the elements of the set, in undefined order.
//
// Deprecated: use [set.Set.All] in combination with [slices.Collect].
//
//go:fix inline
func (s Set[E]) Elements() []E {
	return slices.Collect(set.Set[E](s).All())
}

// String returns a textual representation of the set elements, in the form of
// comma-separated elements between curly “{}” brackets. Please note that the
// order of elements is undefined.
//
// Deprecated: use [set.Set.String]
//
//go:fix inline
func (s Set[E]) String() string {
	return set.Set[E](s).String()
}
