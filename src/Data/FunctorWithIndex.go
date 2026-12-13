package functorwithindex

// Uses gopurs_runtime directly to preserve packed-array fast paths
// (ArrayLength, ArrayAccess, ValueSlice, Apply2).
import "gopurs/output/gopurs_runtime"

func MapWithIndexArray(f gopurs_runtime.Value, xsVal gopurs_runtime.Value) gopurs_runtime.Value {
	n := gopurs_runtime.ArrayLength(xsVal)
	if n == 0 {
		return gopurs_runtime.Array(nil)
	}
	result := make([]gopurs_runtime.Value, n)
	if xsVal.Type == gopurs_runtime.TypeArray {
		xs := gopurs_runtime.ValueSlice(xsVal)
		for i, x := range xs {
			result[i] = gopurs_runtime.Apply2(f, gopurs_runtime.Int(int64(i)), x)
		}
	} else {
		for i := 0; i < n; i++ {
			result[i] = gopurs_runtime.Apply2(f, gopurs_runtime.Int(int64(i)), gopurs_runtime.ArrayAccess(xsVal, i))
		}
	}
	return gopurs_runtime.Array(result)
}
