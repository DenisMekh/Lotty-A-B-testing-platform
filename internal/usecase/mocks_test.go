package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/lotty-org/lotty/internal/domain"
)

type mockFlagRepo struct {
	flags            map[string]domain.FeatureFlag
	createErr        error
	createUniqueViol bool
}

func (m *mockFlagRepo) Create(ctx context.Context, flag *domain.FeatureFlag) error {
	if m.createUniqueViol {
		return fmt.Errorf("%w: ключ уже существует", domain.ErrAlreadyExists)
	}
	return m.createErr
}

func (m *mockFlagRepo) GetByKey(ctx context.Context, key string) (*domain.FeatureFlag, error) {
	if m.flags != nil {
		if f, ok := m.flags[key]; ok {
			return &f, nil
		}
	}
	return nil, domain.ErrNotFound
}

func (m *mockFlagRepo) GetByKeys(ctx context.Context, keys []string) ([]domain.FeatureFlag, error) {
	var out []domain.FeatureFlag
	for _, k := range keys {
		if f, ok := m.flags[k]; ok {
			out = append(out, f)
		}
	}
	return out, nil
}

func (m *mockFlagRepo) List(ctx context.Context) ([]domain.FeatureFlag, error) {
	if m.flags == nil {
		return nil, nil
	}
	out := make([]domain.FeatureFlag, 0, len(m.flags))
	for _, f := range m.flags {
		out = append(out, f)
	}
	return out, nil
}

func (m *mockFlagRepo) UpdateDefault(ctx context.Context, key string, val interface{}) error {
	return nil
}

func (m *mockFlagRepo) Update(ctx context.Context, flag *domain.FeatureFlag) error {
	if m.flags == nil {
		return domain.ErrNotFound
	}
	if _, ok := m.flags[flag.Key]; !ok {
		return domain.ErrNotFound
	}
	m.flags[flag.Key] = *flag
	return nil
}

func (m *mockFlagRepo) Delete(ctx context.Context, key string) error {
	if m.flags == nil {
		return domain.ErrNotFound
	}
	if _, ok := m.flags[key]; !ok {
		return domain.ErrNotFound
	}
	delete(m.flags, key)
	return nil
}

type mockExpRepo struct {
	experiments map[string]*domain.Experiment
	hasRunning  func(flagKey, excludeID string) bool
	lastUpdated *domain.Experiment
}

func (m *mockExpRepo) Create(ctx context.Context, exp *domain.Experiment) error { return nil }
func (m *mockExpRepo) GetByID(ctx context.Context, id string) (*domain.Experiment, error) {
	return m.experiments[id], nil
}
func (m *mockExpRepo) List(ctx context.Context) ([]domain.Experiment, error) { return nil, nil }
func (m *mockExpRepo) Update(ctx context.Context, exp *domain.Experiment) error {
	m.lastUpdated = exp
	return nil
}

func (m *mockExpRepo) SaveVersion(ctx context.Context, expID string, v int, s interface{}, by string) error {
	return nil
}

func (m *mockExpRepo) GetRunningByFlagKeys(ctx context.Context, keys []string) ([]domain.Experiment, error) {
	var out []domain.Experiment
	for _, e := range m.experiments {
		if e.Status == domain.StatusRunning {
			for _, k := range keys {
				if e.FlagKey == k {
					out = append(out, *e)
					break
				}
			}
		}
	}
	return out, nil
}

func (m *mockExpRepo) SetGuardrailRollback(ctx context.Context, expID string, rb bool) error {
	return nil
}

func (m *mockExpRepo) HasRunningOrPausedOnFlag(ctx context.Context, flagKey, excludeID string) (bool, error) {
	if m.hasRunning != nil {
		return m.hasRunning(flagKey, excludeID), nil
	}
	return false, nil
}

type mockDecisionRepo struct {
	bySubjectFlag map[string]*domain.DecisionRecord
	activeCount   map[string]int
	lastPart      map[string]*domain.DecisionRecord
	saved         []*domain.DecisionRecord
}

func (m *mockDecisionRepo) Save(ctx context.Context, d *domain.DecisionRecord) error {
	if d.ID == "" {
		d.ID = "dec-" + d.SubjectID + "-" + d.FlagKey
	}
	d.CreatedAt = time.Now()
	m.saved = append(m.saved, d)
	return nil
}

func (m *mockDecisionRepo) GetBySubjectAndFlag(ctx context.Context, subj, flag string, ver int) (*domain.DecisionRecord, error) {
	key := fmt.Sprintf("%s|%s|%d", subj, flag, ver)
	return m.bySubjectFlag[key], nil
}

func (m *mockDecisionRepo) CountActiveBySubject(ctx context.Context, subj string) (int, error) {
	return m.activeCount[subj], nil
}

func (m *mockDecisionRepo) GetLastParticipation(ctx context.Context, subj string) (*domain.DecisionRecord, error) {
	return m.lastPart[subj], nil
}

type mockConflictAuditRepo struct{}

func (m *mockConflictAuditRepo) Insert(ctx context.Context, e *domain.ConflictAuditEntry) error {
	return nil
}

type mockReviewRepo struct {
	approvedCount map[string]int
	deleteErr     error
	createErr     error
}

func (m *mockReviewRepo) Create(ctx context.Context, r *domain.Review) error { return m.createErr }
func (m *mockReviewRepo) ListByExperiment(ctx context.Context, id string) ([]domain.Review, error) {
	return nil, nil
}

func (m *mockReviewRepo) CountApprovedByExperiment(ctx context.Context, id string) (int, error) {
	return m.approvedCount[id], nil
}
func (m *mockReviewRepo) DeleteByExperiment(ctx context.Context, id string) error { return m.deleteErr }

type mockApproverRepo struct {
	group map[string]*domain.ApproverGroup
}

func (m *mockApproverRepo) GetByExperimenterID(ctx context.Context, id string) (*domain.ApproverGroup, error) {
	return m.group[id], nil
}
func (m *mockApproverRepo) Create(ctx context.Context, g *domain.ApproverGroup) error { return nil }
func (m *mockApproverRepo) Update(ctx context.Context, g *domain.ApproverGroup) error { return nil }
func (m *mockApproverRepo) SetMembers(ctx context.Context, gid string, ids []string) error {
	return nil
}

type mockUserRepo struct {
	users            map[string]*domain.User
	createErr        error
	createUniqueViol bool
}

func (m *mockUserRepo) Create(ctx context.Context, u *domain.User) error {
	if m.createUniqueViol {
		return fmt.Errorf("%w: имя пользователя уже занято", domain.ErrAlreadyExists)
	}
	return m.createErr
}

func (m *mockUserRepo) GetByID(ctx context.Context, id string) (*domain.User, error) {
	return m.users[id], nil
}

func (m *mockUserRepo) GetByUsername(ctx context.Context, name string) (*domain.User, error) {
	return nil, nil
}

func (m *mockUserRepo) List(ctx context.Context) ([]domain.User, error) {
	if m.users == nil {
		return []domain.User{}, nil
	}
	out := make([]domain.User, 0, len(m.users))
	for _, u := range m.users {
		out = append(out, *u)
	}
	return out, nil
}
func (m *mockUserRepo) UpdateRole(ctx context.Context, id string, r domain.Role) error { return nil }

type mockAuditRepo struct {
	entries []domain.AuditEntry
}

func (m *mockAuditRepo) Create(ctx context.Context, e *domain.AuditEntry) error {
	m.entries = append(m.entries, *e)
	return nil
}

func (m *mockAuditRepo) ListByEntity(ctx context.Context, entityType, entityID string) ([]domain.AuditEntry, error) {
	var out []domain.AuditEntry
	for _, e := range m.entries {
		if e.EntityType == entityType && e.EntityID == entityID {
			out = append(out, e)
		}
	}
	return out, nil
}

type mockEventTypeRepo struct {
	types map[string]*domain.EventType
}

func (m *mockEventTypeRepo) Create(ctx context.Context, et *domain.EventType) error { return nil }
func (m *mockEventTypeRepo) GetByName(ctx context.Context, name string) (*domain.EventType, error) {
	if m.types != nil {
		if et, ok := m.types[name]; ok {
			return et, nil
		}
	}
	return nil, nil
}

func (m *mockEventTypeRepo) List(ctx context.Context) ([]domain.EventType, error) {
	if m.types == nil {
		return []domain.EventType{}, nil
	}
	out := make([]domain.EventType, 0, len(m.types))
	for _, et := range m.types {
		out = append(out, *et)
	}
	return out, nil
}

type mockEventRepo struct {
	decisionExists map[string]bool
	hasExposure    map[string]bool
	saveErr        error
	savedIDs       map[string]bool
	countByExpType map[string]int
	latencyValues  map[string][]float64
}

func (m *mockEventRepo) Save(ctx context.Context, e *domain.Event) error {
	if m.saveErr != nil {
		return m.saveErr
	}
	if m.savedIDs != nil && m.savedIDs[e.ID] {
		return domain.ErrDuplicateEvent
	}
	if m.savedIDs == nil {
		m.savedIDs = make(map[string]bool)
	}
	m.savedIDs[e.ID] = true
	return nil
}
func (m *mockEventRepo) Exists(ctx context.Context, id string) (bool, error) { return false, nil }
func (m *mockEventRepo) HasExposureForDecision(ctx context.Context, did string) (bool, error) {
	return m.hasExposure[did], nil
}
func (m *mockEventRepo) MarkAttributed(ctx context.Context, did string) error { return nil }
func (m *mockEventRepo) MarkRejected(ctx context.Context, did string) error   { return nil }
func (m *mockEventRepo) GetPendingByDecision(ctx context.Context, did string) ([]domain.Event, error) {
	return nil, nil
}

func (m *mockEventRepo) DecisionExists(ctx context.Context, did string) (bool, error) {
	return m.decisionExists[did], nil
}

func (m *mockEventRepo) CountAttributedByExperimentAndType(ctx context.Context, expID, etype string, since time.Time) (int, error) {
	if m.countByExpType != nil {
		return m.countByExpType[expID+"|"+etype], nil
	}
	return 0, nil
}

func (m *mockEventRepo) GetAttributedLatencyValuesByExperiment(ctx context.Context, expID string, since time.Time) ([]float64, error) {
	if m.latencyValues != nil {
		return m.latencyValues[expID], nil
	}
	return nil, nil
}

type mockGuardrailRepo struct {
	rules           []domain.GuardrailRule
	createErr       error
	createdTriggers []*domain.GuardrailTrigger
}

func (m *mockGuardrailRepo) GetByID(ctx context.Context, id string) (*domain.GuardrailRule, error) {
	for _, r := range m.rules {
		if r.ID == id {
			cp := r
			return &cp, nil
		}
	}
	return nil, domain.ErrNotFound
}

func (m *mockGuardrailRepo) ListByExperiment(ctx context.Context, expID string) ([]domain.GuardrailRule, error) {
	var out []domain.GuardrailRule
	for _, r := range m.rules {
		if r.ExperimentID == expID {
			out = append(out, r)
		}
	}
	return out, nil
}

func (m *mockGuardrailRepo) ListRulesForRunningExperiments(ctx context.Context) ([]domain.GuardrailRule, error) {
	return m.rules, nil
}

func (m *mockGuardrailRepo) Create(ctx context.Context, gr *domain.GuardrailRule) error {
	return m.createErr
}

func (m *mockGuardrailRepo) CreateTrigger(ctx context.Context, t *domain.GuardrailTrigger) error {
	t.ID = "trigger-1"
	t.TriggeredAt = time.Now()
	m.createdTriggers = append(m.createdTriggers, t)
	return nil
}

func (m *mockGuardrailRepo) ListTriggersByExperiment(ctx context.Context, experimentID string) ([]domain.GuardrailTrigger, error) {
	var out []domain.GuardrailTrigger
	for _, t := range m.createdTriggers {
		if t.ExperimentID == experimentID {
			out = append(out, *t)
		}
	}
	return out, nil
}

func (m *mockGuardrailRepo) Update(ctx context.Context, gr *domain.GuardrailRule) error {
	for i := range m.rules {
		if m.rules[i].ID == gr.ID {
			m.rules[i] = *gr
			return nil
		}
	}
	return domain.ErrNotFound
}

func (m *mockGuardrailRepo) Delete(ctx context.Context, id string) error {
	for i := range m.rules {
		if m.rules[i].ID == id {
			m.rules = append(m.rules[:i], m.rules[i+1:]...)
			return nil
		}
	}
	return domain.ErrNotFound
}

// --- mock MetricRepository ---

type mockMetricRepo struct {
	metrics map[string]*domain.Metric
	list    []domain.Metric
}

func (m *mockMetricRepo) List(ctx context.Context) ([]domain.Metric, error) {
	return m.list, nil
}

func (m *mockMetricRepo) GetByName(ctx context.Context, name string) (*domain.Metric, error) {
	return m.metrics[name], nil
}

func (m *mockMetricRepo) Create(ctx context.Context, metric *domain.Metric) error {
	metric.ID = "metric-" + metric.Name
	if m.metrics == nil {
		m.metrics = make(map[string]*domain.Metric)
	}
	m.metrics[metric.Name] = metric
	m.list = append(m.list, *metric)
	return nil
}
func (m *mockMetricRepo) Update(ctx context.Context, metric *domain.Metric) error { return nil }

// --- mock ReportRepository ---

type mockReportRepo struct {
	subjectCounts map[string]int
	eventCounts   map[string]int
	latencyValues map[string][]float64
}

func (m *mockReportRepo) CountUniqueSubjectsByVariant(ctx context.Context, expID, variantID string, from, to time.Time) (int, error) {
	return m.subjectCounts[expID+"|"+variantID], nil
}

func (m *mockReportRepo) CountAttributedEventsByVariant(ctx context.Context, expID, variantID, eventType string, from, to time.Time) (int, error) {
	return m.eventCounts[expID+"|"+variantID+"|"+eventType], nil
}

func (m *mockReportRepo) GetAttributedLatencyValuesByVariant(ctx context.Context, expID, variantID string, from, to time.Time) ([]float64, error) {
	return m.latencyValues[expID+"|"+variantID], nil
}

// --- mock LearningRepository ---

type mockLearningRepo struct {
	learnings     map[string]*domain.Learning
	byExp         map[string]*domain.Learning
	searchResult  []domain.Learning
	similarResult []domain.SimilarLearningMatch
}

func (m *mockLearningRepo) Create(ctx context.Context, l *domain.Learning) error {
	l.ID = "learning-" + l.ExperimentID
	l.CreatedAt = time.Now()
	l.UpdatedAt = time.Now()
	if m.learnings == nil {
		m.learnings = make(map[string]*domain.Learning)
	}
	if m.byExp == nil {
		m.byExp = make(map[string]*domain.Learning)
	}

	cp := *l
	m.learnings[l.ID] = &cp
	m.byExp[l.ExperimentID] = &cp
	return nil
}

func (m *mockLearningRepo) GetByID(ctx context.Context, id string) (*domain.Learning, error) {
	if l, ok := m.learnings[id]; ok {
		return l, nil
	}
	return nil, domain.ErrNotFound
}

func (m *mockLearningRepo) GetByExperimentID(ctx context.Context, experimentID string) (*domain.Learning, error) {
	if l, ok := m.byExp[experimentID]; ok {
		return l, nil
	}
	return nil, domain.ErrNotFound
}

func (m *mockLearningRepo) Update(ctx context.Context, l *domain.Learning) error {
	l.UpdatedAt = time.Now()
	if m.learnings != nil {
		m.learnings[l.ID] = l
	}
	return nil
}

func (m *mockLearningRepo) Search(ctx context.Context, filter domain.LearningFilter) ([]domain.Learning, error) {
	return m.searchResult, nil
}

func (m *mockLearningRepo) Delete(ctx context.Context, id string) error {
	if m.learnings != nil {
		if l, ok := m.learnings[id]; ok {
			delete(m.learnings, id)
			if m.byExp != nil && l != nil {
				delete(m.byExp, l.ExperimentID)
			}
			return nil
		}
	}
	return domain.ErrNotFound
}

func (m *mockLearningRepo) FindSimilar(ctx context.Context, experimentID string, limit int) ([]domain.SimilarLearningMatch, error) {
	return m.similarResult, nil
}
