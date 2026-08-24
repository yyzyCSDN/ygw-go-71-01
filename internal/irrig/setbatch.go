package irrig

func (s *Scheduler) SetBatch(source BatchSource) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.batch = source
}
