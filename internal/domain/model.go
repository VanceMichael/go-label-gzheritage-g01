package domain

import "time"

type User struct {
	ID, TenantID, Email, DisplayName string
	Role                             Role
	Active                           bool
	CreatedAt                        time.Time
}
type Tenant struct {
	ID, Name, Timezone string
	CreatedAt          time.Time
}
type Session struct {
	ID, UserID, TokenHash string
	ExpiresAt             time.Time
	RevokedAt             *time.Time
	CreatedAt             time.Time
}
type Exhibition struct {
	ID, TenantID, Title, VenueID            string
	State                                   ExhibitionState
	Version                                 int64
	OpensAt, ClosesAt, CreatedAt, UpdatedAt time.Time
	CreatedBy                               string
}
type Venue struct {
	ID, TenantID, Name, Timezone, Status string
	CreatedAt                            time.Time
}
type DisplayCase struct {
	ID, VenueID, Code, EnvironmentClass, State string
	Capacity                                   int
	Version                                    int64
}
type Artifact struct {
	ID, TenantID, InventoryCode, Title, Sensitivity, OwnerName, CurrentLocation string
	State                                                                       string
	Version                                                                     int64
	CreatedAt                                                                   time.Time
}
type LoanRequest struct {
	ID, TenantID, ExhibitionID, LenderName, IdempotencyKey string
	State                                                  LoanState
	DueAt, CreatedAt, UpdatedAt                            time.Time
	Version                                                int64
}
type LoanItem struct {
	ID, LoanID, ArtifactID string
	State                  string
	SequenceNo             int
}
type ConservationCase struct {
	ID, TenantID, ArtifactID, LoanID, AssignedTo, LeaseToken string
	State                                                    string
	LeaseUntil                                               *time.Time
	Version                                                  int64
	OpenedAt                                                 time.Time
	CompletedAt                                              *time.Time
}
type TransportRun struct {
	ID, TenantID, LoanID, RouteJSON string
	State                           string
	CurrentSequence                 int
	Version                         int64
	CreatedAt                       time.Time
}
type TransportHandoff struct {
	ID, TransportID, FromParty, ToParty, SealCode string
	SequenceNo                                    int
	State                                         string
	ConfirmedAt                                   *time.Time
}
type DisplayAssignment struct {
	ID, ExhibitionID, CaseID, ArtifactID, AssignedBy, State string
	Version                                                 int64
	AssignedAt                                              time.Time
	ReleasedAt                                              *time.Time
}
type Incident struct {
	ID, TenantID, ExhibitionID, ArtifactID, Kind, Severity, Description, OpenedBy, ResolvedBy, ClosedBy string
	State                                                                                               IncidentState
	Version                                                                                             int64
	ResolvedAt, ClosedAt                                                                                *time.Time
	CreatedAt                                                                                           time.Time
}
type AuditEvent struct {
	ID, TenantID, ActorID, RequestID, Action, ObjectType, ObjectID, Outcome, DetailsJSON string
	CreatedAt                                                                            time.Time
}
type OutboxMessage struct {
	ID, TenantID, Topic, PayloadJSON, State, LeaseOwner, LastError string
	Attempts                                                       int
	AvailableAt, LeaseUntil, DeliveredAt, CreatedAt                *time.Time
}

func (s ExhibitionState) String() string { return string(s) }
func (s LoanState) String() string       { return string(s) }
func (s IncidentState) String() string   { return string(s) }
