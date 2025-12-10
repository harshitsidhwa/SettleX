package splitmind

import (
	"github.com/harshit.sidhwa/SettleX/internal/app/expense/dtos"
	"github.com/harshit.sidhwa/SettleX/internal/app/expense/splitmind/EqualSplitStrategy"
	"github.com/harshit.sidhwa/SettleX/internal/app/expense/splitmind/ManualSplitStrategy"
	"github.com/harshit.sidhwa/SettleX/internal/app/expense/splitmind/PercentageSplitStrategy"
	apperrors "github.com/harshit.sidhwa/SettleX/pkg/errors"
)

// Manager creates and manages split strategies
type Manager struct {
	strategies map[dtos.SplitType]Strategy
}

// NewManager creates a new strategy manager
func NewManager() *Manager {
	manager := &Manager{
		strategies: make(map[dtos.SplitType]Strategy),
	}

	// Register all strategies
	manager.Register(EqualSplitStrategy.New())
	manager.Register(PercentageSplitStrategy.New())
	manager.Register(ManualSplitStrategy.New())

	return manager
}

// Register registers a new split strategy
func (m *Manager) Register(strategy Strategy) {
	m.strategies[strategy.Type()] = strategy
}

// GetStrategy returns the strategy for the given split type
func (m *Manager) GetStrategy(splitType dtos.SplitType) (Strategy, error) {
	strategy, exists := m.strategies[splitType]
	if !exists {
		return nil, apperrors.ErrInvalidSplitType
	}
	return strategy, nil
}

// ValidateSplit validates a split using the appropriate strategy
func (m *Manager) ValidateSplit(req *dtos.CreateExpenseRequest) error {
	strategy, err := m.GetStrategy(req.SplitType)
	if err != nil {
		return err
	}
	return strategy.Validate(req)
}

// CalculateSplit calculates split amounts using the appropriate strategy
func (m *Manager) CalculateSplit(req *dtos.CreateExpenseRequest) ([]dtos.SplitInput, error) {
	strategy, err := m.GetStrategy(req.SplitType)
	if err != nil {
		return nil, err
	}
	return strategy.Calculate(req)
}
