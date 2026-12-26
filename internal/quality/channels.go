package quality

import (
	"fmt"
	"sort"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
)

// ChannelScore is the share of a channel's tested configs that work.
type ChannelScore struct {
	Name     string
	Enabled  bool
	Tested   int
	Working  int
	Ratio    float64
	Disabled bool // disabled by this run
}

// ScoreChannels computes per-channel working ratios from the quality records.
// A config counts as tested when it has history and as working when its
// latest test succeeded.
func ScoreChannels(store *Store, channels []domain.Channel) []ChannelScore {
	tested := map[string]int{}
	working := map[string]int{}
	for _, record := range store.Data.Records {
		last, ok := record.Last()
		if !ok {
			continue
		}
		for _, channel := range record.Channels {
			tested[channel]++
			if last.OK && record.RemovedAt.IsZero() {
				working[channel]++
			}
		}
	}
	scores := make([]ChannelScore, 0, len(channels))
	for _, channel := range channels {
		score := ChannelScore{Name: channel.Name, Enabled: channel.Enabled, Tested: tested[channel.Name], Working: working[channel.Name]}
		if score.Tested > 0 {
			score.Ratio = float64(score.Working) / float64(score.Tested)
		}
		scores = append(scores, score)
	}
	sort.Slice(scores, func(i, j int) bool {
		if scores[i].Ratio != scores[j].Ratio {
			return scores[i].Ratio > scores[j].Ratio
		}
		return scores[i].Name < scores[j].Name
	})
	return scores
}

// ChannelsToDisable applies the auto-disable policy.
func ChannelsToDisable(scores []ChannelScore, policy domain.ChannelScoringPolicy) []string {
	if !policy.AutoDisable {
		return nil
	}
	var names []string
	for _, score := range scores {
		if score.Enabled && score.Tested >= policy.MinSamples && score.Ratio < policy.MinWorkingRatio {
			names = append(names, score.Name)
		}
	}
	sort.Strings(names)
	return names
}

func disableReason(now time.Time, policy domain.ChannelScoringPolicy) string {
	return fmt.Sprintf("%s ratio<%.2f", now.UTC().Format("2006-01-02"), policy.MinWorkingRatio)
}
