package platform

import (
"context"
"database/sql"
"encoding/json"
"errors"
"fmt"
"net/http"
"time"
)

var (
ErrAuditNotFound = errors.New("audit: record not found")
)

type AuditAction string

const (
AuditActionCreate  AuditAction = "CREATE"
AuditActionUpdate  AuditAction = "UPDATE"
AuditActionDelete  AuditAction = "DELETE"
AuditActionLogin   AuditAction = "LOGIN"
AuditActionLogout  AuditAction = "LOGOUT"
AuditActionView    AuditAction = "VIEW"
AuditActionExport  AuditAction = "EXPORT"
AuditActionImport  AuditAction = "IMPORT"
AuditActionApprove AuditAction = "APPROVE"
AuditActionReject  AuditAction = "REJECT"
)

type AuditRecord struct {
ID           int64
Timestamp    time.Time
UserID       int64
Action       AuditAction
ResourceType string
ResourceID   string
OldValues    map[string]interface{}
NewValues    map[string]interface{}
IPAddress    string
UserAgent    string
RequestID    string
Success      bool
ErrorMessage string
}

type AuditStore interface {
Save(ctx context.Context, record *AuditRecord) error
GetByID(ctx context.Context, id int64) (*AuditRecord, error)
List(ctx context.Context, filter AuditFilter, limit, offset int) ([]*AuditRecord, int, error)
}

type AuditFilter struct {
UserID       *int64
Action       *AuditAction
ResourceType string
ResourceID   string
StartTime    *time.Time
EndTime      *time.Time
Success      *bool
}

type AuditService struct {
store AuditStore
}

func NewAuditService(store AuditStore) *AuditService {
return &AuditService{store: store}
}

func (s *AuditService) Log(ctx context.Context, record *AuditRecord) error {
if record.Timestamp.IsZero() {
record.Timestamp = time.Now().UTC()
}
return s.store.Save(ctx, record)
}

func (s *AuditService) LogCreate(ctx context.Context, userID int64, resourceType, resourceID string, newValues map[string]interface{}, reqInfo RequestInfo) error {
return s.Log(ctx, &AuditRecord{
UserID:       userID,
Action:       AuditActionCreate,
ResourceType: resourceType,
ResourceID:   resourceID,
NewValues:    newValues,
IPAddress:    reqInfo.IPAddress,
UserAgent:    reqInfo.UserAgent,
RequestID:    reqInfo.RequestID,
Success:      true,
})
}

func (s *AuditService) LogUpdate(ctx context.Context, userID int64, resourceType, resourceID string, oldValues, newValues map[string]interface{}, reqInfo RequestInfo) error {
return s.Log(ctx, &AuditRecord{
UserID:       userID,
Action:       AuditActionUpdate,
ResourceType: resourceType,
ResourceID:   resourceID,
OldValues:    oldValues,
NewValues:    newValues,
IPAddress:    reqInfo.IPAddress,
UserAgent:    reqInfo.UserAgent,
RequestID:    reqInfo.RequestID,
Success:      true,
})
}

func (s *AuditService) LogDelete(ctx context.Context, userID int64, resourceType, resourceID string, oldValues map[string]interface{}, reqInfo RequestInfo) error {
return s.Log(ctx, &AuditRecord{
UserID:       userID,
Action:       AuditActionDelete,
ResourceType: resourceType,
ResourceID:   resourceID,
OldValues:    oldValues,
IPAddress:    reqInfo.IPAddress,
UserAgent:    reqInfo.UserAgent,
RequestID:    reqInfo.RequestID,
Success:      true,
})
}

func (s *AuditService) LogAuth(ctx context.Context, userID int64, action AuditAction, success bool, errMsg string, reqInfo RequestInfo) error {
return s.Log(ctx, &AuditRecord{
UserID:       userID,
Action:       action,
ResourceType: "auth",
ResourceID:   fmt.Sprintf("%d", userID),
IPAddress:    reqInfo.IPAddress,
UserAgent:    reqInfo.UserAgent,
RequestID:    reqInfo.RequestID,
Success:      success,
ErrorMessage: errMsg,
})
}

type RequestInfo struct {
IPAddress string
UserAgent string
RequestID string
}

func ExtractRequestInfo(r *http.Request) RequestInfo {
return RequestInfo{
IPAddress: getClientIP(r),
UserAgent: r.UserAgent(),
RequestID: getRequestID(r),
}
}

func getClientIP(r *http.Request) string {
if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
for i, c := range xff {
if c == ',' {
return xff[:i]
}
}
return xff
}
if xri := r.Header.Get("X-Real-IP"); xri != "" {
return xri
}
return r.RemoteAddr
}

func getRequestID(r *http.Request) string {
if rid := r.Context().Value("request_id"); rid != nil {
if s, ok := rid.(string); ok {
return s
}
}
if rid := r.Header.Get("X-Request-ID"); rid != "" {
return rid
}
return ""
}

type SQLAuditStore struct {
db *sql.DB
}

func NewSQLAuditStore(db *sql.DB) *SQLAuditStore {
return &SQLAuditStore{db: db}
}

func (s *SQLAuditStore) Save(ctx context.Context, record *AuditRecord) error {
oldVals, _ := json.Marshal(record.OldValues)
newVals, _ := json.Marshal(record.NewValues)

query := `
INSERT INTO audit_logs (timestamp, user_id, action, resource_type, resource_id, old_values, new_values, ip_address, user_agent, request_id, success, error_message)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
RETURNING id
`
return s.db.QueryRowContext(ctx, query,
record.Timestamp,
record.UserID,
record.Action,
record.ResourceType,
record.ResourceID,
oldVals,
newVals,
record.IPAddress,
record.UserAgent,
record.RequestID,
record.Success,
record.ErrorMessage,
).Scan(&record.ID)
}

func (s *SQLAuditStore) GetByID(ctx context.Context, id int64) (*AuditRecord, error) {
query := `
SELECT id, timestamp, user_id, action, resource_type, resource_id, old_values, new_values, ip_address, user_agent, request_id, success, error_message
FROM audit_logs
WHERE id = $1
`
row := s.db.QueryRowContext(ctx, query, id)
return scanAuditRecord(row)
}

func (s *SQLAuditStore) List(ctx context.Context, filter AuditFilter, limit, offset int) ([]*AuditRecord, int, error) {
whereClause, args := buildAuditFilter(filter)

countQuery := "SELECT COUNT(*) FROM audit_logs" + whereClause
var total int
if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
return nil, 0, err
}

query := fmt.Sprintf(`
SELECT id, timestamp, user_id, action, resource_type, resource_id, old_values, new_values, ip_address, user_agent, request_id, success, error_message
FROM audit_logs
%s
ORDER BY timestamp DESC
LIMIT $%d OFFSET $%d
`, whereClause, len(args)+1, len(args)+2)

args = append(args, limit, offset)
rows, err := s.db.QueryContext(ctx, query, args...)
if err != nil {
return nil, 0, err
}
defer rows.Close()

var records []*AuditRecord
for rows.Next() {
rec, err := scanAuditRecord(rows)
if err != nil {
return nil, 0, err
}
records = append(records, rec)
}
return records, total, rows.Err()
}

func buildAuditFilter(filter AuditFilter) (string, []interface{}) {
var conditions []string
var args []interface{}
argNum := 1

if filter.UserID != nil {
conditions = append(conditions, fmt.Sprintf("user_id = $%d", argNum))
args = append(args, *filter.UserID)
argNum++
}
if filter.Action != nil {
conditions = append(conditions, fmt.Sprintf("action = $%d", argNum))
args = append(args, *filter.Action)
argNum++
}
if filter.ResourceType != "" {
conditions = append(conditions, fmt.Sprintf("resource_type = $%d", argNum))
args = append(args, filter.ResourceType)
argNum++
}
if filter.ResourceID != "" {
conditions = append(conditions, fmt.Sprintf("resource_id = $%d", argNum))
args = append(args, filter.ResourceID)
argNum++
}
if filter.StartTime != nil {
conditions = append(conditions, fmt.Sprintf("timestamp >= $%d", argNum))
args = append(args, *filter.StartTime)
argNum++
}
if filter.EndTime != nil {
conditions = append(conditions, fmt.Sprintf("timestamp <= $%d", argNum))
args = append(args, *filter.EndTime)
argNum++
}
if filter.Success != nil {
conditions = append(conditions, fmt.Sprintf("success = $%d", argNum))
args = append(args, *filter.Success)
argNum++
}

whereClause := ""
if len(conditions) > 0 {
whereClause = " WHERE " + joinConditions(conditions)
}
return whereClause, args
}

func joinConditions(conditions []string) string {
result := ""
for i, c := range conditions {
if i > 0 {
result += " AND "
}
result += c
}
return result
}

func scanAuditRecord(scanner interface {
Scan(dest ...interface{}) error
}) (*AuditRecord, error) {
var rec AuditRecord
var oldVals, newVals []byte
err := scanner.Scan(
&rec.ID,
&rec.Timestamp,
&rec.UserID,
&rec.Action,
&rec.ResourceType,
&rec.ResourceID,
&oldVals,
&newVals,
&rec.IPAddress,
&rec.UserAgent,
&rec.RequestID,
&rec.Success,
&rec.ErrorMessage,
)
if err != nil {
return nil, err
}
if len(oldVals) > 0 {
json.Unmarshal(oldVals, &rec.OldValues)
}
if len(newVals) > 0 {
json.Unmarshal(newVals, &rec.NewValues)
}
return &rec, nil
}

func AuditMiddleware(audit *AuditService, getUserID func(*http.Request) (int64, bool)) func(http.Handler) http.Handler {
return func(next http.Handler) http.Handler {
return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
rw := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

next.ServeHTTP(rw, r)

if r.Method != "GET" && r.Method != "HEAD" && r.Method != "OPTIONS" || rw.statusCode >= 400 {
userID, ok := getUserID(r)
if !ok {
userID = 0
}

reqInfo := ExtractRequestInfo(r)
action := AuditActionView
switch r.Method {
case "POST":
action = AuditActionCreate
case "PUT", "PATCH":
action = AuditActionUpdate
case "DELETE":
action = AuditActionDelete
}

_ = audit.Log(r.Context(), &AuditRecord{
UserID:       userID,
Action:       action,
ResourceType: "http",
ResourceID:   r.URL.Path,
IPAddress:    reqInfo.IPAddress,
UserAgent:    reqInfo.UserAgent,
RequestID:    reqInfo.RequestID,
Success:      rw.statusCode < 400,
ErrorMessage: fmt.Sprintf("status=%d", rw.statusCode),
})
}
})
}
}

type responseWriter struct {
http.ResponseWriter
statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
rw.statusCode = code
rw.ResponseWriter.WriteHeader(code)
}
