package platform

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDefaultPolicyChecker_GetRolePermissions(t *testing.T) {
	checker := NewDefaultPolicyChecker(nil)

	perms := checker.GetRolePermissions("super_admin")
	if len(perms) == 0 {
		t.Fatal("super_admin should have permissions")
	}

	// Check some key permissions exist
	hasUserManage := false
	for _, p := range perms {
		if p == PermUserManage {
			hasUserManage = true
			break
		}
	}
	if !hasUserManage {
		t.Fatal("super_admin should have PermUserManage")
	}

	// Non-existent role
	perms = checker.GetRolePermissions("non_existent")
	if perms != nil {
		t.Fatal("non-existent role should return nil")
	}
}

func TestDefaultPolicyChecker_HasPermission(t *testing.T) {
	checker := NewDefaultPolicyChecker(nil)

	principal := &Principal{
		UserID: 1,
		Roles:  []string{"estate_manager"},
	}

	if !checker.HasPermission(principal, PermEstateRead) {
		t.Fatal("estate_manager should have PermEstateRead")
	}

	if checker.HasPermission(principal, PermUserManage) {
		t.Fatal("estate_manager should NOT have PermUserManage")
	}
}

func TestDefaultPolicyChecker_Can(t *testing.T) {
	checker := NewDefaultPolicyChecker(nil)

	// Principal with estate_manager role and scope for estate 1
	principal := &Principal{
		UserID: 1,
		Roles:  []string{"estate_manager"},
		Scope: Scope{
			CompanyID:  ptrInt64(1),
			EstateID:   ptrInt64(1),
		},
	}

	// Resource in same estate - should allow
	resourceScope := Scope{
		CompanyID: ptrInt64(1),
		EstateID:  ptrInt64(1),
	}
	if !checker.Can(context.Background(), principal, PermEstateRead, resourceScope) {
		t.Fatal("Should allow access to same estate")
	}

	// Resource in different estate - should deny
	resourceScope = Scope{
		CompanyID: ptrInt64(1),
		EstateID:  ptrInt64(2),
	}
	if checker.Can(context.Background(), principal, PermEstateRead, resourceScope) {
		t.Fatal("Should deny access to different estate")
	}

	// Principal without permission - should deny
	principalNoPerm := &Principal{
		UserID: 2,
		Roles:  []string{"krani"},
		Scope: Scope{
			CompanyID: ptrInt64(1),
			EstateID:  ptrInt64(1),
		},
	}
	if checker.Can(context.Background(), principalNoPerm, PermEstateRead, resourceScope) {
		t.Fatal("krani should not have PermEstateRead")
	}
}

func TestDefaultPolicyChecker_CanAny(t *testing.T) {
	checker := NewDefaultPolicyChecker(nil)

	principal := &Principal{
		UserID: 1,
		Roles:  []string{"afdeling_asisten"},
		Scope: Scope{
			CompanyID:  ptrInt64(1),
			EstateID:   ptrInt64(1),
			AfdelingID: ptrInt64(1),
		},
	}

	resourceScope := Scope{
		CompanyID:  ptrInt64(1),
		EstateID:   ptrInt64(1),
		AfdelingID: ptrInt64(1),
	}

	// Has one of the permissions
	if !checker.CanAny(context.Background(), principal, []Permission{PermHarvestRead, PermHarvestWrite}, resourceScope) {
		t.Fatal("Should allow with any matching permission")
	}

	// Has none of the permissions
	if checker.CanAny(context.Background(), principal, []Permission{PermUserManage, PermRoleManage}, resourceScope) {
		t.Fatal("Should deny when no matching permission")
	}
}

func TestDefaultPolicyChecker_CanAll(t *testing.T) {
	checker := NewDefaultPolicyChecker(nil)

	principal := &Principal{
		UserID: 1,
		Roles:  []string{"estate_manager"},
		Scope: Scope{
			CompanyID: ptrInt64(1),
			EstateID:  ptrInt64(1),
		},
	}

	resourceScope := Scope{
		CompanyID: ptrInt64(1),
		EstateID:  ptrInt64(1),
	}

	// Has all permissions
	if !checker.CanAll(context.Background(), principal, []Permission{PermEstateRead, PermEstateWrite}, resourceScope) {
		t.Fatal("Should allow with all matching permissions")
	}

	// Missing one permission
	if checker.CanAll(context.Background(), principal, []Permission{PermEstateRead, PermUserManage}, resourceScope) {
		t.Fatal("Should deny when missing a permission")
	}
}

func TestSuperAdminBypassesScope(t *testing.T) {
	checker := NewDefaultPolicyChecker(nil)

	principal := &Principal{
		UserID: 1,
		Roles:  []string{"super_admin"},
		Scope: Scope{
			CompanyID: ptrInt64(999), // Different company
		},
	}

	resourceScope := Scope{
		CompanyID: ptrInt64(1),
		EstateID:  ptrInt64(1),
	}

	// Super admin should bypass scope checks
	if !checker.Can(context.Background(), principal, PermEstateRead, resourceScope) {
		t.Fatal("super_admin should bypass scope checks")
	}
}

func TestScopeFromRequest(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/blocks?company_id=1&estate_id=2&afdeling_id=3&block_ids=10,11,12", nil)
	scope := ScopeFromRequest(req)

	if scope.CompanyID == nil || *scope.CompanyID != 1 {
		t.Fatalf("Expected company_id=1, got %v", scope.CompanyID)
	}
	if scope.EstateID == nil || *scope.EstateID != 2 {
		t.Fatalf("Expected estate_id=2, got %v", scope.EstateID)
	}
	if scope.AfdelingID == nil || *scope.AfdelingID != 3 {
		t.Fatalf("Expected afdeling_id=3, got %v", scope.AfdelingID)
	}
	if len(scope.BlockIDs) != 3 || scope.BlockIDs[0] != 10 || scope.BlockIDs[1] != 11 || scope.BlockIDs[2] != 12 {
		t.Fatalf("Expected block_ids=[10,11,12], got %v", scope.BlockIDs)
	}
}

func TestRequirePermissionMiddleware(t *testing.T) {
	checker := NewDefaultPolicyChecker(nil)

	handler := RequirePermission(checker, PermEstateRead, func(r *http.Request) Scope {
		return ScopeFromRequest(r)
	})(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	}))

	// Request with valid principal and scope
	req := httptest.NewRequest(http.MethodGet, "/api/estates?company_id=1&estate_id=1", nil)
	ctx := SetPrincipal(req.Context(), &Principal{
		UserID: 1,
		Roles:  []string{"estate_manager"},
		Scope: Scope{
			CompanyID: ptrInt64(1),
			EstateID:  ptrInt64(1),
		},
	})
	req = req.WithContext(ctx)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("Expected 200, got %d", rec.Code)
	}

	// Request with insufficient scope
	req2 := httptest.NewRequest(http.MethodGet, "/api/estates?company_id=1&estate_id=2", nil)
	ctx2 := SetPrincipal(req2.Context(), &Principal{
		UserID: 1,
		Roles:  []string{"estate_manager"},
		Scope: Scope{
			CompanyID: ptrInt64(1),
			EstateID:  ptrInt64(1), // Different from resource estate_id=2
		},
	})
	req2 = req2.WithContext(ctx2)

	rec2 := httptest.NewRecorder()
	handler.ServeHTTP(rec2, req2)

	if rec2.Code != http.StatusForbidden {
		t.Fatalf("Expected 403, got %d", rec2.Code)
	}
}

func TestResourceScopeBuilder(t *testing.T) {
	scope := NewResourceScopeBuilder().
		WithCompanyID(1).
		WithEstateID(2).
		WithAfdelingID(3).
		WithBlockIDs([]int64{10, 11}).
		WithDepartment("harvest").
		WithPosition("krani").
		Build()

	if scope.CompanyID == nil || *scope.CompanyID != 1 {
		t.Fatal("CompanyID not set")
	}
	if scope.EstateID == nil || *scope.EstateID != 2 {
		t.Fatal("EstateID not set")
	}
	if scope.AfdelingID == nil || *scope.AfdelingID != 3 {
		t.Fatal("AfdelingID not set")
	}
	if len(scope.BlockIDs) != 2 {
		t.Fatal("BlockIDs not set")
	}
	if scope.Department != "harvest" {
		t.Fatal("Department not set")
	}
	if scope.Position != "krani" {
		t.Fatal("Position not set")
	}
}

func ptrInt64(n int64) *int64 {
	return &n
}
