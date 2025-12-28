package snapshot

type Snapshot struct {
	reset        bool
	frozenValues map[any]FrozenValue
}

func NewSnapshot() Snapshot {
	return Snapshot{
		frozenValues: make(map[any]FrozenValue),
	}
}

func (s *Snapshot) BreakPoint(point func()) {
	if s.reset {
		return
	}
	point()
}

func (s *Snapshot) Reset() {
	for _, f := range s.frozenValues {
		f.Reset()
	}
	s.reset = true
}
func (s *Snapshot) Resume() bool {
	if s.reset {
		s.reset = false
		return true
	}

	return false
}

func Retry(maxTries int, callback func(s *Snapshot)) {
	snapshot := NewSnapshot()
outer:
	for {
		for range maxTries {
			callback(&snapshot)
			if snapshot.Resume() {
				continue outer
			}
		}
		break
	}
}
