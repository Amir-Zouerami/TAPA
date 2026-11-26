package soap

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const sampleWSDL = `<?xml version="1.0"?>
<definitions name="Calc" targetNamespace="http://example.com/calc"
  xmlns="http://schemas.xmlsoap.org/wsdl/" xmlns:soap="http://schemas.xmlsoap.org/wsdl/soap/"
  xmlns:xsd="http://www.w3.org/2001/XMLSchema" xmlns:tns="http://example.com/calc">
  <types><xsd:schema targetNamespace="http://example.com/calc">
    <xsd:element name="Add"><xsd:complexType><xsd:sequence>
      <xsd:element name="a" type="xsd:int"/><xsd:element name="b" type="xsd:int"/>
    </xsd:sequence></xsd:complexType></xsd:element>
  </xsd:schema></types>
  <message name="AddIn"><part name="parameters" element="tns:Add"/></message>
  <portType name="CalcPT"><operation name="Add"><documentation>Adds</documentation><input message="tns:AddIn"/></operation></portType>
  <binding name="CalcBinding" type="tns:CalcPT">
    <soap:binding style="document" transport="http://schemas.xmlsoap.org/soap/http"/>
    <operation name="Add"><soap:operation soapAction="http://example.com/Add"/></operation>
  </binding>
  <service name="CalcService"><port name="p" binding="tns:CalcBinding"><soap:address location="http://localhost:8080/calc"/></port></service>
</definitions>`

func TestParseWSDL_Soap11Document(t *testing.T) {
	col, reqs, env, err := ParseWSDL([]byte(sampleWSDL), "calc.wsdl")
	require.NoError(t, err)
	assert.Equal(t, "Calc", col.Name)
	require.Len(t, reqs, 1)
	r := reqs[0]
	assert.Equal(t, "Add", r.Name)
	assert.Equal(t, "{{baseUrl}}", r.URL)
	assert.Contains(t, r.Body, "<a>?</a>")
	assert.Contains(t, r.Body, "http://schemas.xmlsoap.org/soap/envelope/")
	var action string
	for _, h := range r.Headers {
		if h.Key == "SOAPAction" {
			action = h.Value
		}
	}
	assert.Equal(t, `"http://example.com/Add"`, action)
	require.NotNil(t, env)
	assert.Equal(t, "http://localhost:8080/calc", env.Variables[0].Value)
}

func TestParseWSDL_RejectsNonWSDL(t *testing.T) {
	_, _, _, err := ParseWSDL([]byte(`<foo/>`), "x")
	assert.Error(t, err)
}

func TestParseWSDL_SkipsHTTPBindingsAndEscapes(t *testing.T) {
	httpOnly := `<definitions xmlns="http://schemas.xmlsoap.org/wsdl/" xmlns:http="http://schemas.xmlsoap.org/wsdl/http/" targetNamespace="urn:x">
	  <binding name="B" type="PT"><http:binding verb="GET"/><operation name="Op"/></binding></definitions>`
	_, _, _, err := ParseWSDL([]byte(httpOnly), "x")
	assert.Error(t, err)

	assert.Equal(t, "a&lt;b&amp;c", esc("a<b&c"))
	assert.Equal(t, "abc", sanitizeHeaderValue("a\r\n\"bc"))
}

func TestParseWSDL_NamedTypeAndChoice(t *testing.T) {
	w := `<definitions name="N" targetNamespace="urn:n" xmlns="http://schemas.xmlsoap.org/wsdl/" xmlns:soap="http://schemas.xmlsoap.org/wsdl/soap/" xmlns:xsd="http://www.w3.org/2001/XMLSchema" xmlns:tns="urn:n">
	 <types><xsd:schema targetNamespace="urn:n">
	  <xsd:complexType name="Req"><xsd:choice><xsd:element name="id" type="xsd:int"/><xsd:element name="name" type="xsd:string"/></xsd:choice></xsd:complexType>
	  <xsd:element name="Get" type="tns:Req"/></xsd:schema></types>
	 <message name="In"><part name="p" element="tns:Get"/></message>
	 <portType name="PT"><operation name="Get"><input message="tns:In"/></operation></portType>
	 <binding name="B" type="tns:PT"><soap:binding style="document"/><operation name="Get"><soap:operation soapAction="a"/></operation></binding>
	 <service name="S"><port name="p" binding="tns:B"><soap:address location="http://h/s"/></port></service></definitions>`
	_, reqs, _, err := ParseWSDL([]byte(w), "n")
	require.NoError(t, err)
	assert.Contains(t, reqs[0].Body, "<id>?</id>")
	assert.Contains(t, reqs[0].Body, "<name>?</name>")
}

func TestParseWSDL_ElementRefNeverProducesEmptyTag(t *testing.T) {
	w := `<definitions name="R" targetNamespace="urn:r" xmlns="http://schemas.xmlsoap.org/wsdl/" xmlns:soap="http://schemas.xmlsoap.org/wsdl/soap/" xmlns:xsd="http://www.w3.org/2001/XMLSchema" xmlns:tns="urn:r">
	 <types><xsd:schema targetNamespace="urn:r">
	  <xsd:element name="Req"><xsd:complexType><xsd:sequence><xsd:element ref="tns:Other"/><xsd:element/></xsd:sequence></xsd:complexType></xsd:element></xsd:schema></types>
	 <message name="In"><part name="p" element="tns:Req"/></message>
	 <portType name="PT"><operation name="Do"><input message="tns:In"/></operation></portType>
	 <binding name="B" type="tns:PT"><soap:binding style="document"/><operation name="Do"><soap:operation soapAction="a"/></operation></binding>
	 <service name="S"><port name="p" binding="tns:B"><soap:address location="http://h/s"/></port></service></definitions>`
	_, reqs, _, err := ParseWSDL([]byte(w), "r")
	require.NoError(t, err)
	assert.Contains(t, reqs[0].Body, "<tns:Other>?</tns:Other>")
	assert.NotContains(t, reqs[0].Body, "<>")
	assert.NotContains(t, reqs[0].Body, "</>")
}
