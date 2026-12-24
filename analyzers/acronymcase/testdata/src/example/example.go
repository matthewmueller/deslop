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

func writeMCPConfig() {} // want `rename "writeMCPConfig" to "writeMcpConfig"`
func writeMcpConfig() {}

func (u *User) ServeHTTP(w http.ResponseWriter, r *http.Request) {}
func (u *User) MarshalJSON() ([]byte, error)                     { return nil, nil }

// GetID implements ExternalInterface.
func (u *User) GetID() string { return u.Id }

const (
	HTTP_OK = 200
	Paid    = true
	Valid   = true
)
