package soap

import "testing"

func FuzzParseWSDL(f *testing.F) {
	f.Add(sampleWSDL)
	f.Add(`<definitions><binding name="b"><binding xmlns="http://schemas.xmlsoap.org/wsdl/soap/"/><operation name="x"/></binding></definitions>`)
	f.Add(`<`)

	f.Fuzz(func(_ *testing.T, raw string) { _, _, _, _ = ParseWSDL([]byte(raw), "fuzz") })
}
