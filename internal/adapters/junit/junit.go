// Package junit renders a collection run as JUnit XML, the format CI systems read to show test
// results. Every assertion is a test case, so a pipeline shows which check failed and why.
package junit

import (
	"encoding/xml"
	"fmt"
	"strings"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

type report struct {
	XMLName  xml.Name `xml:"testsuites"`
	Name     string   `xml:"name,attr"`
	Tests    int      `xml:"tests,attr"`
	Failures int      `xml:"failures,attr"`
	Errors   int      `xml:"errors,attr"`
	Time     string   `xml:"time,attr"`
	Suites   []suite  `xml:"testsuite"`
}

type suite struct {
	Name     string     `xml:"name,attr"`
	Tests    int        `xml:"tests,attr"`
	Failures int        `xml:"failures,attr"`
	Errors   int        `xml:"errors,attr"`
	Time     string     `xml:"time,attr"`
	Cases    []testCase `xml:"testcase"`
}

type testCase struct {
	ClassName string   `xml:"classname,attr"`
	Name      string   `xml:"name,attr"`
	Time      string   `xml:"time,attr"`
	Failure   *problem `xml:"failure,omitempty"`
	Error     *problem `xml:"error,omitempty"`
}

type problem struct {
	Message string `xml:"message,attr"`
	Type    string `xml:"type,attr,omitempty"`
	Text    string `xml:",chardata"`
}

// Render returns the JUnit XML for the run: one test suite per request, one test case per
// assertion. A request that failed to send is a single errored case; a request without
// assertions is a single passing case, so it still appears in the report.
func Render(run domain.CollectionRunReport) ([]byte, error) {
	out := report{Name: run.CollectionName, Time: seconds(run.DurationMs)}

	for _, item := range run.Items {
		s := suite{Name: itemName(item), Time: seconds(item.DurationMs)}

		switch {
		case item.Error != "":
			s.Cases = append(s.Cases, testCase{
				ClassName: s.Name,
				Name:      "request",
				Time:      seconds(item.DurationMs),
				Error:     &problem{Message: item.Error, Type: "RequestError", Text: item.Error},
			})
			s.Errors++

		case len(item.Assertions) == 0:
			s.Cases = append(s.Cases, testCase{ClassName: s.Name, Name: "request completed", Time: seconds(item.DurationMs)})

		default:
			share := item.DurationMs / float64(len(item.Assertions))

			for _, a := range item.Assertions {
				tc := testCase{ClassName: s.Name, Name: a.Name, Time: seconds(share)}

				if !a.Passed {
					tc.Failure = &problem{Message: firstLine(a.Error), Type: "AssertionError", Text: failureText(a)}
					s.Failures++
				}

				s.Cases = append(s.Cases, tc)
			}
		}

		s.Tests = len(s.Cases)
		out.Tests += s.Tests
		out.Failures += s.Failures
		out.Errors += s.Errors
		out.Suites = append(out.Suites, s)
	}

	body, err := xml.MarshalIndent(out, "", "  ")
	if err != nil {
		return nil, err
	}

	return append([]byte(xml.Header), body...), nil
}

func itemName(item domain.CollectionRunItem) string {
	name := fmt.Sprintf("%s %s", item.Method, item.RequestName)
	if item.Iteration > 0 {
		name = fmt.Sprintf("#%d %s", item.Iteration, name)
	}

	return name
}

func seconds(ms float64) string { return fmt.Sprintf("%.4f", ms/1000) }

func firstLine(text string) string {
	line, _, _ := strings.Cut(text, "\n")

	return line
}

// failureText is the long form CI shows when the failure is expanded: the message, then the
// expected and received values and the diff when the assertion compared two values.
func failureText(a domain.AssertionResult) string {
	var b strings.Builder

	b.WriteString(a.Error)

	if a.Expected != "" || a.Actual != "" {
		fmt.Fprintf(&b, "\n\nExpected: %s\nReceived: %s", a.Expected, a.Actual)
	}

	if a.Diff != "" {
		b.WriteString("\n\n")
		b.WriteString(a.Diff)
	}

	return b.String()
}
