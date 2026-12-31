// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !trogonindices

package slices

const trogonIndices = false

func trogonSortIndices[E any](x []E) bool { return false }
