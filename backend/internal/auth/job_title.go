package auth

import (
	"log"
	"net/http"
	"slices"

	"golf-maintenance/backend/internal/db"
)

// RequireJobTitle lets through only people whose job title is one of the ones given, and it must
// run after RequireAuth. Its message is never the clock-in one, since the page brings up the
// clock-in screen when it sees that.
func RequireJobTitle(allowedJobTitles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userID, ok := UserIDFromContext(r.Context())
			if !ok {
				http.Error(w, "not authenticated", http.StatusUnauthorized)
				return
			}

			var jobTitle string
			err := db.Pool.QueryRow(
				r.Context(),
				`SELECT COALESCE(job_title::text, '') FROM users WHERE id = $1`,
				userID,
			).Scan(&jobTitle)
			if err != nil {
				log.Printf("error finding the person's job title: %v", err)
				http.Error(w, "could not check your job title", http.StatusInternalServerError)
				return
			}

			if !slices.Contains(allowedJobTitles, jobTitle) {
				http.Error(w, "your job title is not allowed to do this", http.StatusForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
