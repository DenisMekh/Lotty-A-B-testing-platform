package repository

import (
	"context"
	"time"

	"github.com/lotty-org/lotty/internal/domain"
)

type HealthChecker interface {
	Ping(ctx context.Context) error
}

type UserRepository interface {
	Create(ctx context.Context, user *domain.User) error
	GetByID(ctx context.Context, id string) (*domain.User, error)
	GetByUsername(ctx context.Context, username string) (*domain.User, error)
	List(ctx context.Context) ([]domain.User, error)
	UpdateRole(ctx context.Context, id string, role domain.Role) error
}

type FlagRepository interface {
	Create(ctx context.Context, flag *domain.FeatureFlag) error
	GetByKey(ctx context.Context, key string) (*domain.FeatureFlag, error)
	GetByKeys(ctx context.Context, keys []string) ([]domain.FeatureFlag, error)
	List(ctx context.Context) ([]domain.FeatureFlag, error)
	UpdateDefault(ctx context.Context, key string, defaultValue interface{}) error
	Update(ctx context.Context, flag *domain.FeatureFlag) error
	Delete(ctx context.Context, key string) error
}

type ExperimentRepository interface {
	Create(ctx context.Context, exp *domain.Experiment) error
	GetByID(ctx context.Context, id string) (*domain.Experiment, error)
	List(ctx context.Context) ([]domain.Experiment, error)
	Update(ctx context.Context, exp *domain.Experiment) error
	SaveVersion(ctx context.Context, experimentID string, version int, snapshot interface{}, changedBy string) error
	GetRunningByFlagKeys(ctx context.Context, flagKeys []string) ([]domain.Experiment, error)
	SetGuardrailRollback(ctx context.Context, experimentID string, rollback bool) error
	HasRunningOrPausedOnFlag(ctx context.Context, flagKey, excludeExperimentID string) (bool, error)
}

type ReviewRepository interface {
	Create(ctx context.Context, r *domain.Review) error
	ListByExperiment(ctx context.Context, experimentID string) ([]domain.Review, error)
	CountApprovedByExperiment(ctx context.Context, experimentID string) (int, error)
	DeleteByExperiment(ctx context.Context, experimentID string) error
}

type ApproverGroupRepository interface {
	GetByExperimenterID(ctx context.Context, experimenterID string) (*domain.ApproverGroup, error)
	Create(ctx context.Context, g *domain.ApproverGroup) error
	Update(ctx context.Context, g *domain.ApproverGroup) error
	SetMembers(ctx context.Context, groupID string, approverIDs []string) error
}

type AuditLogRepository interface {
	Create(ctx context.Context, e *domain.AuditEntry) error
	ListByEntity(ctx context.Context, entityType, entityID string) ([]domain.AuditEntry, error)
}

type DecisionRepository interface {
	Save(ctx context.Context, d *domain.DecisionRecord) error
	GetBySubjectAndFlag(ctx context.Context, subjectID, flagKey string, configVersion int) (*domain.DecisionRecord, error)
	CountActiveBySubject(ctx context.Context, subjectID string) (int, error)
	GetLastParticipation(ctx context.Context, subjectID string) (*domain.DecisionRecord, error)
}

type EventTypeRepository interface {
	Create(ctx context.Context, et *domain.EventType) error
	GetByName(ctx context.Context, name string) (*domain.EventType, error)
	List(ctx context.Context) ([]domain.EventType, error)
}

type EventRepository interface {
	Save(ctx context.Context, e *domain.Event) error
	Exists(ctx context.Context, id string) (bool, error)
	HasExposureForDecision(ctx context.Context, decisionID string) (bool, error)
	MarkAttributed(ctx context.Context, decisionID string) error
	MarkRejected(ctx context.Context, decisionID string) error
	GetPendingByDecision(ctx context.Context, decisionID string) ([]domain.Event, error)
	DecisionExists(ctx context.Context, decisionID string) (bool, error)
	CountAttributedByExperimentAndType(ctx context.Context, experimentID string, eventType string, since time.Time) (int, error)
	GetAttributedLatencyValuesByExperiment(ctx context.Context, experimentID string, since time.Time) ([]float64, error)
}

type GuardrailRepository interface {
	ListByExperiment(ctx context.Context, experimentID string) ([]domain.GuardrailRule, error)
	GetByID(ctx context.Context, id string) (*domain.GuardrailRule, error)
	ListRulesForRunningExperiments(ctx context.Context) ([]domain.GuardrailRule, error)
	Create(ctx context.Context, gr *domain.GuardrailRule) error
	CreateTrigger(ctx context.Context, t *domain.GuardrailTrigger) error
	ListTriggersByExperiment(ctx context.Context, experimentID string) ([]domain.GuardrailTrigger, error)
	Update(ctx context.Context, gr *domain.GuardrailRule) error
	Delete(ctx context.Context, id string) error
}

type MetricRepository interface {
	List(ctx context.Context) ([]domain.Metric, error)
	GetByName(ctx context.Context, name string) (*domain.Metric, error)
	Create(ctx context.Context, m *domain.Metric) error
	Update(ctx context.Context, m *domain.Metric) error
}

type ReportRepository interface {
	CountUniqueSubjectsByVariant(ctx context.Context, experimentID, variantID string, from, to time.Time) (int, error)
	CountAttributedEventsByVariant(ctx context.Context, experimentID, variantID, eventType string, from, to time.Time) (int, error)
	GetAttributedLatencyValuesByVariant(ctx context.Context, experimentID, variantID string, from, to time.Time) ([]float64, error)
}

type ConflictAuditRepository interface {
	Insert(ctx context.Context, e *domain.ConflictAuditEntry) error
}

type LearningRepository interface {
	Create(ctx context.Context, l *domain.Learning) error
	GetByID(ctx context.Context, id string) (*domain.Learning, error)
	GetByExperimentID(ctx context.Context, experimentID string) (*domain.Learning, error)
	Update(ctx context.Context, l *domain.Learning) error
	Delete(ctx context.Context, id string) error
	Search(ctx context.Context, filter domain.LearningFilter) ([]domain.Learning, error)
	FindSimilar(ctx context.Context, experimentID string, limit int) ([]domain.SimilarLearningMatch, error)
}
