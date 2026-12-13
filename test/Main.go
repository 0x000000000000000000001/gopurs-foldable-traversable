package maintest

type neArray struct {
	elems []any
}

func ArrayFrom1UpTo(n int64) []int64 {
	if n <= 0 {
		return []int64{}
	}
	result := make([]int64, n)
	for i := int64(0); i < n; i++ {
		result[i] = i + 1
	}
	return result
}

func ArrayReplicate[A any](n int64, x A) []A {
	if n <= 0 {
		return []A{}
	}
	result := make([]A, n)
	for i := int64(0); i < n; i++ {
		result[i] = x
	}
	return result
}

func MkNEArray[A, R any](nothing R, just func(*neArray) R, arr []A) R {
	if len(arr) > 0 {
		elems := make([]any, len(arr))
		for i, v := range arr {
			elems[i] = v
		}
		return just(&neArray{elems: elems})
	}
	return nothing
}

func FoldMap1NEArray[A, R any](appendFn func(R, R) R, f func(A) R, arr *neArray) R {
	acc := f(arr.elems[0].(A))
	for i := 1; i < len(arr.elems); i++ {
		acc = appendFn(acc, f(arr.elems[i].(A)))
	}
	return acc
}
