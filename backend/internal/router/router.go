package router

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"

	"golf-maintenance/backend/internal/auth"
	"golf-maintenance/backend/internal/handlers"
	"golf-maintenance/backend/internal/middleware"
)

func New() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.CORS)

	r.Get("/health", healthHandler)

	r.Post("/login", handlers.Login)
	r.Post("/logout", handlers.Logout)
	r.With(auth.RequireAuth, auth.RequireRole("admin")).Post("/users", handlers.CreateUser)

	r.Group(func(r chi.Router) {
		r.Use(auth.RequireAuth)

		// Open to anyone logged in, on the clock or not
		r.Get("/me", handlers.Me)
		r.Get("/api/my-schedule", handlers.GetMySchedule)
		r.Post("/api/change-password", handlers.ChangePassword)
		r.Post("/clock-in", handlers.ClockIn)
		r.Post("/clock-out", handlers.ClockOut)

		// Admin only. Staff are stopped by their role, and admins skip the clock rule
		r.With(auth.RequireRole("admin")).Get("/api/users", handlers.ListUsers)
		r.With(auth.RequireRole("admin")).Post("/api/schedule", handlers.CreateSchedule)
		r.With(auth.RequireRole("admin")).Post("/api/schedule/repeat", handlers.RepeatSchedule)
		r.With(auth.RequireRole("admin")).Put("/api/schedule/{id}", handlers.UpdateSchedule)
		r.With(auth.RequireRole("admin")).Delete("/api/schedule", handlers.DeleteSchedules)

		// Superintendent and assistant superintendent only. These are job titles, not the admin role,
		// since the master mechanic is an admin who may not change assignments
		r.With(auth.RequireJobTitle("superintendent", "assistant_superintendent")).Put("/api/assignments", handlers.SetAssignments)

		// Work: staff must be clocked in
		r.Group(func(r chi.Router) {
			r.Use(auth.RequireClockedIn)
			r.Get("/api/course", handlers.GetCourse)
			r.Get("/api/equipment", handlers.GetEquipment)
			r.Put("/api/equipment/{id}", handlers.UpdateEquipmentStatus)
			r.Get("/api/schedule", handlers.GetSchedules)
			r.Get("/api/roster", handlers.GetRoster)
			r.Get("/api/hole-tasks", handlers.GetHoleTasks)
			r.Get("/api/holes/{holeId}/marks", handlers.GetHoleMarks)
			r.Put("/api/marks/{featureId}/{taskId}", handlers.SetTaskMark)
			r.Delete("/api/marks/{featureId}/{taskId}", handlers.ClearTaskMark)
			r.Get("/api/course-tasks", handlers.GetCourseTasks)
			r.Get("/api/assignments", handlers.GetAssignments)
			r.Put("/api/course-task-marks/{taskId}", handlers.SetCourseTaskMark)
			r.Delete("/api/course-task-marks/{taskId}", handlers.ClearCourseTaskMark)
		})
	})

	return r
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok", "message": "Hello from Go Golf backend!"})
}
