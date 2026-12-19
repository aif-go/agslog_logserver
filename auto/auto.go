package auto

import (
	"github.com/aif-go/ag-core/ag"
	agsloglogserverv1 "github.com/aif-go/agslog_logserver"
)

func init() {
	ag.RegisterModule(agsloglogserverv1.FxAgLogServerStagedModule())
}
