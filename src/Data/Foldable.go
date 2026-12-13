package foldable

// Uses gopurs_runtime directly to preserve packed-array fast paths
// (ArrayLength, ArrayAccess, ValueSlice, Apply2).
import "gopurs/output/gopurs_runtime"

func FoldrArray(f gopurs_runtime.Value, init gopurs_runtime.Value, xsVal gopurs_runtime.Value) gopurs_runtime.Value {
	n := gopurs_runtime.ArrayLength(xsVal)
	acc := init
	if xsVal.Type == gopurs_runtime.TypeArray {
		xs := gopurs_runtime.ValueSlice(xsVal)
		for i := n - 1; i >= 0; i-- {
			acc = gopurs_runtime.Apply2(f, xs[i], acc)
		}
	} else {
		for i := n - 1; i >= 0; i-- {
			acc = gopurs_runtime.Apply2(f, gopurs_runtime.ArrayAccess(xsVal, i), acc)
		}
	}
	return acc
}

func FoldlArray(f gopurs_runtime.Value, init gopurs_runtime.Value, xsVal gopurs_runtime.Value) gopurs_runtime.Value {
	n := gopurs_runtime.ArrayLength(xsVal)
	acc := init
	if xsVal.Type == gopurs_runtime.TypeArray {
		xs := gopurs_runtime.ValueSlice(xsVal)
		for i := 0; i < n; i++ {
			acc = gopurs_runtime.Apply2(f, acc, xs[i])
		}
	} else {
		for i := 0; i < n; i++ {
			acc = gopurs_runtime.Apply2(f, acc, gopurs_runtime.ArrayAccess(xsVal, i))
		}
	}
	return acc
}
