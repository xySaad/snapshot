package snapshot

type FrozenValue interface {
	Reset()
}

type frozenValue[T any] struct {
	ptr     *T
	initial T
}

func (f *frozenValue[T]) Reset() {
	*f.ptr = f.initial
}
func Freeze[T any](s *Snapshot, ptr *T) {
	_, ok := s.frozenValues[ptr]
	if ok {
		return
	}

	s.frozenValues[ptr] = &frozenValue[T]{
		ptr:     ptr,
		initial: *ptr,
	}
}
