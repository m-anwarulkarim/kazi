package smartnotif

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/llm"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// allowedTones are the only tone_style tags ToneAdapter will ever persist.
// Keeping this closed-set prevents a malformed LLM response from writing
// garbage into user_taste_profiles.
var allowedTones = map[string]bool{
	"casual_playful":     true,
	"formal_brief":       true,
	"warm_expressive":    true,
	"direct_concise":     true,
	"enthusiastic_emoji": true,
}

const toneRefreshInterval = 7 * 24 * time.Hour

// ToneAdapter rewrites smart-notification titles/bodies to match a specific
// customer's own communication style, learned from their past chat/support
// messages. Every public method fails soft: on any error, missing config,
// or missing data, it returns the original text unchanged rather than
// blocking or erroring out the notification pipeline.
type ToneAdapter struct {
	db  *gorm.DB
	llm llm.Completer
	log *zap.Logger
}

// NewToneAdapter builds a ToneAdapter. llmClient is whichever provider
// llm.NewFromConfig selected (Anthropic preferred, Gemini as fallback) —
// Adapt/refreshToneAsync treat any call failure the same as "no tone data
// yet", regardless of which provider is behind the interface.
func NewToneAdapter(db *gorm.DB, llmClient llm.Completer, logger *zap.Logger) *ToneAdapter {
	if logger == nil {
		logger, _ = zap.NewProduction()
	}
	return &ToneAdapter{db: db, llm: llmClient, log: logger}
}

type toneRow struct {
	ToneStyle     *string    `gorm:"column:tone_style"`
	ToneUpdatedAt *time.Time `gorm:"column:tone_updated_at"`
}

// Adapt returns a possibly-rewritten (title, body) pair for userID. If the
// user has no learned tone yet, or the LLM call fails for any reason, it
// returns the original title/body unchanged. It may also kick off an
// async background refresh of the user's tone profile for next time; that
// refresh is detached from ctx and never blocks this call.
func (t *ToneAdapter) Adapt(ctx context.Context, userID uuid.UUID, title, body string) (string, string) {
	var row toneRow
	if err := t.db.WithContext(ctx).Raw(
		`SELECT tone_style, tone_updated_at FROM user_taste_profiles WHERE user_id = ?`, userID,
	).Scan(&row).Error; err != nil {
		t.log.Warn("tone: lookup failed", zap.Error(err))
		return title, body
	}

	if row.ToneUpdatedAt == nil || time.Since(*row.ToneUpdatedAt) > toneRefreshInterval {
		go t.refreshToneAsync(context.Background(), userID)
	}

	if row.ToneStyle == nil || strings.TrimSpace(*row.ToneStyle) == "" {
		// First time ever for this user — nothing learned yet, don't guess.
		return title, body
	}

	if t.llm == nil {
		return title, body
	}

	rewriteCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()

	systemPrompt := "You are rewriting a notification message to match a specific customer's communication style, while keeping the meaning, emojis, and approximate length unchanged. Reply strictly in this JSON format with no other text: {\"title\": \"...\", \"body\": \"...\"}"
	userPrompt := "Communication style: " + *row.ToneStyle + "\n\nOriginal title: " + title + "\nOriginal body: " + body

	raw, err := t.llm.Complete(rewriteCtx, systemPrompt, userPrompt, 300)
	if err != nil {
		t.log.Warn("tone: llm rewrite failed, using original text", zap.Error(err))
		return title, body
	}

	var out struct {
		Title string `json:"title"`
		Body  string `json:"body"`
	}
	if err := json.Unmarshal([]byte(extractJSON(raw)), &out); err != nil {
		t.log.Warn("tone: llm rewrite response malformed, using original text", zap.Error(err))
		return title, body
	}
	if strings.TrimSpace(out.Title) == "" || strings.TrimSpace(out.Body) == "" {
		t.log.Warn("tone: llm rewrite returned empty field, using original text")
		return title, body
	}

	return out.Title, out.Body
}

type sampleMsg struct {
	Content   string    `gorm:"column:content"`
	CreatedAt time.Time `gorm:"column:created_at"`
}

// refreshToneAsync samples a customer's recent own-written messages (chat +
// support, AI-generated replies excluded) and asks the LLM to classify their
// communication style, then upserts the result into user_taste_profiles. It
// is a no-op (no LLM call, no write) if there isn't enough sample text yet.
// Intended to be run in a detached goroutine — all failures are logged and
// swallowed, nothing is ever returned to a caller.
func (t *ToneAdapter) refreshToneAsync(ctx context.Context, userID uuid.UUID) {
	if t.llm == nil {
		return
	}

	var rows []sampleMsg
	if err := t.db.WithContext(ctx).Raw(`
		(SELECT content, created_at FROM messages WHERE sender_id = ?)
		UNION ALL
		(SELECT message AS content, created_at FROM support_messages WHERE sender_id = ? AND is_ai_generated = false)
		ORDER BY created_at DESC
		LIMIT 15
	`, userID, userID).Scan(&rows).Error; err != nil {
		t.log.Warn("tone: sample query failed", zap.Error(err))
		return
	}

	var sb strings.Builder
	for _, r := range rows {
		if sb.Len() > 0 {
			sb.WriteString("\n")
		}
		sb.WriteString(strings.TrimSpace(r.Content))
		if sb.Len() >= 2000 {
			break
		}
	}
	sample := sb.String()
	if len(sample) > 2000 {
		sample = sample[:2000]
	}
	if len(strings.TrimSpace(sample)) < 30 {
		// Not enough written history yet to classify anything meaningfully.
		return
	}

	systemPrompt := "You are analyzing a customer's writing style. Read the messages below and classify their communication style into a single short tag. Allowed tags: casual_playful, formal_brief, warm_expressive, direct_concise, enthusiastic_emoji. Reply strictly in this JSON format with no other text: {\"tone\": \"<tag>\", \"note\": \"<one-line reason in English>\"}"

	llmCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()

	raw, err := t.llm.Complete(llmCtx, systemPrompt, sample, 150)
	if err != nil {
		t.log.Warn("tone: llm classify failed", zap.Error(err))
		return
	}

	var out struct {
		Tone string `json:"tone"`
		Note string `json:"note"`
	}
	if err := json.Unmarshal([]byte(extractJSON(raw)), &out); err != nil {
		t.log.Warn("tone: llm classify response malformed", zap.Error(err))
		return
	}

	tone := strings.TrimSpace(out.Tone)
	if !allowedTones[tone] {
		t.log.Warn("tone: llm returned disallowed tag, discarding", zap.String("tone", tone))
		return
	}

	if err := t.db.WithContext(ctx).Exec(`
		INSERT INTO user_taste_profiles (user_id, tone_style, tone_sample_text, tone_updated_at)
		VALUES (?, ?, ?, now())
		ON CONFLICT (user_id) DO UPDATE SET
			tone_style       = EXCLUDED.tone_style,
			tone_sample_text = EXCLUDED.tone_sample_text,
			tone_updated_at  = EXCLUDED.tone_updated_at
	`, userID, tone, out.Note).Error; err != nil {
		t.log.Warn("tone: upsert failed", zap.Error(err))
	}
}

// extractJSON trims any surrounding prose/markdown fencing the model might
// add despite instructions, returning the substring from the first '{' to
// the last '}'. If no braces are found, the input is returned unchanged
// (the caller's json.Unmarshal will then fail cleanly and be handled).
func extractJSON(s string) string {
	start := strings.Index(s, "{")
	end := strings.LastIndex(s, "}")
	if start == -1 || end == -1 || end < start {
		return s
	}
	return s[start : end+1]
}
