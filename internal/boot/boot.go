package boot

import (
	"database/sql"

	"github.com/harshit.sidhwa/SettleX/internal/app/common"
	"github.com/harshit.sidhwa/SettleX/internal/app/expense"
	"github.com/harshit.sidhwa/SettleX/internal/app/group"
	"github.com/harshit.sidhwa/SettleX/internal/app/user"
	"github.com/harshit.sidhwa/SettleX/internal/router"
	"github.com/harshit.sidhwa/SettleX/pkg/logger"
)

// NewContainer initializes and wires up all application dependencies
func NewContainer(db *sql.DB, log logger.Logger) *router.Handler {
	// Initialize repositories
	userRepo := user.NewRepository(db)
	expenseRepo := expense.NewRepository(db)
	groupRepo := group.NewRepository(db)

	// Initialize services
	userSvc := user.NewService(userRepo)
	expenseSvc := expense.NewService(expenseRepo)
	groupSvc := group.NewService(groupRepo)

	// Initialize controllers
	expenseCtrl := expense.NewController(expenseSvc, log)
	userCtrl := user.NewController(userSvc, log)
	groupCtrl := group.NewController(groupSvc, log)
	commonCtrl := common.NewController(log)

	// Create router handler
	return router.NewHandler(expenseCtrl, userCtrl, groupCtrl, commonCtrl, log)
}
