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
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := roleCanAccess(test.role, test.method, test.route); got != test.allowed {
				t.Errorf("roleCanAccess(%q, %q, %q) = %t; want %t", test.role, test.method, test.route, got, test.allowed)
			}
		})
	}
}
