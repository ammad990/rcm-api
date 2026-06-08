package workflows_templates

import "github.com/AR-Proactive/workflows-api/handlers/misc"

type Filters struct {
	misc.RootFilters

	CompanyId string `json:"company_id,omitempty"`
	ClientUrl string `json:"client_url,omitempty"`
}
