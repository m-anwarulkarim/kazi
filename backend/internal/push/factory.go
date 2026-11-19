package push

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"go.uber.org/zap"
)

// NewSenderFromConfig builds the FCM v1 sender from FIREBASE_PROJECT_ID and
// FIREBASE_SERVICE_ACCOUNT_JSON (raw JSON or a file path). It always returns a usable
// Sender, falling back to the log sender when credentials are missing or invalid, so
// the API and the worker behave identically.
func NewSenderFromConfig(ctx context.Context, projectID, serviceAccount string, log *zap.Logger) Sender {
	if projectID == "" || serviceAccount == "" {
		log.Info("Push: log (development)")
		return NewLogSender()
	}
	var saJSON []byte
	if strings.HasPrefix(strings.TrimSpace(serviceAccount), "{") {
		saJSON = []byte(serviceAccount)
	} else {
		data, err := os.ReadFile(serviceAccount)
		if err != nil {
			for _, c := range []string{
				filepath.Join("backend", serviceAccount),
				filepath.Join("..", serviceAccount),
			} {
				if d, e := os.ReadFile(c); e == nil {
					data, err = d, nil
					break
				}
			}
		}
		if err != nil {
			log.Warn("Push: failed to read FIREBASE_SERVICE_ACCOUNT_JSON file, falling back to log sender", zap.Error(err))
		}
		saJSON = data
	}
	if len(saJSON) == 0 {
		log.Info("Push: log (development)")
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
