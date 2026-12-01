package junit_test

import (
	"encoding/xml"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/junit"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

func TestRender_OneCasePerAssertion(t *testing.T) {
	run := domain.CollectionRunReport{
		CollectionName: "Billing & <Core>",
		DurationMs:     250,
		Items: []domain.CollectionRunItem{
			{
				Method: domain.MethodPOST, RequestName: "Create invoice", DurationMs: 100,
				Assertions: []domain.AssertionResult{
					{Name: "status is 201", Passed: true},
					{Name: "total matches", Passed: false, Error: "expected 1 to deeply equal 2", Expected: "2", Actual: "1", Diff: "- Expected\n+ Received\n- 2\n+ 1"},
				},
			},
			{Method: domain.MethodGET, RequestName: "List", DurationMs: 50},
			{Method: domain.MethodGET, RequestName: "Broken", Error: "dial tcp: lookup nope: no such host", Iteration: 2},
		},
	}

	raw, err := junit.Render(run)
	require.NoError(t, err)

	var parsed struct {
		Name     string `xml:"name,attr"`
		Tests    int    `xml:"tests,attr"`
		Failures int    `xml:"failures,attr"`
		Errors   int    `xml:"errors,attr"`
		Suites   []struct {
			Name  string `xml:"name,attr"`
			Cases []struct {
				Name    string `xml:"name,attr"`
				Failure *struct {
					Message string `xml:"message,attr"`
					Text    string `xml:",chardata"`
				} `xml:"failure"`
				Error *struct {
					Message string `xml:"message,attr"`
				} `xml:"error"`
			} `xml:"testcase"`
		} `xml:"testsuite"`
	}

	require.NoError(t, xml.Unmarshal(raw, &parsed), string(raw))
	assert.Equal(t, "Billing & <Core>", parsed.Name, "special characters are escaped and restored")
	assert.Equal(t, 4, parsed.Tests)
	assert.Equal(t, 1, parsed.Failures)
	assert.Equal(t, 1, parsed.Errors)
	require.Len(t, parsed.Suites, 3)

	assert.Equal(t, "POST Create invoice", parsed.Suites[0].Name)
	require.Len(t, parsed.Suites[0].Cases, 2)
	assert.Nil(t, parsed.Suites[0].Cases[0].Failure)

	failed := parsed.Suites[0].Cases[1]
	require.NotNil(t, failed.Failure)
	assert.Equal(t, "expected 1 to deeply equal 2", failed.Failure.Message)
	assert.Contains(t, failed.Failure.Text, "Expected: 2")
	assert.Contains(t, failed.Failure.Text, "+ 1")

	assert.Equal(t, "request completed", parsed.Suites[1].Cases[0].Name, "a request without tests still shows up")

	assert.Equal(t, "#2 GET Broken", parsed.Suites[2].Name)
	require.NotNil(t, parsed.Suites[2].Cases[0].Error)
	assert.Contains(t, parsed.Suites[2].Cases[0].Error.Message, "no such host")
}
