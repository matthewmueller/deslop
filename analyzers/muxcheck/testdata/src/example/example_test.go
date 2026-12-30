package example_test

import (
	"net/http"
	"testing"
)

func TestServeMuxAllowedInTests(t *testing.T) {
	_ = http.NewServeMux()
}
