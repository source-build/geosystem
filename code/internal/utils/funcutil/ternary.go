package funcutil

func IfElse[V any](t bool, a V, b V) V {
	if t {
		return a
	}
	return b
}
