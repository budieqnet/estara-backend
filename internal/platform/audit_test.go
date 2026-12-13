package platform

import (
"context"
"net/http"
"net/http/httptest"
"testing"
"time"
)

type MockAuditStore struct {
records []*AuditRecord
}

func NewMockAuditStore() *MockAuditStore {
return &MockAuditStore{records: make([]*AuditRecord, 0)}
}

func (m *MockAuditStore) Save(ctx context.Context, record *AuditRecord) error {
record.ID = int64(len(m.records) + 1)
m.records = append(m.records, record)
return nil
}

func (m *MockAuditStore) GetByID(ctx context.Context, id int64) (*AuditRecord, error) {
for _, r := range m.records {
if r.ID == id {
return r, nil
}
}
return nil, ErrAuditNotFound
}

func (m *MockAuditStore) List(ctx context.Context, filter AuditFilter, limit, offset int) ([]*AuditRecord, int, error) {
var filtered []*AuditRecord
for _, r := range m.records {
if filter.UserID != nil && r.UserID != *filter.UserID {
continue
}
if filter.Action != nil && r.Action != *filter.Action {
continue
}
if filter.ResourceType != "" && r.ResourceType != filter.ResourceType {
continue
}
if filter.ResourceID != "" && r.ResourceID != filter.ResourceID {
continue
}
if filter.StartTime != nil && r.Timestamp.Before(*filter.StartTime) {
continue
}
if filter.EndTime != nil && r.Timestamp.After(*filter.EndTime) {
continue
}
if filter.Success != nil && r.Success != *filter.Success {
continue
}
filtered = append(filtered, r)
}

total := len(filtered)
start := offset
end := offset + limit
if start > total {
start = total
}
if end > total {
end = total
}
return filtered[start:end], total, nil
}

func TestAuditService_LogCreate(t *testing.T) {
store := NewMockAuditStore()
svc := NewAuditService(store)

ctx := context.Background()
reqInfo := RequestInfo{IPAddress: "127.0.0.1", UserAgent: "test-agent", RequestID: "req-123"}

err := svc.LogCreate(ctx, 42, "company", "1", map[string]interface{}{"name": "Test Co"}, reqInfo)
if err != nil {
t.Fatalf("LogCreate failed: %v", err)
}

if len(store.records) != 1 {
t.Fatalf("Expected 1 record, got %d", len(store.records))
}

rec := store.records[0]
if rec.UserID != 42 {
t.Fatalf("UserID mismatch: got %d, want 42", rec.UserID)
}
if rec.Action != AuditActionCreate {
t.Fatalf("Action mismatch: got %s, want CREATE", rec.Action)
}
if rec.ResourceType != "company" {
t.Fatalf("ResourceType mismatch: got %s, want company", rec.ResourceType)
}
if rec.ResourceID != "1" {
t.Fatalf("ResourceID mismatch: got %s, want 1", rec.ResourceID)
}
if rec.NewValues["name"] != "Test Co" {
t.Fatalf("NewValues mismatch: got %v", rec.NewValues)
}
if !rec.Success {
t.Fatal("Success should be true")
}
if rec.IPAddress != "127.0.0.1" {
t.Fatalf("IPAddress mismatch: got %s", rec.IPAddress)
}
}

func TestAuditService_LogUpdate(t *testing.T) {
store := NewMockAuditStore()
svc := NewAuditService(store)

ctx := context.Background()
reqInfo := RequestInfo{IPAddress: "127.0.0.1", UserAgent: "test-agent", RequestID: "req-123"}

err := svc.LogUpdate(ctx, 42, "company", "1", map[string]interface{}{"name": "Old"}, map[string]interface{}{"name": "New"}, reqInfo)
if err != nil {
t.Fatalf("LogUpdate failed: %v", err)
}

rec := store.records[0]
if rec.Action != AuditActionUpdate {
t.Fatalf("Action mismatch: got %s, want UPDATE", rec.Action)
}
if rec.OldValues["name"] != "Old" {
t.Fatalf("OldValues mismatch: got %v", rec.OldValues)
}
if rec.NewValues["name"] != "New" {
t.Fatalf("NewValues mismatch: got %v", rec.NewValues)
}
}

func TestAuditService_LogDelete(t *testing.T) {
store := NewMockAuditStore()
svc := NewAuditService(store)

ctx := context.Background()
reqInfo := RequestInfo{IPAddress: "127.0.0.1", UserAgent: "test-agent", RequestID: "req-123"}

err := svc.LogDelete(ctx, 42, "company", "1", map[string]interface{}{"name": "Deleted"}, reqInfo)
if err != nil {
t.Fatalf("LogDelete failed: %v", err)
}

rec := store.records[0]
if rec.Action != AuditActionDelete {
t.Fatalf("Action mismatch: got %s, want DELETE", rec.Action)
}
if rec.OldValues["name"] != "Deleted" {
t.Fatalf("OldValues mismatch: got %v", rec.OldValues)
}
if rec.NewValues != nil {
t.Fatalf("NewValues should be nil for delete, got %v", rec.NewValues)
}
}

func TestAuditService_LogAuth(t *testing.T) {
store := NewMockAuditStore()
svc := NewAuditService(store)

ctx := context.Background()
reqInfo := RequestInfo{IPAddress: "127.0.0.1", UserAgent: "test-agent", RequestID: "req-123"}

err := svc.LogAuth(ctx, 42, AuditActionLogin, true, "", reqInfo)
if err != nil {
t.Fatalf("LogAuth failed: %v", err)
}

rec := store.records[0]
if rec.Action != AuditActionLogin {
t.Fatalf("Action mismatch: got %s, want LOGIN", rec.Action)
}
if rec.ResourceType != "auth" {
t.Fatalf("ResourceType mismatch: got %s, want auth", rec.ResourceType)
}
if rec.Success != true {
t.Fatal("Success should be true for successful login")
}

err = svc.LogAuth(ctx, 42, AuditActionLogin, false, "invalid password", reqInfo)
if err != nil {
t.Fatalf("LogAuth failed: %v", err)
}

rec2 := store.records[1]
if rec2.Success != false {
t.Fatal("Success should be false for failed login")
}
if rec2.ErrorMessage != "invalid password" {
t.Fatalf("ErrorMessage mismatch: got %s", rec2.ErrorMessage)
}
}

func TestAuditService_ListWithFilter(t *testing.T) {
store := NewMockAuditStore()
svc := NewAuditService(store)

ctx := context.Background()
reqInfo := RequestInfo{IPAddress: "127.0.0.1", UserAgent: "test-agent", RequestID: "req-123"}

svc.LogCreate(ctx, 1, "company", "1", map[string]interface{}{"name": "Co1"}, reqInfo)
svc.LogUpdate(ctx, 1, "company", "1", map[string]interface{}{"name": "Co1"}, map[string]interface{}{"name": "Co1 Updated"}, reqInfo)
svc.LogCreate(ctx, 2, "estate", "1", map[string]interface{}{"name": "Est1"}, reqInfo)

userID := int64(1)
records, total, err := store.List(ctx, AuditFilter{UserID: &userID}, 10, 0)
if err != nil {
t.Fatalf("List failed: %v", err)
}
if total != 2 {
t.Fatalf("Expected total 2 for user 1, got %d", total)
}
if len(records) != 2 {
t.Fatalf("Expected 2 records for user 1, got %d", len(records))
}

action := AuditActionCreate
records, total, err = store.List(ctx, AuditFilter{Action: &action}, 10, 0)
if err != nil {
t.Fatalf("List failed: %v", err)
}
if total != 2 {
t.Fatalf("Expected total 2 for CREATE action, got %d", total)
}
}

func TestExtractRequestInfo(t *testing.T) {
req := httptest.NewRequest(http.MethodGet, "/api/test", nil)
req.Header.Set("X-Forwarded-For", "192.168.1.1, 10.0.0.1")
req.Header.Set("User-Agent", "test-agent")
req.Header.Set("X-Request-ID", "req-456")

info := ExtractRequestInfo(req)

if info.IPAddress != "192.168.1.1" {
t.Fatalf("IPAddress mismatch: got %s, want 192.168.1.1", info.IPAddress)
}
if info.UserAgent != "test-agent" {
t.Fatalf("UserAgent mismatch: got %s", info.UserAgent)
}
if info.RequestID != "req-456" {
t.Fatalf("RequestID mismatch: got %s, want req-456", info.RequestID)
}
}

func TestExtractRequestInfo_XRealIP(t *testing.T) {
req := httptest.NewRequest(http.MethodGet, "/api/test", nil)
req.Header.Set("X-Real-IP", "10.0.0.5")
req.Header.Set("User-Agent", "test-agent")

info := ExtractRequestInfo(req)

if info.IPAddress != "10.0.0.5" {
t.Fatalf("IPAddress mismatch: got %s, want 10.0.0.5", info.IPAddress)
}
}

func TestExtractRequestInfo_RemoteAddr(t *testing.T) {
req := httptest.NewRequest(http.MethodGet, "/api/test", nil)
req.RemoteAddr = "127.0.0.1:12345"

info := ExtractRequestInfo(req)

if info.IPAddress != "127.0.0.1:12345" {
t.Fatalf("IPAddress mismatch: got %s", info.IPAddress)
}
}

func TestAuditMiddleware(t *testing.T) {
store := NewMockAuditStore()
svc := NewAuditService(store)

middleware := AuditMiddleware(svc, func(r *http.Request) (int64, bool) {
return 42, true
})

handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(http.StatusOK)
w.Write([]byte("ok"))
}))

req := httptest.NewRequest(http.MethodPost, "/api/companies", nil)
req.Header.Set("X-Request-ID", "req-789")
rec := httptest.NewRecorder()

handler.ServeHTTP(rec, req)

if rec.Code != http.StatusOK {
t.Fatalf("Expected 200, got %d", rec.Code)
}

if len(store.records) != 1 {
t.Fatalf("Expected 1 audit record, got %d", len(store.records))
}

auditRec := store.records[0]
if auditRec.Action != AuditActionCreate {
t.Fatalf("Action mismatch: got %s, want CREATE", auditRec.Action)
}
if auditRec.ResourceType != "http" {
t.Fatalf("ResourceType mismatch: got %s, want http", auditRec.ResourceType)
}
if auditRec.ResourceID != "/api/companies" {
t.Fatalf("ResourceID mismatch: got %s", auditRec.ResourceID)
}
if auditRec.UserID != 42 {
t.Fatalf("UserID mismatch: got %d, want 42", auditRec.UserID)
}
if !auditRec.Success {
t.Fatal("Success should be true for 200 response")
}
}

func TestAuditMiddleware_ErrorResponse(t *testing.T) {
store := NewMockAuditStore()
svc := NewAuditService(store)

middleware := AuditMiddleware(svc, func(r *http.Request) (int64, bool) {
return 42, true
})

handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(http.StatusBadRequest)
w.Write([]byte("bad request"))
}))

req := httptest.NewRequest(http.MethodPost, "/api/companies", nil)
rec := httptest.NewRecorder()

handler.ServeHTTP(rec, req)

if rec.Code != http.StatusBadRequest {
t.Fatalf("Expected 400, got %d", rec.Code)
}

if len(store.records) != 1 {
t.Fatalf("Expected 1 audit record for error, got %d", len(store.records))
}

auditRec := store.records[0]
if auditRec.Success {
t.Fatal("Success should be false for 400 response")
}
}

func TestAuditRecord_TimestampDefaultsToUTC(t *testing.T) {
store := NewMockAuditStore()
svc := NewAuditService(store)

ctx := context.Background()
before := time.Now().UTC()

err := svc.LogCreate(ctx, 1, "test", "1", map[string]interface{}{}, RequestInfo{})
if err != nil {
t.Fatalf("LogCreate failed: %v", err)
}

after := time.Now().UTC()

rec := store.records[0]
if rec.Timestamp.Before(before) || rec.Timestamp.After(after) {
t.Fatalf("Timestamp not in expected range: got %v, expected between %v and %v", rec.Timestamp, before, after)
}
if rec.Timestamp.Location() != time.UTC {
t.Fatalf("Timestamp should be UTC, got %v", rec.Timestamp.Location())
}
}
