package handlers

import (
	"encoding/json"
	"time"
)

const (
	catalogTTL  = 5 * time.Minute // stops/routes/buses/route details (change rarely)
	rideListTTL = 30 * time.Second
	rideTTL     = 10 * time.Second // single live ride (updates also invalidate)
)

// cachedJSON returns true when a cached value was unmarshalled into target.
func (s *Service) cachedJSON(key string, target any) bool {
	if s.Cache == nil {
		return false
	}
	data, ok := s.Cache.Get(key)
	if !ok {
		return false
	}
	return json.Unmarshal(data, target) == nil
}

func (s *Service) cacheJSON(key string, v any, ttl time.Duration) {
	if s.Cache == nil {
		return
	}
	data, err := json.Marshal(v)
	if err != nil {
		return
	}
	s.Cache.Set(key, data, ttl)
}

// invalidateCache drops every cached catalogue/ride response. It is called
// after any admin mutation that could change those responses, so reads
// after a write never serve stale data (TTLs are just a safety net).
func (s *Service) invalidateCache() {
	if s.Cache == nil {
		return
	}
	for _, pattern := range []string{"catalog:*", "ride:*", "find:*"} {
		s.Cache.DeletePattern(pattern)
	}
}
