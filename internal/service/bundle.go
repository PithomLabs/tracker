package service

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/PithomLabs/tracker/internal/domain"
	"github.com/PithomLabs/tracker/internal/reconcile"
)

// AssessBundle validates and assesses a self-contained data bundle with no
// local reads. This is the Sprite tool path: pure function over supplied
// data, usable identically on the local machine and on a Sprite.
func (s *Service) AssessBundle(raw []byte) ([]domain.ItemAssessment, error) {
	_ = s
	var b reconcile.Bundle
	if err := json.Unmarshal(raw, &b); err != nil {
		return nil, fmt.Errorf("bundle: %w", err)
	}
	if err := reconcile.ValidateBundle(b); err != nil {
		return nil, err
	}
	return reconcile.ReconcileBundle(b, time.Now().UTC()), nil
}
