// Package soap imports WSDL 1.1 documents into TAPA collections with ready-to-send SOAP 1.1/1.2 requests.
package soap

import (
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

const (
	soap11EnvNS  = "http://schemas.xmlsoap.org/soap/envelope/"
	soap12EnvNS  = "http://www.w3.org/2003/05/soap-envelope"
	soap12BindNS = "http://schemas.xmlsoap.org/wsdl/soap12/"
	soap11BindNS = "http://schemas.xmlsoap.org/wsdl/soap/"
)

type wsdlDefinitions struct {
	Name            string         `xml:"name,attr"`
	TargetNamespace string         `xml:"targetNamespace,attr"`
	Types           wsdlTypes      `xml:"types"`
	Messages        []wsdlMessage  `xml:"message"`
	PortTypes       []wsdlPortType `xml:"portType"`
	Bindings        []wsdlBinding  `xml:"binding"`
	Services        []wsdlService  `xml:"service"`
}

type wsdlTypes struct {
	Schemas []xsdSchema `xml:"schema"`
}

type xsdSchema struct {
	TargetNamespace    string                `xml:"targetNamespace,attr"`
	ElementFormDefault string                `xml:"elementFormDefault,attr"`
	Elements           []xsdElement          `xml:"element"`
	ComplexTypes       []xsdNamedComplexType `xml:"complexType"`
}

type xsdNamedComplexType struct {
	Name string `xml:"name,attr"`
	xsdComplexType
}

type xsdElement struct {
	Form        string          `xml:"form,attr"`
	Name        string          `xml:"name,attr"`
	Ref         string          `xml:"ref,attr"`
	Type        string          `xml:"type,attr"`
	ComplexType *xsdComplexType `xml:"complexType"`
}

type xsdComplexType struct {
	Sequence struct {
		Elements []xsdElement `xml:"element"`
	} `xml:"sequence"`
	All struct {
		Elements []xsdElement `xml:"element"`
	} `xml:"all"`
	Choice struct {
		Elements []xsdElement `xml:"element"`
	} `xml:"choice"`
}

type wsdlMessage struct {
	Name  string     `xml:"name,attr"`
	Parts []wsdlPart `xml:"part"`
}

type wsdlPart struct {
	Name    string `xml:"name,attr"`
	Element string `xml:"element,attr"`
	Type    string `xml:"type,attr"`
}

type wsdlPortType struct {
	Name       string            `xml:"name,attr"`
	Operations []wsdlPTOperation `xml:"operation"`
}

type wsdlPTOperation struct {
	Name          string `xml:"name,attr"`
	Documentation string `xml:"documentation"`
	Input         struct {
		Message string `xml:"message,attr"`
	} `xml:"input"`
}

type wsdlBinding struct {
	Name        string `xml:"name,attr"`
	Type        string `xml:"type,attr"`
	SOAPBinding struct {
		XMLName xml.Name
		Style   string `xml:"style,attr"`
	} `xml:"binding"`
	Operations []struct {
		Name      string `xml:"name,attr"`
		Operation struct {
			SOAPAction string `xml:"soapAction,attr"`
			Style      string `xml:"style,attr"`
		} `xml:"operation"`
	} `xml:"operation"`
}

type wsdlService struct {
	Name  string `xml:"name,attr"`
	Ports []struct {
		Name    string `xml:"name,attr"`
		Binding string `xml:"binding,attr"`
		Address struct {
			Location string `xml:"location,attr"`
		} `xml:"address"`
	} `xml:"port"`
}

func local(qname string) string {
	if i := strings.LastIndex(qname, ":"); i >= 0 {
		return qname[i+1:]
	}

	return qname
}

// ParseWSDL converts a WSDL 1.1 document into a collection of SOAP requests (one per bound operation)
// plus a suggested environment holding the service endpoint as {{baseUrl}}.
func ParseWSDL(raw []byte, sourceName string) (domain.Collection, []domain.Request, *domain.Environment, error) {
	var defs wsdlDefinitions
	if err := xml.Unmarshal(raw, &defs); err != nil {
		return domain.Collection{}, nil, nil, fmt.Errorf("invalid WSDL XML: %w", err)
	}
	if len(defs.Bindings) == 0 {
		return domain.Collection{}, nil, nil, fmt.Errorf("WSDL contains no SOAP bindings (only WSDL 1.1 is supported)")
	}

	title := resolveWSDLTitle(defs, sourceName)
	now := time.Now().UTC()
	colID := domain.NewID("col-")
	col := domain.Collection{ID: colID, Name: title, Description: "Imported from WSDL " + sourceName, UpdatedAt: now}

	idx := indexWSDLDefinitions(defs)
	reqs := buildWSDLRequests(defs, idx, colID, now)
	if len(reqs) == 0 {
		return domain.Collection{}, nil, nil, fmt.Errorf("WSDL contains no SOAP operations")
	}

	var env *domain.Environment
	if idx.baseURL != "" {
		env = &domain.Environment{
			ID:   domain.NewID("env-"),
			Name: title + " Endpoint",
			Variables: []domain.KeyValue{
				{ID: domain.NewID("v-"), Key: "baseUrl", Value: idx.baseURL, Enabled: true},
			},
			UpdatedAt: now,
		}
	}

	return col, reqs, env, nil
}

type wsdlIndex struct {
	messages   map[string]wsdlMessage
	elements   map[string]xsdElement
	elementNS  map[string]string
	namedTypes map[string]xsdComplexType
	qualified  map[string]bool
	portTypes  map[string]wsdlPortType
	endpoints  map[string]string
	baseURL    string
}

func resolveWSDLTitle(defs wsdlDefinitions, sourceName string) string {
	if defs.Name != "" {
		return defs.Name
	}
	if len(defs.Services) > 0 && defs.Services[0].Name != "" {
		return defs.Services[0].Name
	}
	if sourceName != "" {
		return sourceName
	}

	return "Imported WSDL"
}

func indexWSDLDefinitions(defs wsdlDefinitions) wsdlIndex {
	idx := wsdlIndex{
		messages:   make(map[string]wsdlMessage, len(defs.Messages)),
		elements:   make(map[string]xsdElement),
		elementNS:  make(map[string]string),
		namedTypes: make(map[string]xsdComplexType),
		qualified:  make(map[string]bool),
		portTypes:  make(map[string]wsdlPortType, len(defs.PortTypes)),
		endpoints:  make(map[string]string),
	}

	for _, m := range defs.Messages {
		idx.messages[m.Name] = m
	}
	for _, sch := range defs.Types.Schemas {
		for _, ct := range sch.ComplexTypes {
			idx.namedTypes[ct.Name] = ct.xsdComplexType
		}
		for _, e := range sch.Elements {
			idx.elements[e.Name] = e
			idx.elementNS[e.Name] = sch.TargetNamespace
			idx.qualified[e.Name] = sch.ElementFormDefault == "qualified"
		}
	}
	for _, pt := range defs.PortTypes {
		idx.portTypes[pt.Name] = pt
	}
	for _, svc := range defs.Services {
		for _, p := range svc.Ports {
			if _, seen := idx.endpoints[local(p.Binding)]; !seen {
				idx.endpoints[local(p.Binding)] = p.Address.Location
			}
			if idx.baseURL == "" && p.Address.Location != "" {
				idx.baseURL = p.Address.Location
			}
		}
	}

	return idx
}

func buildWSDLRequests(defs wsdlDefinitions, idx wsdlIndex, colID string, now time.Time) []domain.Request {
	var reqs []domain.Request
	for _, b := range defs.Bindings {
		soap12 := b.SOAPBinding.XMLName.Space == soap12BindNS
		// Skip HTTP GET/POST (and any other non-SOAP) bindings, which share the "binding" element name.
		if b.SOAPBinding.XMLName.Local != "binding" || (b.SOAPBinding.XMLName.Space != soap11BindNS && !soap12) {
			continue
		}

		pt := idx.portTypes[local(b.Type)]
		ptOps := make(map[string]wsdlPTOperation, len(pt.Operations))
		for _, o := range pt.Operations {
			ptOps[o.Name] = o
		}

		for _, op := range b.Operations {
			style := op.Operation.Style
			if style == "" {
				style = b.SOAPBinding.Style
			}
			ptOp := ptOps[op.Name]
			action := sanitizeHeaderValue(op.Operation.SOAPAction)
			body := buildOperationBody(op.Name, style, idx.messages[local(ptOp.Input.Message)], idx.elements, idx.elementNS, idx.qualified, idx.namedTypes, defs.TargetNamespace)

			envNS, headers := buildSOAPHeaders(soap12, action)
			target := "{{baseUrl}}"
			if loc := idx.endpoints[b.Name]; loc != "" && loc != idx.baseURL {
				target = loc
			}

			envelope := fmt.Sprintf("<?xml version=\"1.0\" encoding=\"utf-8\"?>\n<soap:Envelope xmlns:soap=\"%s\">\n  <soap:Body>\n%s\n  </soap:Body>\n</soap:Envelope>", envNS, body)
			reqs = append(reqs, domain.Request{
				ID:              domain.NewID("req-"),
				CollectionID:    colID,
				Name:            op.Name,
				Description:     ptOp.Documentation,
				Method:          domain.MethodPOST,
				URL:             target,
				Headers:         headers,
				Auth:            domain.AuthConfig{Type: domain.AuthInherit},
				BodyFormat:      domain.BodyXML,
				Body:            envelope,
				TimeoutMs:       30000,
				FollowRedirects: true,
				MaxRedirects:    10,
				VerifySSL:       true,
				AutoEncodeURL:   true,
				Position:        len(reqs),
				UpdatedAt:       now,
			})
		}
	}

	return reqs
}

func buildSOAPHeaders(soap12 bool, action string) (string, []domain.KeyValue) {
	if soap12 {
		ct := "application/soap+xml; charset=utf-8"
		if action != "" {
			ct += `; action="` + action + `"`
		}
		return soap12EnvNS, []domain.KeyValue{
			{ID: domain.NewID("hd-"), Key: "Content-Type", Value: ct, Enabled: true},
		}
	}

	return soap11EnvNS, []domain.KeyValue{
		{ID: domain.NewID("hd-"), Key: "SOAPAction", Value: `"` + action + `"`, Enabled: true},
		{ID: domain.NewID("hd-"), Key: "Content-Type", Value: "text/xml; charset=utf-8", Enabled: true},
	}
}

func esc(s string) string {
	var b strings.Builder
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

// sanitizeHeaderValue drops characters that could break out of a header value or its quotes.
func sanitizeHeaderValue(s string) string {
	return strings.NewReplacer("\r", "", "\n", "", `"`, "").Replace(s)
}

func buildOperationBody(op, style string, msg wsdlMessage, elements map[string]xsdElement, elementNS map[string]string, qualified map[string]bool, namedTypes map[string]xsdComplexType, targetNS string) string {
	var b strings.Builder
	if strings.EqualFold(style, "rpc") {
		fmt.Fprintf(&b, "    <tns:%s xmlns:tns=\"%s\">\n", esc(op), esc(targetNS))
		for _, p := range msg.Parts {
			fmt.Fprintf(&b, "      <%s>?</%s>\n", esc(p.Name), esc(p.Name))
		}

		fmt.Fprintf(&b, "    </tns:%s>", esc(op))
		return b.String()
	}

	// document/literal: each part references a schema element.
	for i, p := range msg.Parts {
		if i > 0 {
			b.WriteString("\n")
		}

		name := local(p.Element)
		el, ok := elements[name]
		if !ok {
			fmt.Fprintf(&b, "    <tns:%s xmlns:tns=\"%s\"/>", esc(firstNonEmpty(name, op)), esc(targetNS))
			continue
		}

		ns := firstNonEmpty(elementNS[name], targetNS)
		var kids []xsdElement
		ct := el.ComplexType
		if ct == nil && el.Type != "" {
			if named, ok := namedTypes[local(el.Type)]; ok {
				ct = &named
			}
		}

		if ct != nil {
			// Choice branches are all listed; the user deletes the ones they do not need.
			kids = append(append(append(kids, ct.Sequence.Elements...), ct.All.Elements...), ct.Choice.Elements...)
		}

		if len(kids) == 0 {
			fmt.Fprintf(&b, "    <tns:%s xmlns:tns=\"%s\"/>", esc(name), esc(ns))
			continue
		}

		fmt.Fprintf(&b, "    <tns:%s xmlns:tns=\"%s\">\n", esc(name), esc(ns))
		for _, k := range kids {
			// An element reference ("ref") has no name of its own; use the referenced element's name.
			childName := firstNonEmpty(k.Name, local(k.Ref))
			if childName == "" {
				continue
			}

			prefix := ""
			if qualified[name] || k.Form == "qualified" || k.Ref != "" {
				prefix = "tns:"
			}

			fmt.Fprintf(&b, "      <%s%s>?</%s%s>\n", prefix, esc(childName), prefix, esc(childName))
		}

		fmt.Fprintf(&b, "    </tns:%s>", esc(name))
	}

	return b.String()
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}

	return ""
}

// FetchWSDL downloads a WSDL document (e.g. https://host/service?wsdl) and parses it.
func FetchWSDL(ctx context.Context, wsdlURL string) (domain.Collection, []domain.Request, *domain.Environment, error) {
	u, err := url.Parse(strings.TrimSpace(wsdlURL))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return domain.Collection{}, nil, nil, fmt.Errorf("WSDL URL must be a valid http:// or https:// URL")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return domain.Collection{}, nil, nil, err
	}

	resp, err := (&http.Client{Timeout: 15 * time.Second}).Do(req)
	if err != nil {
		return domain.Collection{}, nil, nil, err
	}

	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return domain.Collection{}, nil, nil, fmt.Errorf("fetch WSDL returned HTTP %d", resp.StatusCode)
	}

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 10<<20))
	if err != nil {
		return domain.Collection{}, nil, nil, err
	}

	return ParseWSDL(raw, wsdlURL)
}
