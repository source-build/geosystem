package taskqueue

import (
	"sync"
)

var once sync.Once

func Start() func() {
	var closeFn func()
	once.Do(func() {
		r, err := NewSSEQueue()
		if err != nil {
			panic(err)
		}

		r.Run()

		closeFn = func() {
			r.Close()
		}
	})

	return closeFn
}
