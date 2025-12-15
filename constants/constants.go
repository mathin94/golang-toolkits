package constants

// HTTP Headers
const (
	HeaderContentType   = "Content-Type"
	HeaderAuthorization = "Authorization"
	HeaderUserAgent     = "User-Agent"
	HeaderAccept        = "Accept"
	HeaderCacheControl  = "Cache-Control"
	HeaderXRequestID    = "X-Request-ID"
	HeaderXForwardedFor = "X-Forwarded-For"
	HeaderXRealIP       = "X-Real-IP"
)

// Content Types
const (
	ContentTypeJSON       = "application/json"
	ContentTypeXML        = "application/xml"
	ContentTypeForm       = "application/x-www-form-urlencoded"
	ContentTypeMultipart  = "multipart/form-data"
	ContentTypeHTML       = "text/html"
	ContentTypePlainText  = "text/plain"
	ContentTypeOctetStream = "application/octet-stream"
)

// Time Formats
const (
	TimeFormatRFC3339     = "2006-01-02T15:04:05Z07:00"
	TimeFormatDate        = "2006-01-02"
	TimeFormatDateTime    = "2006-01-02 15:04:05"
	TimeFormatDateTimeUS  = "01/02/2006 3:04:05 PM"
	TimeFormatDateTimeEU  = "02/01/2006 15:04:05"
	TimeFormatTime        = "15:04:05"
	TimeFormatTime12Hour  = "3:04:05 PM"
)

// Common Status Messages
const (
	StatusSuccess = "success"
	StatusError   = "error"
	StatusPending = "pending"
	StatusActive  = "active"
	StatusInactive = "inactive"
)

// Pagination Defaults
const (
	DefaultPage    = 1
	DefaultPerPage = 20
	MaxPerPage     = 100
)

// Environment Variables
const (
	EnvProduction  = "production"
	EnvStaging     = "staging"
	EnvDevelopment = "development"
	EnvTest        = "test"
)

// Common Regex Patterns
const (
	RegexEmail       = `^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`
	RegexURL         = `^https?://[^\s/$.?#].[^\s]*$`
	RegexUUID        = `^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`
	RegexAlpha       = `^[a-zA-Z]+$`
	RegexAlphanumeric = `^[a-zA-Z0-9]+$`
	RegexNumeric     = `^[0-9]+$`
)

// Database
const (
	DBDriverMySQL    = "mysql"
	DBDriverPostgres = "postgres"
	DBDriverSQLite   = "sqlite3"
)

// Cache Keys Prefixes
const (
	CacheKeyUser    = "user:"
	CacheKeySession = "session:"
	CacheKeyToken   = "token:"
	CacheKeyConfig  = "config:"
)

// Common Error Messages
const (
	ErrMsgInvalidInput      = "Invalid input provided"
	ErrMsgUnauthorized      = "Unauthorized access"
	ErrMsgForbidden         = "Access forbidden"
	ErrMsgNotFound          = "Resource not found"
	ErrMsgInternalServer    = "Internal server error"
	ErrMsgServiceUnavailable = "Service temporarily unavailable"
	ErrMsgValidation        = "Validation failed"
	ErrMsgDuplicateEntry    = "Duplicate entry"
)

// HTTP Methods
const (
	MethodGET     = "GET"
	MethodPOST    = "POST"
	MethodPUT     = "PUT"
	MethodPATCH   = "PATCH"
	MethodDELETE  = "DELETE"
	MethodOPTIONS = "OPTIONS"
	MethodHEAD    = "HEAD"
)

// File Sizes
const (
	KB = 1024
	MB = 1024 * KB
	GB = 1024 * MB
)

// Common Timeouts (in seconds)
const (
	TimeoutShort  = 5
	TimeoutMedium = 30
	TimeoutLong   = 60
)
