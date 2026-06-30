package scheduler

import (
	"context"
	"log"
	"time"

	"github.com/webnode/autodoc/internal/app"
)

type Service struct {
	runner *app.Runner
	spec   string
}

func NewService(spec string, runner *app.Runner) *Service {
	return &Service{runner: runner, spec: spec}
}

func (s *Service) Start(ctx context.Context) error {
	log.Printf("scheduler started, daily at %s (hour:minute from cron)", s.spec)

	for {
		next := nextRun(s.spec)
		wait := time.Until(next)
		log.Printf("next run at %s (in %s)", next.Format(time.RFC3339), wait.Round(time.Second))

		select {
		case <-ctx.Done():
			return nil
		case <-time.After(wait):
			log.Println("scheduled run started")
			if err := s.runner.Run(context.Background(), 0); err != nil {
				log.Printf("scheduled run error: %v", err)
			} else {
				log.Println("scheduled run completed")
			}
		}
	}
}

// nextRun parses simple "min hour * * *" or "0 hour * * *" cron (5 fields).
func nextRun(spec string) time.Time {
	hour, minute := 8, 0
	fields := splitFields(spec)
	if len(fields) >= 2 {
		if m := parseInt(fields[0]); m >= 0 {
			minute = m
		}
		if h := parseInt(fields[1]); h >= 0 {
			hour = h
		}
	}
	now := time.Now()
	next := time.Date(now.Year(), now.Month(), now.Day(), hour, minute, 0, 0, now.Location())
	if !next.After(now) {
		next = next.Add(24 * time.Hour)
	}
	return next
}

func parseInt(s string) int {
	n := 0
	ok := false
	for _, r := range s {
		if r >= '0' && r <= '9' {
			n = n*10 + int(r-'0')
			ok = true
		}
	}
	if !ok {
		return -1
	}
	return n
}

func splitFields(spec string) []string {
	var f []string
	var cur string
	for _, r := range spec {
		if r == ' ' || r == '\t' {
			if cur != "" {
				f = append(f, cur)
				cur = ""
			}
		} else {
			cur += string(r)
		}
	}
	if cur != "" {
		f = append(f, cur)
	}
	if len(f) == 6 {
		return f[1:]
	}
	return f
}
