package main

import "testing"

func TestRoleCanAccess(t *testing.T) {
	tests := []struct {
		name    string
		role    string
		method  string
		route   string
		allowed bool
	}{
		{"external system creates authorization", roleExternalPaymentSystem, "POST", "/authorization-attempts", true},
		{"external system cannot list authorizations", roleExternalPaymentSystem, "GET", "/authorization-attempts", false},
		{"fraud specialist can update card", roleFraudSpecialist, "PUT", "/cards/:id", true},
		{"fraud specialist cannot delete card", roleFraudSpecialist, "DELETE", "/cards/:id", false},
		{"administrator can delete customer", roleSystemAdministrator, "DELETE", "/customers/:id", true},
		{"ruleset specialist can create ruleset", roleRulesetSpecialist, "POST", "/rulesets", true},
		{"ruleset specialist cannot read users", roleRulesetSpecialist, "GET", "/users", false},
		{"auditor can read audit logs", roleAuditor, "GET", "/audit-logs", true},
		{"auditor cannot write rulesets", roleAuditor, "POST", "/rulesets", false},
		{"fraud specialist can read report attempts", roleFraudSpecialist, "GET", "/authorization-attempts", true},
		{"administrator can read report customers", roleSystemAdministrator, "GET", "/customers", true},
		{"auditor can read report attempts", roleAuditor, "GET", "/authorization-attempts", true},
		{"ruleset specialist cannot read report attempts", roleRulesetSpecialist, "GET", "/authorization-attempts", false},
		{"payment system can evaluate using active ruleset", roleExternalPaymentSystem, "POST", "/antifraud/evaluate", true},
		{"all authenticated roles can load dashboard summary", roleExternalPaymentSystem, "GET", "/dashboard/summary", true},
		{"profile can be read independently of application role", roleRulesetSpecialist, "GET", "/profile", true},
		{"profile can be updated independently of application role", roleAuditor, "PUT", "/profile", true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := roleCanAccess(test.role, test.method, test.route); got != test.allowed {
				t.Errorf("roleCanAccess(%q, %q, %q) = %t; want %t", test.role, test.method, test.route, got, test.allowed)
			}
		})
	}
}
