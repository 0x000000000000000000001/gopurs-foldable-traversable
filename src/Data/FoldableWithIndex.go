package foldablewithindex

// Uses gopurs_runtime directly for zero-boxing indexed folds over Value slices.
import "gopurs/output/gopurs_runtime"

func FoldlWithIndexImpl(f func(gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value) gopurs_runtime.Value, z gopurs_runtime.Value, xs []gopurs_runtime.Value) gopurs_runtime.Value {
	acc := z
	for i, v := range xs {
		acc = f(gopurs_runtime.Int(int64(i)), acc, v)
	}
	return acc
}

func FoldrWithIndexImpl(f func(gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value) gopurs_runtime.Value, z gopurs_runtime.Value, xs []gopurs_runtime.Value) gopurs_runtime.Value {
	acc := z
	for i := len(xs) - 1; i >= 0; i-- {
		acc = f(gopurs_runtime.Int(int64(i)), xs[i], acc)
	}
	return acc
}
