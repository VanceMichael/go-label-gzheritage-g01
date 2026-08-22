package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/VanceMichael/gzheritage/internal/audit"
	"github.com/VanceMichael/gzheritage/internal/conservation"
	"github.com/VanceMichael/gzheritage/internal/domain"
	"github.com/VanceMichael/gzheritage/internal/exhibition"
	"github.com/VanceMichael/gzheritage/internal/identity"
	"github.com/VanceMichael/gzheritage/internal/incident"
	"github.com/VanceMichael/gzheritage/internal/loan"
	"github.com/VanceMichael/gzheritage/internal/middleware"
	"github.com/VanceMichael/gzheritage/internal/query"
	"github.com/VanceMichael/gzheritage/internal/request"
	"github.com/VanceMichael/gzheritage/internal/storage/sqlite"
	"github.com/VanceMichael/gzheritage/internal/transport"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

type Server struct {
	store        *sqlite.Store
	identity     *identity.Service
	exhibitions  *exhibition.Service
	loans        *loan.Service
	conservation *conservation.Service
	transport    *transport.Service
	incidents    *incident.Service
	audit        *audit.Service
	query        *query.Service
	tenantID     string
	logger       *slog.Logger
}
type Dependencies struct {
	Store        *sqlite.Store
	Identity     *identity.Service
	Exhibitions  *exhibition.Service
	Loans        *loan.Service
	Conservation *conservation.Service
	Transport    *transport.Service
	Incidents    *incident.Service
	Audit        *audit.Service
	Query        *query.Service
	TenantID     string
	Logger       *slog.Logger
}

func New(d Dependencies) *Server {
	return &Server{store: d.Store, identity: d.Identity, exhibitions: d.Exhibitions, loans: d.Loans, conservation: d.Conservation, transport: d.Transport, incidents: d.Incidents, audit: d.Audit, query: d.Query, tenantID: d.TenantID, logger: d.Logger}
}
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.health)
	mux.HandleFunc("GET /readyz", s.ready)
	mux.HandleFunc("POST /v1/login", s.login)
	mux.Handle("POST /v1/logout", s.auth(http.HandlerFunc(s.logout)))
	mux.Handle("/v1/", s.auth(http.HandlerFunc(s.api)))
	var h http.Handler = mux
	h = middleware.Recovery(s.logger, h)
	h = middleware.RequestID(h)
	return h
}
func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}
func (s *Server) ready(w http.ResponseWriter, r *http.Request) {
	if err := s.store.Ping(r.Context()); err != nil {
		writeError(w, r, fmt.Errorf("ready: %w", domain.ErrUnavailable))
		return
	}
	h, err := s.store.Health(r.Context())
	if err != nil {
		writeError(w, r, err)
		return
	}
	_ = json.NewEncoder(w).Encode(h)
}
func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var in struct{ Email, Password string }
	if err := decode(r, &in); err != nil {
		writeError(w, r, domain.ErrInvalid)
		return
	}
	u, tok, err := s.identity.Login(r.Context(), s.tenantID, in.Email, in.Password)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"token": tok, "user": u})
}
func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	tok := bearer(r)
	if tok == "" {
		writeError(w, r, domain.ErrForbidden)
		return
	}
	if err := s.identity.Logout(r.Context(), tok); err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusNoContent, nil)
}
func (s *Server) auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tok := bearer(r)
		if tok == "" {
			writeError(w, r, domain.ErrForbidden)
			return
		}
		u, err := s.identity.Authenticate(r.Context(), tok)
		if err != nil {
			writeError(w, r, domain.ErrForbidden)
			return
		}
		next.ServeHTTP(w, r.WithContext(request.WithUser(r.Context(), u)))
	})
}
func (s *Server) api(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/v1/")
	u, _ := request.User(r.Context())
	user := u.(domain.User)
	switch {
	case r.Method == "GET" && path == "audit/timeline":
		s.auditTimeline(w, r, user)
	case r.Method == "GET" && strings.HasPrefix(path, "artifacts/"):
		s.artifact(w, r, user, strings.TrimPrefix(path, "artifacts/"))
	case r.Method == "POST" && path == "exhibitions":
		s.createExhibition(w, r, user)
	case r.Method == "POST" && strings.HasSuffix(path, "/transition"):
		s.transitionExhibition(w, r, user, strings.TrimSuffix(path, "/transition"))
	case r.Method == "POST" && path == "loans":
		s.createLoan(w, r, user)
	case r.Method == "POST" && strings.HasSuffix(path, "/approve"):
		s.approveLoan(w, r, user, strings.TrimSuffix(path, "/approve"))
	case r.Method == "POST" && strings.HasSuffix(path, "/receive"):
		s.receiveLoan(w, r, user, strings.TrimSuffix(path, "/receive"))
	case r.Method == "POST" && strings.HasSuffix(path, "/return"):
		s.returnLoan(w, r, user, strings.TrimSuffix(path, "/return"))
	case r.Method == "POST" && path == "incidents":
		s.openIncident(w, r, user)
	case r.Method == "POST" && strings.HasSuffix(path, "/incident-transition"):
		s.transitionIncident(w, r, user, strings.TrimSuffix(path, "/incident-transition"))
	default:
		writeError(w, r, domain.ErrNotFound)
	}
}
func (s *Server) artifact(w http.ResponseWriter, r *http.Request, u domain.User, id string) {
	a, err := s.query.Artifact(r.Context(), u.TenantID, id)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, 200, a)
}
func (s *Server) createExhibition(w http.ResponseWriter, r *http.Request, u domain.User) {
	if !u.Role.Can("exhibition.write") {
		writeError(w, r, domain.ErrForbidden)
		return
	}
	var in struct {
		Title, VenueID    string
		OpensAt, ClosesAt time.Time
	}
	if err := decode(r, &in); err != nil {
		writeError(w, r, domain.ErrInvalid)
		return
	}
	e, err := s.exhibitions.Create(r.Context(), u.TenantID, in.Title, in.VenueID, u.ID, in.OpensAt, in.ClosesAt)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, 201, e)
}
func (s *Server) transitionExhibition(w http.ResponseWriter, r *http.Request, u domain.User, id string) {
	if !u.Role.Can("exhibition.write") {
		writeError(w, r, domain.ErrForbidden)
		return
	}
	var in struct{ State domain.ExhibitionState }
	if err := decode(r, &in); err != nil {
		writeError(w, r, domain.ErrInvalid)
		return
	}
	e, err := s.exhibitions.Transition(r.Context(), u.TenantID, id, in.State, u.ID, request.ID(r.Context()))
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, 200, e)
}
func (s *Server) createLoan(w http.ResponseWriter, r *http.Request, u domain.User) {
	if !u.Role.Can("loan.write") {
		writeError(w, r, domain.ErrForbidden)
		return
	}
	var in struct {
		ExhibitionID, LenderName, IdempotencyKey string
		DueAt                                    time.Time
		ArtifactIDs                              []string
	}
	if err := decode(r, &in); err != nil {
		writeError(w, r, domain.ErrInvalid)
		return
	}
	l, err := s.loans.Create(r.Context(), u.TenantID, in.ExhibitionID, in.LenderName, in.IdempotencyKey, in.DueAt, in.ArtifactIDs, u.ID, request.ID(r.Context()))
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, 201, l)
}
func (s *Server) approveLoan(w http.ResponseWriter, r *http.Request, u domain.User, id string) {
	if !u.Role.Can("loan.approve") {
		writeError(w, r, domain.ErrForbidden)
		return
	}
	l, err := s.loans.Approve(r.Context(), u.TenantID, id, u.ID, request.ID(r.Context()))
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, 200, l)
}
func (s *Server) receiveLoan(w http.ResponseWriter, r *http.Request, u domain.User, id string) {
	if !u.Role.Can("loan.write") {
		writeError(w, r, domain.ErrForbidden)
		return
	}
	var in struct{ Checks map[string]string }
	if err := decode(r, &in); err != nil {
		writeError(w, r, domain.ErrInvalid)
		return
	}
	l, err := s.loans.ReceiveBatch(r.Context(), u.TenantID, id, u.ID, request.ID(r.Context()), in.Checks)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, 200, l)
}
func (s *Server) returnLoan(w http.ResponseWriter, r *http.Request, u domain.User, id string) {
	if !u.Role.Can("loan.write") {
		writeError(w, r, domain.ErrForbidden)
		return
	}
	l, err := s.loans.Return(r.Context(), u.TenantID, id, u.ID, request.ID(r.Context()))
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, 200, l)
}
func (s *Server) openIncident(w http.ResponseWriter, r *http.Request, u domain.User) {
	if !u.Role.Can("incident.write") {
		writeError(w, r, domain.ErrForbidden)
		return
	}
	var in struct{ ExhibitionID, ArtifactID, Kind, Severity, Description string }
	if err := decode(r, &in); err != nil {
		writeError(w, r, domain.ErrInvalid)
		return
	}
	i, err := s.incidents.Open(r.Context(), u.TenantID, in.ExhibitionID, in.ArtifactID, in.Kind, in.Severity, in.Description, u.ID)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, 201, i)
}
func (s *Server) transitionIncident(w http.ResponseWriter, r *http.Request, u domain.User, id string) {
	if !u.Role.Can("incident.write") {
		writeError(w, r, domain.ErrForbidden)
		return
	}
	var in struct {
		State    domain.IncidentState
		Evidence []string
	}
	if err := decode(r, &in); err != nil {
		writeError(w, r, domain.ErrInvalid)
		return
	}
	i, err := s.incidents.Transition(r.Context(), u.TenantID, id, in.State, u.ID, in.Evidence)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, 200, i)
}
func (s *Server) auditTimeline(w http.ResponseWriter, r *http.Request, u domain.User) {
	if !u.Role.Can("audit.read") {
		writeError(w, r, domain.ErrForbidden)
		return
	}
	events, err := s.audit.Timeline(r.Context(), u.TenantID, 50)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, 200, map[string]any{"items": events})
}
func bearer(r *http.Request) string {
	v := r.Header.Get("Authorization")
	if strings.HasPrefix(v, "Bearer ") {
		return strings.TrimSpace(strings.TrimPrefix(v, "Bearer "))
	}
	return ""
}
func decode(r *http.Request, v any) error {
	defer r.Body.Close()
	dec := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	dec.DisallowUnknownFields()
	return dec.Decode(v)
}
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if status != http.StatusNoContent {
		_ = json.NewEncoder(w).Encode(v)
	}
}

var _ = errors.Is
