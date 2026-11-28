package realtime

import "testing"

func FuzzFrameParsers(f *testing.F) {
	f.Add(`["msg",{"a":1}]`, "/chat", "data: hi\n\nevent: x\ndata: y\n\n")
	f.Add(`12["ack"]`, "", "retry: 5\r\nid: 7\r\n\r\n")
	f.Add(`/chat,["m"]`, "/chat", ":comment\n")

	f.Fuzz(func(_ *testing.T, body, ns, sse string) {
		_, _, _, _ = parseSocketIOEvent(body, ns)

		var p sseParser
		for _, line := range []string{sse, "", sse} {
			_, _ = p.feed(line)
		}

		_, _ = socketIOEndpoint(body)
	})
}
