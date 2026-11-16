package auth

// Roles — must match users.role CHECK constraint
const (
	RoleCustomer   = "customer"
	RoleMerchant   = "merchant"
	RoleRider      = "driver"
	RoleDriver     = "driver"
	RoleAdmin      = "admin"
	RoleSuperAdmin = "super_admin"

	StatusActive    = "active"
	StatusSuspended = "suspended"
	StatusBanned    = "banned"
)
