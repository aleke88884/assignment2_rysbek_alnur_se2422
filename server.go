package main

import (
	"sync"
	"time"
)

type Server struct {
	mu               sync.RWMutex
	data             map[string]string
	totalRequests    int
	requestsByMethod map[string]int
	errorCount       int
	startTime        time.Time
	shutdownCh       chan struct{}
}

func NewServer() *Server {
	return &Server{
		data:             make(map[string]string),
		requestsByMethod: make(map[string]int),
		startTime:        time.Now(),
		shutdownCh:       make(chan struct{}),
	}
}

func (s *Server) incrementRequestCount(method string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.totalRequests++
	s.requestsByMethod[method]++
}

func (s *Server) incrementErrorCount() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.errorCount++
}
