package models

type DashboardSummary struct {
	CustomersTotal       int64 `json:"customers_total"`
	ActionsToday         int64 `json:"actions_today"`
	ActiveRulesetVersion *int  `json:"active_ruleset_version"`
}
