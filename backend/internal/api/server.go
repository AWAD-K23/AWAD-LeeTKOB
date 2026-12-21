package api

import (
	"github.com/alexedwards/scs/v2"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"net/http"
	"time"
)

type Server struct {
	DB          *pgxpool.Pool
	Sessions    *scs.SessionManager
	Origin      string
	BuildCommit string
	admissions  admissionBarrier
	// ReviewRandom is injectable for sampling tests; nil uses crypto/rand.
	ReviewRandom func(int) (int, error)
	// Now supplies server time for publication; nil selects the real clock.
	Now func() time.Time
}

func (s *Server) Routes() http.Handler {
	r := chi.NewRouter()
	r.Get("/version", s.version)
	r.Get("/me", s.me)
	r.Get("/observability", s.observabilityPage)
	r.Get("/observability/labs", s.observabilityLabs)
	r.Get("/observability/labs/{labId}", s.observabilityData)
	r.Get("/people", s.people)
	r.Post("/people", s.createPerson)
	r.Get("/classes/{classId}", s.classDetail)
	r.Get("/submissions", s.submissionHistory)
	r.Get("/classes", s.classes)
	r.Post("/classes", s.createClass)
	r.Get("/labs", s.labs)
	r.Get("/labs/{labId}/review-queue", s.reviewQueue)
	r.Get("/labs/{labId}/publication", s.publicationStatus)
	r.Post("/labs/{labId}/publish", s.publish)
	r.Post("/labs/{labId}/deadline", s.configureDeadline)
	r.Get("/submissions/{submissionId}/published-result", s.publishedResult)
	r.Post("/submissions/{submissionId}/constraints/{constraintId}/appeals", s.createAppeal)
	r.Get("/labs/{labId}/appeals", s.appealQueue)
	r.Post("/labs/{labId}/appeals/{appealId}/decision", s.decideAppeal)
	r.Post("/submissions/{submissionId}/manual-mark", s.correctPublishedMark)
	r.Get("/labs/{labId}/earlier-submissions", s.earlierSubmissions)
	r.Post("/labs/{labId}/submissions/{submissionId}/constraints/{constraintId}/review", s.reviewDecision)
	r.Get("/submissions/{submissionId}", s.submissionStatus)
	r.Post("/classes/{classId}/labs", s.createLab)
	r.Post("/auth/login", s.login)
	r.Post("/auth/logout", s.logout)
	r.Post("/labs/{labId}/enrollments", s.enroll)
	r.Post("/labs/{labId}/submissions", s.submit)

	// Load the session before each request and save any changes afterwards.
	return s.observeHTTP(s.submissionIngress(s.Sessions.LoadAndSave(r)))
}

func (s *Server) validOrigin(r *http.Request) bool {

	// Require exactly one Origin header matching the configured frontend.
	// State-changing handlers use this to reject requests from other origins.
	values := r.Header.Values("Origin")
	return s.Origin != "" && len(values) == 1 && values[0] == s.Origin
}
