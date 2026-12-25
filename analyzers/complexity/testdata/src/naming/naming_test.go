package naming_test

import "testing"

func TestFailedInsertLeavesTreeUnchanged(t *testing.T) {}

func BenchmarkMultiFileUploadDownload(b *testing.B) {}

func TestChatMaintainsInternalMessageStateForToolCalls(t *testing.T) {} // want `function name "TestChatMaintainsInternalMessageStateForToolCalls" is 49 characters \(max 45\)`

func BenchmarkMultiFileUploadDownloadWithVeryLongName(b *testing.B) {} // want `function name "BenchmarkMultiFileUploadDownloadWithVeryLongName" is 48 characters \(max 45\)`
