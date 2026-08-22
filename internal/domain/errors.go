package domain

import "errors"

var (
	ErrNotFound      = errors.New("gzheritage: not found")
	ErrConflict      = errors.New("gzheritage: conflict")
	ErrForbidden     = errors.New("gzheritage: forbidden")
	ErrInvalid       = errors.New("gzheritage: invalid")
	ErrState         = errors.New("gzheritage: invalid state transition")
	ErrUnavailable   = errors.New("gzheritage: dependency unavailable")
	ErrCancelled     = errors.New("gzheritage: cancelled")
	ErrLeaseHeld     = errors.New("gzheritage: lease held")
	ErrCapacity      = errors.New("gzheritage: capacity unavailable")
	ErrAlreadyExists = errors.New("gzheritage: already exists")
)

type Role string

const (
	RoleCurator     Role = "curator"
	RoleRegistrar   Role = "registrar"
	RoleConservator Role = "conservator"
	RoleSecurity    Role = "security"
	RoleAuditor     Role = "auditor"
	RoleAdmin       Role = "admin"
)

func (r Role) Can(action string) bool {
	switch r {
	case RoleAdmin:
		return true
	case RoleCurator:
		return action == "exhibition.write" || action == "loan.approve" || action == "layout.write"
	case RoleRegistrar:
		return action == "loan.write" || action == "transport.write" || action == "display.write"
	case RoleConservator:
		return action == "conservation.write" || action == "inspection.write"
	case RoleSecurity:
		return action == "incident.write" || action == "display.write"
	case RoleAuditor:
		return action == "audit.read"
	default:
		return false
	}
}

type ExhibitionState string

const (
	ExhibitionDraft      ExhibitionState = "draft"
	ExhibitionApproved   ExhibitionState = "approved"
	ExhibitionInstalling ExhibitionState = "installing"
	ExhibitionOpen       ExhibitionState = "open"
	ExhibitionClosing    ExhibitionState = "closing"
	ExhibitionArchived   ExhibitionState = "archived"
)

func (s ExhibitionState) Next(target ExhibitionState) bool {
	allowed := map[ExhibitionState]map[ExhibitionState]bool{
		ExhibitionDraft:      {ExhibitionApproved: true},
		ExhibitionApproved:   {ExhibitionInstalling: true},
		ExhibitionInstalling: {ExhibitionOpen: true},
		ExhibitionOpen:       {ExhibitionClosing: true},
		ExhibitionClosing:    {ExhibitionArchived: true},
	}
	return allowed[s][target]
}

type LoanState string

const (
	LoanRequested LoanState = "requested"
	LoanApproved  LoanState = "approved"
	LoanInTransit LoanState = "in_transit"
	LoanReceived  LoanState = "received"
	LoanOnDisplay LoanState = "on_display"
	LoanReturning LoanState = "returning"
	LoanReturned  LoanState = "returned"
	LoanCancelled LoanState = "cancelled"
)

func (s LoanState) Next(target LoanState) bool {
	allowed := map[LoanState]map[LoanState]bool{
		LoanRequested: {LoanApproved: true, LoanCancelled: true}, LoanApproved: {LoanInTransit: true, LoanCancelled: true},
		LoanInTransit: {LoanReceived: true}, LoanReceived: {LoanOnDisplay: true, LoanReturning: true},
		LoanOnDisplay: {LoanReturning: true}, LoanReturning: {LoanReturned: true},
	}
	return allowed[s][target]
}

type IncidentState string

const (
	IncidentOpen          IncidentState = "open"
	IncidentInvestigating IncidentState = "investigating"
	IncidentResolved      IncidentState = "resolved"
	IncidentClosed        IncidentState = "closed"
)

func (s IncidentState) Next(target IncidentState) bool {
	return map[IncidentState]map[IncidentState]bool{
		IncidentOpen: {IncidentInvestigating: true}, IncidentInvestigating: {IncidentResolved: true},
		IncidentResolved: {IncidentClosed: true},
	}[s][target]
}
