package platform

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

// Authz errors
var (
	ErrForbidden       = errors.New("authz: forbidden")
	ErrInsufficientScope = errors.New("authz: insufficient scope")
)

// Permission represents a specific permission
type Permission string

const (
	// Master data permissions
	PermCompanyRead   Permission = "company:read"
	PermCompanyWrite  Permission = "company:write"
	PermEstateRead    Permission = "estate:read"
	PermEstateWrite   Permission = "estate:write"
	PermAfdelingRead  Permission = "afdeling:read"
	PermAfdelingWrite Permission = "afdeling:write"
	PermBlockRead     Permission = "block:read"
	PermBlockWrite    Permission = "block:write"

	// Harvest permissions
	PermHarvestRead   Permission = "harvest:read"
	PermHarvestWrite  Permission = "harvest:write"
	PermHarvestApprove Permission = "harvest:approve"

	// Transport permissions
	PermTransportRead  Permission = "transport:read"
	PermTransportWrite Permission = "transport:write"

	// Mill permissions
	PermMillRead  Permission = "mill:read"
	PermMillWrite Permission = "mill:write"

	// Inventory permissions
	PermInventoryRead  Permission = "inventory:read"
	PermInventoryWrite Permission = "inventory:write"

	// Procurement permissions
	PermProcurementRead  Permission = "procurement:read"
	PermProcurementWrite Permission = "procurement:write"

	// Agronomy permissions
	PermAgronomyRead  Permission = "agronomy:read"
	PermAgronomyWrite Permission = "agronomy:write"

	// HR permissions
	PermHRRead  Permission = "hr:read"
	PermHRWrite Permission = "hr:write"

	// Finance permissions
	PermFinanceRead  Permission = "finance:read"
	PermFinanceWrite Permission = "finance:write"

	// Sales permissions
	PermSalesRead  Permission = "sales:read"
	PermSalesWrite Permission = "sales:write"

	// Compliance permissions
	PermComplianceRead  Permission = "compliance:read"
	PermComplianceWrite Permission = "compliance:write"

	// BI/Reporting permissions
	PermBIRead Permission = "bi:read"

	// Admin permissions
	PermUserManage    Permission = "user:manage"
	PermRoleManage    Permission = "role:manage"
	PermPermissionManage Permission = "permission:manage"
	PermAuditRead     Permission = "audit:read"
	PermConfigManage  Permission = "config:manage"
)

// Role represents a role with associated permissions
type Role struct {
	Name        string
	Permissions []Permission
}

// DefaultRoles defines the default roles for the system
var DefaultRoles = map[string]Role{
	"super_admin": {
		Name: "super_admin",
		Permissions: []Permission{
			PermCompanyRead, PermCompanyWrite,
			PermEstateRead, PermEstateWrite,
			PermAfdelingRead, PermAfdelingWrite,
			PermBlockRead, PermBlockWrite,
			PermHarvestRead, PermHarvestWrite, PermHarvestApprove,
			PermTransportRead, PermTransportWrite,
			PermMillRead, PermMillWrite,
			PermInventoryRead, PermInventoryWrite,
			PermProcurementRead, PermProcurementWrite,
			PermAgronomyRead, PermAgronomyWrite,
			PermHRRead, PermHRWrite,
			PermFinanceRead, PermFinanceWrite,
			PermSalesRead, PermSalesWrite,
			PermComplianceRead, PermComplianceWrite,
			PermBIRead,
			PermUserManage, PermRoleManage, PermPermissionManage, PermAuditRead, PermConfigManage,
		},
	},
	"estate_manager": {
		Name: "estate_manager",
		Permissions: []Permission{
			PermEstateRead, PermEstateWrite,
			PermAfdelingRead, PermAfdelingWrite,
			PermBlockRead, PermBlockWrite,
			PermHarvestRead, PermHarvestWrite, PermHarvestApprove,
			PermTransportRead, PermTransportWrite,
			PermMillRead,
			PermInventoryRead, PermInventoryWrite,
			PermProcurementRead,
			PermAgronomyRead, PermAgronomyWrite,
			PermHRRead,
			PermFinanceRead,
			PermBIRead,
		},
	},
	"afdeling_asisten": {
		Name: "afdeling_asisten",
		Permissions: []Permission{
			PermAfdelingRead,
			PermBlockRead,
			PermHarvestRead, PermHarvestWrite,
			PermTransportRead,
			PermInventoryRead,
			PermAgronomyRead,
			PermHRRead,
			PermBIRead,
		},
	},
	"krani": {
		Name: "krani",
		Permissions: []Permission{
			PermBlockRead,
			PermHarvestWrite,
		},
	},
	"mandor": {
		Name: "mandor",
		Permissions: []Permission{
			PermBlockRead,
			PermHarvestRead, PermHarvestWrite,
			PermTransportRead,
		},
	},
	"mill_operator": {
		Name: "mill_operator",
		Permissions: []Permission{
			PermMillRead, PermMillWrite,
			PermTransportRead,
		},
	},
	"warehouse_admin": {
		Name: "warehouse_admin",
		Permissions: []Permission{
			PermInventoryRead, PermInventoryWrite,
			PermProcurementRead,
		},
	},
	"agronomist": {
		Name: "agronomist",
		Permissions: []Permission{
			PermBlockRead,
			PermAgronomyRead, PermAgronomyWrite,
			PermInventoryRead,
		},
	},
	"finance_staff": {
		Name: "finance_staff",
		Permissions: []Permission{
			PermFinanceRead, PermFinanceWrite,
			PermInventoryRead,
			PermProcurementRead,
			PermBIRead,
		},
	},
	"auditor": {
		Name: "auditor",
		Permissions: []Permission{
			PermCompanyRead,
			PermEstateRead,
			PermAfdelingRead,
			PermBlockRead,
			PermHarvestRead,
			PermTransportRead,
			PermMillRead,
			PermInventoryRead,
			PermProcurementRead,
			PermAgronomyRead,
			PermHRRead,
			PermFinanceRead,
			PermSalesRead,
			PermComplianceRead,
			PermBIRead,
			PermAuditRead,
		},
	},
}

// Scope represents data access scope
type Scope struct {
	CompanyID   *int64
	EstateID    *int64
	AfdelingID  *int64
	BlockIDs    []int64
	Department  string
	Position    string
}

// Principal represents an authenticated user with roles and scope
type Principal struct {
	UserID   int64
	Roles    []string
	Scope    Scope
	Metadata map[string]string
}

// PolicyChecker defines the interface for policy evaluation
type PolicyChecker interface {
	Can(ctx context.Context, principal *Principal, permission Permission, resourceScope Scope) bool
	CanAny(ctx context.Context, principal *Principal, permissions []Permission, resourceScope Scope) bool
	CanAll(ctx context.Context, principal *Principal, permissions []Permission, resourceScope Scope) bool
}

// DefaultPolicyChecker implements PolicyChecker with RBAC + scope checking
type DefaultPolicyChecker struct {
	roles map[string]Role
}

// NewDefaultPolicyChecker creates a new policy checker
func NewDefaultPolicyChecker(customRoles map[string]Role) *DefaultPolicyChecker {
	roles := make(map[string]Role)
	for k, v := range DefaultRoles {
		roles[k] = v
	}
	for k, v := range customRoles {
		roles[k] = v
	}
	return &DefaultPolicyChecker{roles: roles}
}

// GetRolePermissions returns all permissions for a role
func (p *DefaultPolicyChecker) GetRolePermissions(roleName string) []Permission {
	if role, ok := p.roles[roleName]; ok {
		return role.Permissions
	}
	return nil
}

// HasPermission checks if principal has a specific permission via any role
func (p *DefaultPolicyChecker) HasPermission(principal *Principal, perm Permission) bool {
	for _, roleName := range principal.Roles {
		if perms := p.GetRolePermissions(roleName); perms != nil {
			for _, p := range perms {
				if p == perm {
					return true
				}
			}
		}
	}
	return false
}

// Can checks if principal can perform an action on a resource
func (p *DefaultPolicyChecker) Can(ctx context.Context, principal *Principal, permission Permission, resourceScope Scope) bool {
	// Check permission
	if !p.HasPermission(principal, permission) {
		return false
	}

	// Check scope
	return p.checkScope(principal, resourceScope)
}

// CanAny checks if principal has any of the permissions
func (p *DefaultPolicyChecker) CanAny(ctx context.Context, principal *Principal, permissions []Permission, resourceScope Scope) bool {
	for _, perm := range permissions {
		if p.Can(ctx, principal, perm, resourceScope) {
			return true
		}
	}
	return false
}

// CanAll checks if principal has all permissions
func (p *DefaultPolicyChecker) CanAll(ctx context.Context, principal *Principal, permissions []Permission, resourceScope Scope) bool {
	for _, perm := range permissions {
		if !p.Can(ctx, principal, perm, resourceScope) {
			return false
		}
	}
	return true
}

// checkScope verifies if principal's scope allows access to resource scope
func (p *DefaultPolicyChecker) checkScope(principal *Principal, resourceScope Scope) bool {
	// Super admin bypasses scope checks
	for _, roleName := range principal.Roles {
		if roleName == "super_admin" {
			return true
		}
	}

	// Company scope
	if principal.Scope.CompanyID != nil && resourceScope.CompanyID != nil {
		if *principal.Scope.CompanyID != *resourceScope.CompanyID {
			return false
		}
	}

	// Estate scope
	if principal.Scope.EstateID != nil && resourceScope.EstateID != nil {
		if *principal.Scope.EstateID != *resourceScope.EstateID {
			return false
		}
	}

	// Afdeling scope
	if principal.Scope.AfdelingID != nil && resourceScope.AfdelingID != nil {
		if *principal.Scope.AfdelingID != *resourceScope.AfdelingID {
			return false
		}
	}

	// Block scope - principal must have access to at least one of the resource blocks
	if len(principal.Scope.BlockIDs) > 0 && len(resourceScope.BlockIDs) > 0 {
		hasAccess := false
		for _, rBlockID := range resourceScope.BlockIDs {
			for _, pBlockID := range principal.Scope.BlockIDs {
				if pBlockID == rBlockID {
					hasAccess = true
					break
				}
			}
			if hasAccess {
				break
			}
		}
		if !hasAccess {
			return false
		}
	}

	return true
}

// RequirePermission creates middleware that checks for a specific permission
func RequirePermission(checker PolicyChecker, perm Permission, getResourceScope func(*http.Request) Scope) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			principal, ok := GetPrincipal(r.Context())
			if !ok {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}

			resourceScope := getResourceScope(r)
			if !checker.Can(r.Context(), principal, perm, resourceScope) {
				http.Error(w, ErrForbidden.Error(), http.StatusForbidden)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// RequireAnyPermission creates middleware that checks for any of the permissions
func RequireAnyPermission(checker PolicyChecker, perms []Permission, getResourceScope func(*http.Request) Scope) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			principal, ok := GetPrincipal(r.Context())
			if !ok {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}

			resourceScope := getResourceScope(r)
			if !checker.CanAny(r.Context(), principal, perms, resourceScope) {
				http.Error(w, ErrForbidden.Error(), http.StatusForbidden)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// principalKey is a context key for principal
type principalKey struct{}

// SetPrincipal adds principal to context
func SetPrincipal(ctx context.Context, principal *Principal) context.Context {
	return context.WithValue(ctx, principalKey{}, principal)
}

// GetPrincipal extracts principal from context
func GetPrincipal(ctx context.Context) (*Principal, bool) {
	p, ok := ctx.Value(principalKey{}).(*Principal)
	return p, ok
}

// ScopeFromRequest extracts scope from request (query params, path params, etc.)
func ScopeFromRequest(r *http.Request) Scope {
	scope := Scope{}

	// Extract from query params
	if companyID := r.URL.Query().Get("company_id"); companyID != "" {
		if id := parseInt64(companyID); id != 0 {
			scope.CompanyID = &id
		}
	}
	if estateID := r.URL.Query().Get("estate_id"); estateID != "" {
		if id := parseInt64(estateID); id != 0 {
			scope.EstateID = &id
		}
	}
	if afdelingID := r.URL.Query().Get("afdeling_id"); afdelingID != "" {
		if id := parseInt64(afdelingID); id != 0 {
			scope.AfdelingID = &id
		}
	}

	// Extract block IDs from query (comma-separated)
	if blockIDs := r.URL.Query().Get("block_ids"); blockIDs != "" {
		for _, idStr := range strings.Split(blockIDs, ",") {
			if id := parseInt64(strings.TrimSpace(idStr)); id != 0 {
				scope.BlockIDs = append(scope.BlockIDs, id)
			}
		}
	}

	return scope
}

func parseInt64(s string) int64 {
	var n int64
	fmt.Sscanf(s, "%d", &n)
	return n
}

// ResourceScopeBuilder helps build resource scope for authorization checks
type ResourceScopeBuilder struct {
	scope Scope
}

func NewResourceScopeBuilder() *ResourceScopeBuilder {
	return &ResourceScopeBuilder{}
}

func (b *ResourceScopeBuilder) WithCompanyID(id int64) *ResourceScopeBuilder {
	b.scope.CompanyID = &id
	return b
}

func (b *ResourceScopeBuilder) WithEstateID(id int64) *ResourceScopeBuilder {
	b.scope.EstateID = &id
	return b
}

func (b *ResourceScopeBuilder) WithAfdelingID(id int64) *ResourceScopeBuilder {
	b.scope.AfdelingID = &id
	return b
}

func (b *ResourceScopeBuilder) WithBlockIDs(ids []int64) *ResourceScopeBuilder {
	b.scope.BlockIDs = ids
	return b
}

func (b *ResourceScopeBuilder) WithDepartment(dept string) *ResourceScopeBuilder {
	b.scope.Department = dept
	return b
}

func (b *ResourceScopeBuilder) WithPosition(pos string) *ResourceScopeBuilder {
	b.scope.Position = pos
	return b
}

func (b *ResourceScopeBuilder) Build() Scope {
	return b.scope
}
