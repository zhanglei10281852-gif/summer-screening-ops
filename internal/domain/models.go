package domain

import "time"

type Role string

const (
	RolePlanner  Role = "planner"
	RoleReviewer Role = "reviewer"
)

type PlanStatus string

const (
	PlanDraft     PlanStatus = "draft"
	PlanSubmitted PlanStatus = "submitted"
	PlanApproved  PlanStatus = "approved"
	PlanRejected  PlanStatus = "rejected"
)

type WindowChannel string

const (
	ChannelCinema    WindowChannel = "cinema"
	ChannelFestival  WindowChannel = "festival"
	ChannelStreaming WindowChannel = "streaming"
)

type User struct {
	ID, Email, Name string
	Role            Role
	Active          bool
	CreatedAt       time.Time
}
type Film struct {
	ID, Title, OriginalTitle, Classification, Status string
	RuntimeMinutes                                   int
	CreatedBy                                        string
	CreatedAt, UpdatedAt                             time.Time
}
type Territory struct {
	ID, Code, Name, Timezone string
	Active                   bool
}
type Partner struct {
	ID, Name, PartnerType, ContactEmail string
	Active                              bool
	CreatedAt                           time.Time
}
type Window struct {
	ID, PlanID       string
	Channel          WindowChannel
	StartsAt, EndsAt time.Time
	Capacity         int
	State            string
	CreatedAt        time.Time
}
type ReleasePlan struct {
	ID, FilmID, TerritoryID, PartnerID    string
	Status                                PlanStatus
	TargetDate                            time.Time
	Notes                                 string
	Version                               int
	IdempotencyKey, CreatedBy, ReviewedBy string
	Windows                               []Window
	CreatedAt, UpdatedAt                  time.Time
}
type Session struct {
	ID, UserID string
	ExpiresAt  time.Time
	RevokedAt  *time.Time
	CreatedAt  time.Time
}
type AuditEvent struct {
	ID, ActorID, EntityType, EntityID, Action, BeforeJSON, AfterJSON, RequestID string
	CreatedAt                                                                   time.Time
}
type Job struct {
	ID, Kind, PayloadJSON, Status, LastError string
	Attempts                                 int
	AvailableAt                              time.Time
	LockedUntil                              *time.Time
	CreatedAt, UpdatedAt                     time.Time
}

type CreateFilmInput struct {
	Title          string `json:"title"`
	OriginalTitle  string `json:"original_title"`
	Classification string `json:"classification"`
	RuntimeMinutes int    `json:"runtime_minutes"`
}
type CreatePlanInput struct {
	FilmID         string        `json:"film_id"`
	TerritoryID    string        `json:"territory_id"`
	PartnerID      string        `json:"partner_id"`
	IdempotencyKey string        `json:"idempotency_key"`
	TargetDate     string        `json:"target_date"`
	Notes          string        `json:"notes"`
	Windows        []WindowInput `json:"windows"`
}
type WindowInput struct {
	Channel  WindowChannel `json:"channel"`
	StartsAt string        `json:"starts_at"`
	EndsAt   string        `json:"ends_at"`
	Capacity int           `json:"capacity"`
}
