package push

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"go.uber.org/zap"
)

// NewSenderFromConfig builds the FCM v1 sender from FIREBASE_PROJECT_ID and
// FIREBASE_SERVICE_ACCOUNT_JSON (raw JSON or a file path). It automatically discovers
// serviceAccountKey.json at the repository root if not explicitly configured.
// It falls back to the log sender with a clear warning when credentials are not available.
func NewSenderFromConfig(ctx context.Context, projectID, serviceAccount string, log *zap.Logger) Sender {
	var saJSON []byte
	if serviceAccount != "" {
		if strings.HasPrefix(strings.TrimSpace(serviceAccount), "{") {
			saJSON = []byte(serviceAccount)
		} else {
			data, err := os.ReadFile(serviceAccount)
			if err != nil {
				for _, c := range []string{
					filepath.Join("backend", serviceAccount),
					filepath.Join("..", serviceAccount),
					filepath.Join("../..", serviceAccount),
				} {
					if d, e := os.ReadFile(c); e == nil {
						data, err = d, nil
						break
					}
				}
			}
			if err == nil {
				saJSON = data
			}
		}
	}

	// Auto-discover serviceAccountKey.json from known project locations if not explicitly configured
	if len(saJSON) == 0 {
		candidates := []string{
			"serviceAccountKey.json",
			filepath.Join("..", "serviceAccountKey.json"),
			filepath.Join("../..", "serviceAccountKey.json"),
			filepath.Join("backend", "serviceAccountKey.json"),
		}
		for _, c := range candidates {
			if d, err := os.ReadFile(c); err == nil && len(d) > 0 {
				saJSON = d
				log.Info("Push: auto-discovered serviceAccountKey.json", zap.String("path", c))
				break
			}
		}
	}

	if len(saJSON) == 0 {
		log.Warn("Push: Firebase credentials not found, running in development log sender mode")
		return NewLogSender()
	}

	// Auto-extract project_id from service account JSON if not explicitly provided
	if projectID == "" {
		var parsed struct {
			ProjectID string `json:"project_id"`
		}
		if err := json.Unmarshal(saJSON, &parsed); err == nil && parsed.ProjectID != "" {
			projectID = parsed.ProjectID
		}
	}

	if projectID == "" {
		log.Warn("Push: Firebase projectID missing, falling back to log sender")
		return NewLogSender()
	}

	sender, err := NewFCMSender(ctx, projectID, saJSON)
	if err != nil {
		log.Warn("Push: FCM v1 init failed, falling back to log sender", zap.Error(err))
		return NewLogSender()
	}
	log.Info("Push: FCM v1 enabled", zap.String("project", projectID))
	return sender
}
