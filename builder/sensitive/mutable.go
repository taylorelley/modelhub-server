package sensitive

import (
	"log/slog"

	"github.com/taylorelley/modelhub-server/builder/sensitive/internal"
	ss_type "github.com/taylorelley/modelhub-server/common/types/sensitive"
)

type Mutable struct {
	NewChecker func(data *internal.SensitiveWordData) ss_type.SensitiveChecker
	ss_type.SensitiveChecker
}

func NewMutableACAutomation(loader internal.Loader) ss_type.SensitiveChecker {
	data, err := loader.Load()
	if err != nil {
		slog.Error("Failed to load sensitive data",
			slog.String("error", err.Error()))
	}
	checker := NewACAutomation(data)

	mutableChecker := &Mutable{
		NewChecker:       NewACAutomation,
		SensitiveChecker: checker,
	}
	loader.Subscribe(mutableChecker)
	return mutableChecker
}

func (m *Mutable) Update(data *internal.SensitiveWordData) error {
	m.SensitiveChecker = m.NewChecker(data)
	return nil
}
