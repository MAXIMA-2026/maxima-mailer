// internal/mailer/ratelimit.go
package mailer

import "golang.org/x/time/rate"

// Resend allows 10 req/sec — stay under that across ALL workers combined.
var limiter = rate.NewLimiter(rate.Limit(5), 1) // 5/sec to leave headroom