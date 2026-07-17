package cron

// Schedule decides when a cron job fires.
//
// TODO: replace the `Any` placeholder with robyx/cron expr type; add a parser
// for the "M/H/DOM/MO/DOW" mini-DSL.
type Schedule struct {
	// CrontabSchedule is a 5-field POSIX crontab expression.
	CrontabSchedule string
	// OncePerDuration is a Go duration string ("15m", "1h30m").
	OncePerDuration string
}
