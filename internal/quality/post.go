package quality

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
	"github.com/ramin00542/GO_V2rayCollector_V2/internal/notification"
)

// telegramMessageLimit leaves headroom under Telegram's 4096 character cap
// for HTML escaping.
const telegramMessageLimit = 3000

// PostTop sends the top configs to a Telegram chat through the existing
// notification system. It is disabled unless telegram_post.enabled is true
// and TELEGRAM_BOT_TOKEN and TELEGRAM_CHAT_ID are set. It posts at most once
// per min_interval_hours. It reports whether a post was sent.
func PostTop(ctx context.Context, store *Store, best []Ranked, settings domain.TelegramPostSettings, getenv func(string) string, apiBase string, now time.Time) (bool, error) {
	if !settings.Enabled || len(best) == 0 {
		return false, nil
	}
	token, chat := strings.TrimSpace(getenv("TELEGRAM_BOT_TOKEN")), strings.TrimSpace(getenv("TELEGRAM_CHAT_ID"))
	if token == "" || chat == "" {
		return false, fmt.Errorf("telegram_post is enabled but TELEGRAM_BOT_TOKEN or TELEGRAM_CHAT_ID is not set")
	}
	if !store.Data.LastTelegramPost.IsZero() && now.Sub(store.Data.LastTelegramPost) < time.Duration(settings.MinIntervalHours)*time.Hour {
		return false, nil
	}
	options := map[string]string{"bot_token": token, "chat_id": chat}
	if apiBase != "" {
		options["api_base"] = apiBase
	}
	notifier, err := notification.NewTelegramNotifier(options)
	if err != nil {
		return false, err
	}
	top := best
	if len(top) > settings.Top {
		top = top[:settings.Top]
	}
	header := fmt.Sprintf("🔥 Top %d tested configs — %s UTC\n(tested from GitHub servers outside Iran)\n", len(top), now.UTC().Format("2006-01-02 15:04"))
	for _, message := range chunkMessages(header, values(top), telegramMessageLimit) {
		if err := notifier.Send(ctx, message, nil); err != nil {
			return false, err
		}
	}
	store.Data.LastTelegramPost = now
	return true, nil
}

func chunkMessages(header string, lines []string, limit int) []string {
	var messages []string
	current := header
	for _, line := range lines {
		if len(line) > limit {
			continue
		}
		if len(current)+len(line)+2 > limit {
			messages = append(messages, current)
			current = ""
		}
		current += "\n" + line + "\n"
	}
	if strings.TrimSpace(current) != "" {
		messages = append(messages, current)
	}
	return messages
}
