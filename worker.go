package main

import (
	"context"
	"log"
	"time"
)

func (s *Server) startBackgroundWorker(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	log.Println("Background worker started")

	for {
		select {
		case <-ticker.C:
			s.mu.RLock()
			requests := s.totalRequests
			dbSize := len(s.data)
			errors := s.errorCount
			uptime := time.Since(s.startTime).Round(time.Second)
			s.mu.RUnlock()

			log.Printf("Server Status - Current requests: %d, Database size: %d, Errors: %d, Uptime: %s",
				requests, dbSize, errors, uptime)

		case <-s.shutdownCh:
			log.Println("Background worker stopped")
			return

		case <-ctx.Done():
			log.Println("Background worker stopped")
			return
		}
	}
}
