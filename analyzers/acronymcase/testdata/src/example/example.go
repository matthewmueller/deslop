package example

import "net/http"

type User struct {
	UserID  string   // want `rename "UserID" to "UserId"`
	BaseURL string   // want `rename "BaseURL" to "BaseUrl"`
	UserIDs []string // want `rename "UserIDs" to "UserIds"`
	Id      string
	Url     string
	SQLite  string
	CLI     string
	FS      string
	DB      string
}

type MCPServer struct{} // want `rename "MCPServer" to "McpServer"`
type McpServer struct{}
type SSEStream struct{} // want `rename "SSEStream" to "SseStream"`
type OAuth struct{}
type XPos struct{}

func parseYAML() {} // want `rename "parseYAML" to "parseYaml"`
func writeMCPConfig() {} // want `rename "writeMCPConfig" to "writeMcpConfig"`
func writeMcpConfig() {}
func IsA() bool          { return true }
func ATest()             {}

func (u *User) ServeHTTP(w http.ResponseWriter, r *http.Request) {}
func (u *User) MarshalJSON() ([]byte, error)                     { return nil, nil }

// GetID implements ExternalInterface.
func (u *User) GetID() string { return u.Id }

const (
	HTTP_OK = 200
	Paid    = true
	Valid   = true
)
