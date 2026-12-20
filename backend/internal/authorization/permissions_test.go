package authorization

import "testing"

func TestHasPermission(t *testing.T) {
	tests := []struct {
		name       string
		role       string
		permission Permission
		want       bool
	}{
		{"owner can manage members", RoleOwner, MembersManage, true},
		{"admin can manage suppliers", RoleAdmin, SuppliersManage, true},
		{"procurement manager can verify suppliers", RoleProcurementManager, SuppliersVerify, true},
		{"procurement officer cannot verify suppliers", RoleProcurementOfficer, SuppliersVerify, false},
		{"requester cannot verify suppliers", RoleRequester, SuppliersVerify, false},
		{"requester can create requests", RoleRequester, RequestsCreate, true},
		{"requester cannot approve requests", RoleRequester, RequestsApprove, false},
		{"finance can manage budgets", RoleFinanceOfficer, BudgetsManage, true},
		{"finance cannot manage suppliers", RoleFinanceOfficer, SuppliersManage, false},
		{"auditor can read audit", RoleAuditor, AuditRead, true},
		{"auditor cannot modify purchase orders", RoleAuditor, PurchaseOrdersManage, false},
		{"unknown role denied", "custom_role", RequestsRead, false},
		{"unknown permission denied", RoleOwner, Permission("system.root"), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := HasPermission(tt.role, tt.permission); got != tt.want {
				t.Fatalf("HasPermission(%q, %q) = %v, want %v", tt.role, tt.permission, got, tt.want)
			}
		})
	}
}
