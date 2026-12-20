package authorization

// Permission is a stable, server-side capability checked by API handlers.
// Resource ownership, branch scope and separation-of-duties are additional
// contextual checks; a role grant alone must never bypass those policies.
type Permission string

const (
	OrganizationRead     Permission = "organization.read"
	OrganizationManage   Permission = "organization.manage"
	MembersRead          Permission = "members.read"
	MembersManage        Permission = "members.manage"
	SuppliersRead        Permission = "suppliers.read"
	SuppliersManage      Permission = "suppliers.manage"
	SuppliersVerify      Permission = "suppliers.verify"
	RequestsRead         Permission = "requests.read"
	RequestsCreate       Permission = "requests.create"
	RequestsManage       Permission = "requests.manage"
	RequestsApprove      Permission = "requests.approve"
	BudgetsRead          Permission = "budgets.read"
	BudgetsManage        Permission = "budgets.manage"
	RFQsRead             Permission = "rfqs.read"
	RFQsManage           Permission = "rfqs.manage"
	PurchaseOrdersRead   Permission = "purchase_orders.read"
	PurchaseOrdersManage Permission = "purchase_orders.manage"
	AuditRead            Permission = "audit.read"
)

const (
	RoleOwner              = "owner"
	RoleAdmin              = "admin"
	RoleProcurementManager = "procurement_manager"
	RoleProcurementOfficer = "procurement_officer"
	RoleFinanceOfficer     = "finance_officer"
	RoleManager            = "manager"
	RoleRequester          = "requester"
	RoleAuditor            = "auditor"
)

var rolePermissions = map[string]map[Permission]struct{}{
	RoleOwner: allPermissions(),
	RoleAdmin: allPermissions(),
	RoleProcurementManager: grant(
		OrganizationRead, MembersRead, SuppliersRead, SuppliersManage, SuppliersVerify,
		RequestsRead, RequestsManage, RequestsApprove,
		BudgetsRead, RFQsRead, RFQsManage, PurchaseOrdersRead, PurchaseOrdersManage, AuditRead,
	),
	RoleProcurementOfficer: grant(
		OrganizationRead, SuppliersRead, SuppliersManage,
		RequestsRead, RequestsCreate, RequestsManage,
		RFQsRead, RFQsManage, PurchaseOrdersRead, PurchaseOrdersManage,
	),
	RoleFinanceOfficer: grant(
		OrganizationRead, RequestsRead, BudgetsRead, BudgetsManage,
		PurchaseOrdersRead, AuditRead,
	),
	RoleManager: grant(
		OrganizationRead, RequestsRead, RequestsApprove, BudgetsRead,
	),
	RoleRequester: grant(
		OrganizationRead, RequestsRead, RequestsCreate,
	),
	RoleAuditor: grant(
		OrganizationRead, MembersRead, SuppliersRead, RequestsRead,
		BudgetsRead, RFQsRead, PurchaseOrdersRead, AuditRead,
	),
}

// HasPermission reports whether a known organization role grants a capability.
// Unknown roles and permissions are denied by default.
func HasPermission(role string, permission Permission) bool {
	permissions, ok := rolePermissions[role]
	if !ok {
		return false
	}
	_, ok = permissions[permission]
	return ok
}

func grant(permissions ...Permission) map[Permission]struct{} {
	result := make(map[Permission]struct{}, len(permissions))
	for _, permission := range permissions {
		result[permission] = struct{}{}
	}
	return result
}

func allPermissions() map[Permission]struct{} {
	return grant(
		OrganizationRead, OrganizationManage, MembersRead, MembersManage,
		SuppliersRead, SuppliersManage, SuppliersVerify, RequestsRead, RequestsCreate,
		RequestsManage, RequestsApprove, BudgetsRead, BudgetsManage,
		RFQsRead, RFQsManage, PurchaseOrdersRead, PurchaseOrdersManage, AuditRead,
	)
}
