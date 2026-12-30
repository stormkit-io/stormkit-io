package deployhandlers

import "time"

// SweepStaleUploads runs the stale upload sweep now, whenever the last one ran.
func SweepStaleUploads() {
	uploadSweeper.mu.Lock()
	uploadSweeper.lastRun = time.Time{}
	uploadSweeper.mu.Unlock()

	uploadSweeper.sweep()
}
