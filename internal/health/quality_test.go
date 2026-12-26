package health

import (
	"testing"
	"time"
)

func TestHealthUpdateKeepsQualityFields(t *testing.T) {
	store := &Store{data: Data{Channels: map[string]Record{}, Sources: map[string]Record{}}}
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	store.SetChannelQuality("chan", 10, 4, now)
	store.MarkChannelAutoDisabled("chan", now)
	store.UpdateChannel("chan", StatusActive, "", now.Add(time.Hour))
	record, _ := store.Channel("chan")
	if record.TestedConfigs != 10 || record.WorkingConfigs != 4 || record.WorkingRatio != 0.4 || record.AutoDisabledAt.IsZero() || record.Status != StatusActive {
		t.Fatalf("quality fields lost on health update: %+v", record)
	}
}
