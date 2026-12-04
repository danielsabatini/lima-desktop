package inventory

import (
	"slices"
	"time"
)

// ChartMetric identifies a single or dual time-series chart metric.
type ChartMetric string

// ChartMetric values supported by on-demand history dialogs.
const (
	ChartHostCPU            ChartMetric = "host-cpu"
	ChartHostMemory         ChartMetric = "host-memory"
	ChartGuestCPU           ChartMetric = "guest-cpu"
	ChartGuestMemory        ChartMetric = "guest-memory"
	ChartGuestStorageIO     ChartMetric = "guest-storage-io"
	ChartGuestNetworkIO     ChartMetric = "guest-network-io"
	ChartInstanceHostCPU    ChartMetric = "instance-host-cpu"
	ChartInstanceHostMemory ChartMetric = "instance-host-memory"
)

// HistoryPoint represents one timestamped sample or an explicit gap (Valid == false).
type HistoryPoint struct {
	At        time.Time
	Value     float64
	Secondary float64
	Valid     bool
}

// HistorySummary summarizes valid samples present in a series window.
type HistorySummary struct {
	Current          float64
	Min              float64
	Max              float64
	CurrentSecondary float64
	MinSecondary     float64
	MaxSecondary     float64
	ValidCount       int
}

// HistorySeries stores chronologically ordered points bounded by retention and MaxHistoryPoints.
type HistorySeries struct {
	Points []HistoryPoint
}

// Append adds a sample, expires points older than retention, and enforces MaxHistoryPoints.
func (s *HistorySeries) Append(point HistoryPoint, now time.Time, retention time.Duration) {
	s.Points = append(s.Points, point)
	s.Trim(now, retention)
}

// AppendGap appends an explicit gap marker unless the series is empty or already ends in a gap.
func (s *HistorySeries) AppendGap(at time.Time, retention time.Duration) {
	n := len(s.Points)
	if n == 0 || !s.Points[n-1].Valid {
		return
	}
	if at.IsZero() {
		at = s.Points[n-1].At.Add(time.Millisecond)
	}
	s.Points = append(s.Points, HistoryPoint{At: at, Valid: false})
	s.Trim(at, retention)
}

// Trim discards points older than now-retention and enforces the MaxHistoryPoints cap.
func (s *HistorySeries) Trim(now time.Time, retention time.Duration) {
	if len(s.Points) == 0 {
		return
	}
	cutoff := now.Add(-retention)
	drop := 0
	for drop < len(s.Points) && s.Points[drop].At.Before(cutoff) {
		drop++
	}
	if drop > 0 {
		s.Points = slices.Clone(s.Points[drop:])
	}
	if len(s.Points) > MaxHistoryPoints {
		s.Points = slices.Clone(s.Points[len(s.Points)-MaxHistoryPoints:])
	}
}

// HasValid reports whether at least one valid sample exists in the series.
func (s *HistorySeries) HasValid() bool {
	for _, p := range s.Points {
		if p.Valid {
			return true
		}
	}
	return false
}

// Summary returns current, minimum and maximum values across valid samples.
func (s *HistorySeries) Summary() HistorySummary {
	var out HistorySummary
	for _, p := range s.Points {
		if !p.Valid {
			continue
		}
		if out.ValidCount == 0 {
			out.Min, out.Max = p.Value, p.Value
			out.MinSecondary, out.MaxSecondary = p.Secondary, p.Secondary
		} else {
			out.Min = min(out.Min, p.Value)
			out.Max = max(out.Max, p.Value)
			out.MinSecondary = min(out.MinSecondary, p.Secondary)
			out.MaxSecondary = max(out.MaxSecondary, p.Secondary)
		}
		out.Current = p.Value
		out.CurrentSecondary = p.Secondary
		out.ValidCount++
	}
	return out
}

// HistoryView is an immutable snapshot passed to the on-demand chart dialog.
type HistoryView struct {
	TargetName     string
	Metric         ChartMetric
	Retention      time.Duration
	Interval       time.Duration
	Status         CollectionStatus
	HistoricalOnly bool
	Accuracy       MeasurementAccuracy
	Limitation     string
	Points         []HistoryPoint
	PerCPU         []PerVCPUUsage
	LastUpdated    time.Time
}

// HistoryStore keeps bounded in-memory metric series for the host and recent instances.
type HistoryStore struct {
	host      map[ChartMetric]*HistorySeries
	instances map[string]map[ChartMetric]*HistorySeries
	order     []string
}

// NewHistoryStore creates an empty HistoryStore.
func NewHistoryStore() *HistoryStore {
	return &HistoryStore{
		host:      map[ChartMetric]*HistorySeries{},
		instances: map[string]map[ChartMetric]*HistorySeries{},
	}
}

func (h *HistoryStore) ensureHostSeries(metric ChartMetric) *HistorySeries {
	s, ok := h.host[metric]
	if !ok {
		s = &HistorySeries{}
		h.host[metric] = s
	}
	return s
}

func (h *HistoryStore) ensureInstanceSeries(name string, metric ChartMetric) *HistorySeries {
	byMetric, ok := h.instances[name]
	if !ok {
		byMetric = map[ChartMetric]*HistorySeries{}
		h.instances[name] = byMetric
		h.touchInstance(name)
		h.evictExcessInstances()
	} else {
		h.touchInstance(name)
	}
	s, ok := byMetric[metric]
	if !ok {
		s = &HistorySeries{}
		byMetric[metric] = s
	}
	return s
}

func (h *HistoryStore) touchInstance(name string) {
	h.order = slices.DeleteFunc(h.order, func(existing string) bool { return existing == name })
	h.order = append(h.order, name)
}

func (h *HistoryStore) evictExcessInstances() {
	for len(h.instances) > MaxTrackedInstanceHistories && len(h.order) > 0 {
		oldest := h.order[0]
		h.order = h.order[1:]
		delete(h.instances, oldest)
	}
}

// RecordHostPoint appends a host sample to metric.
func (h *HistoryStore) RecordHostPoint(metric ChartMetric, point HistoryPoint, retention time.Duration) {
	h.ensureHostSeries(metric).Append(point, point.At, retention)
}

// RecordHostGap appends a gap marker to a host metric series.
func (h *HistoryStore) RecordHostGap(metric ChartMetric, at time.Time, retention time.Duration) {
	if s, ok := h.host[metric]; ok {
		s.AppendGap(at, retention)
	}
}

// RecordInstancePoint appends a sample to an instance metric series.
func (h *HistoryStore) RecordInstancePoint(name string, metric ChartMetric, point HistoryPoint, retention time.Duration) {
	if name == "" {
		return
	}
	h.ensureInstanceSeries(name, metric).Append(point, point.At, retention)
}

// RecordInstanceGap appends a gap marker to an instance metric series.
func (h *HistoryStore) RecordInstanceGap(name string, metric ChartMetric, at time.Time, retention time.Duration) {
	if byMetric, ok := h.instances[name]; ok {
		if s, ok := byMetric[metric]; ok {
			s.AppendGap(at, retention)
		}
	}
}

// AppendGapInstance marks a gap across every tracked series of an instance.
func (h *HistoryStore) AppendGapInstance(name string, retention time.Duration) {
	byMetric, ok := h.instances[name]
	if !ok {
		return
	}
	for _, s := range byMetric {
		s.AppendGap(time.Time{}, retention)
	}
}

// AppendGapHost marks a gap across every tracked host series.
func (h *HistoryStore) AppendGapHost(retention time.Duration) {
	for _, s := range h.host {
		s.AppendGap(time.Time{}, retention)
	}
}

// DeleteInstance immediately frees all history associated with name.
func (h *HistoryStore) DeleteInstance(name string) {
	delete(h.instances, name)
	h.order = slices.DeleteFunc(h.order, func(existing string) bool { return existing == name })
}

// DeleteMissing removes histories for instances no longer present in activeNames.
func (h *HistoryStore) DeleteMissing(activeNames map[string]bool) {
	for name := range h.instances {
		if !activeNames[name] {
			h.DeleteInstance(name)
		}
	}
}

// TrimAll trims all host and instance series to now-retention.
func (h *HistoryStore) TrimAll(now time.Time, retention time.Duration) {
	for _, s := range h.host {
		s.Trim(now, retention)
	}
	for _, byMetric := range h.instances {
		for _, s := range byMetric {
			s.Trim(now, retention)
		}
	}
}

// HostSeries returns a trimmed copy of points for a host metric.
func (h *HistoryStore) HostSeries(metric ChartMetric, now time.Time, retention time.Duration) []HistoryPoint {
	s, ok := h.host[metric]
	if !ok {
		return nil
	}
	s.Trim(now, retention)
	return slices.Clone(s.Points)
}

// InstanceSeries returns a trimmed copy of points for an instance metric.
func (h *HistoryStore) InstanceSeries(name string, metric ChartMetric, now time.Time, retention time.Duration) []HistoryPoint {
	byMetric, ok := h.instances[name]
	if !ok {
		return nil
	}
	s, ok := byMetric[metric]
	if !ok {
		return nil
	}
	s.Trim(now, retention)
	return slices.Clone(s.Points)
}

// HasInstanceHistory reports whether name still holds valid samples within retention.
func (h *HistoryStore) HasInstanceHistory(name string, now time.Time, retention time.Duration) bool {
	byMetric, ok := h.instances[name]
	if !ok {
		return false
	}
	for _, s := range byMetric {
		if !now.IsZero() {
			s.Trim(now, retention)
		}
		if s.HasValid() {
			return true
		}
	}
	return false
}
