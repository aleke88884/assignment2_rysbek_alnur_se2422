package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

func (s *Server) postDataHandler(w http.ResponseWriter, r *http.Request) {
	s.incrementRequestCount(r.Method)

	var inputData map[string]string
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&inputData); err != nil {
		s.incrementErrorCount()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"error": "Invalid JSON format",
		})
		return
	}

	s.mu.Lock()
	for key, value := range inputData {
		s.data[key] = value
	}
	s.mu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{
		"status":  "success",
		"message": "Data stored successfully",
	})
}

func (s *Server) getDataHandler(w http.ResponseWriter, r *http.Request) {
	s.incrementRequestCount(r.Method)

	s.mu.RLock()
	dataCopy := make(map[string]string)
	for k, v := range s.data {
		dataCopy[k] = v
	}
	s.mu.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(dataCopy)
}

func (s *Server) deleteDataHandler(w http.ResponseWriter, r *http.Request) {
	s.incrementRequestCount(r.Method)

	key := r.PathValue("key")
	if key == "" {
		s.incrementErrorCount()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"error": "Key is required",
		})
		return
	}

	s.mu.Lock()
	_, exists := s.data[key]
	if exists {
		delete(s.data, key)
	}
	s.mu.Unlock()

	if !exists {
		s.incrementErrorCount()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{
			"error": fmt.Sprintf("Key '%s' not found", key),
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status":  "success",
		"message": fmt.Sprintf("Key '%s' deleted successfully", key),
	})
}

func (s *Server) statsHandler(w http.ResponseWriter, r *http.Request) {
	s.incrementRequestCount(r.Method)

	s.mu.RLock()
	stats := Stats{
		TotalRequests:    s.totalRequests,
		RequestsByMethod: make(map[string]int),
		ErrorCount:       s.errorCount,
		DatabaseSize:     len(s.data),
		ServerUptime:     time.Since(s.startTime).Round(time.Second).String(),
	}
	for method, count := range s.requestsByMethod {
		stats.RequestsByMethod[method] = count
	}
	s.mu.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(stats)
}
