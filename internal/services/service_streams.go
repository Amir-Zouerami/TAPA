package services

import (
	"context"
	"strings"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

func (s *core) streamProxyOptions(ctx context.Context, insecureTLS bool) domain.StreamConnectOptions {
	opts := domain.StreamConnectOptions{InsecureTLS: insecureTLS}
	cfg, err := s.cfg(ctx).GetSettings(ctx)
	if err != nil {
		return opts
	}

	switch cfg.EffectiveProxyMode() {
	case domain.ProxyNone:
		opts.ProxyOff = true
	case domain.ProxyCustom:
		if strings.TrimSpace(cfg.ProxyURL) != "" {
			opts.ProxyURL = cfg.ProxyURL
			opts.ProxyBypass = cfg.ProxyBypass
		}
	}

	return opts
}

func (s *StreamService) DiscoverGRPCServices(ctx context.Context, target, protoContent string, useTLS, insecureTLS bool) ([]domain.GRPCMethodInfo, error) {
	return s.grpc.DiscoverServices(ctx, target, protoContent, useTLS, insecureTLS)
}

func (s *StreamService) InvokeGRPCUnary(ctx context.Context, req domain.GRPCInvokeRequest) (domain.GRPCInvokeResult, error) {
	opts := s.streamProxyOptions(ctx, req.InsecureTLS)
	req.ProxyOff = opts.ProxyOff
	req.ProxyURL = opts.ProxyURL
	req.ProxyBypass = opts.ProxyBypass

	return s.grpc.InvokeUnary(ctx, req)
}

// ConnectWebSocket opens a WS/WSS session. insecureTLS skips certificate verification (self-signed dev servers).
func (s *StreamService) ConnectWebSocket(ctx context.Context, url string, headers map[string]string, insecureTLS bool) (domain.StreamSession, error) {
	return s.realtime.ConnectWebSocketWithOptions(ctx, url, headers, s.streamProxyOptions(ctx, insecureTLS))
}

func (s *StreamService) SendWebSocket(ctx context.Context, sessionID string, payload string) (domain.StreamSession, error) {
	return s.realtime.SendWebSocket(ctx, sessionID, payload)
}

// ConnectSSE subscribes to an event stream. insecureTLS skips certificate verification.
func (s *StreamService) ConnectSSE(ctx context.Context, url string, headers map[string]string, insecureTLS bool) (domain.StreamSession, error) {
	return s.realtime.ConnectSSEWithOptions(ctx, url, headers, s.streamProxyOptions(ctx, insecureTLS))
}

// ConnectSocketIO opens a Socket.IO v4 session; authJSON is an optional JSON connect payload.
func (s *StreamService) ConnectSocketIO(ctx context.Context, url, namespace, authJSON string, headers map[string]string, insecureTLS bool) (domain.StreamSession, error) {
	return s.realtime.ConnectSocketIOWithOptions(ctx, url, namespace, authJSON, headers, s.streamProxyOptions(ctx, insecureTLS))
}

// EmitSocketIO emits a named event with an optional JSON or plain-text argument.
func (s *StreamService) EmitSocketIO(ctx context.Context, sessionID, event, payload string) (domain.StreamSession, error) {
	return s.realtime.EmitSocketIO(ctx, sessionID, event, payload)
}

func (s *StreamService) GetStreamSession(sessionID string) (domain.StreamSession, error) {
	return s.realtime.GetSession(sessionID)
}

// GetStreamSessionSince returns the session with only the events logged after the first
// sinceCount events, for incremental polling.
func (s *StreamService) GetStreamSessionSince(sessionID string, sinceCount int) (domain.StreamSession, error) {
	return s.realtime.GetSessionSince(sessionID, sinceCount)
}

func (s *StreamService) DisconnectStream(sessionID string) (domain.StreamSession, error) {
	return s.realtime.Disconnect(sessionID)
}

func (s *StreamService) StartMockServer(ctx context.Context, port int) (domain.MockServerStatus, error) {
	reqs, err := s.ws(ctx).ListRequests(ctx)
	if err != nil {
		return domain.MockServerStatus{}, err
	}

	examples, err := s.ws(ctx).ListExamples(ctx, "")
	if err != nil {
		return domain.MockServerStatus{}, err
	}

	return s.mockSrv.Start(port, reqs, examples)
}

func (s *StreamService) StopMockServer(ctx context.Context) (domain.MockServerStatus, error) {
	if err := s.mockSrv.Stop(ctx); err != nil {
		return s.mockSrv.Status(), err
	}

	return s.mockSrv.Status(), nil
}

func (s *StreamService) GetMockServerStatus() domain.MockServerStatus {
	return s.mockSrv.Status()
}

func (s *StreamService) StartCaptureProxy(port int) (domain.CaptureProxyStatus, error) {
	return s.proxy.Start(port)
}

func (s *StreamService) StopCaptureProxy(ctx context.Context) (domain.CaptureProxyStatus, error) {
	err := s.proxy.Stop(ctx)
	return s.proxy.Status(), err
}

func (s *StreamService) GetCaptureProxyStatus() domain.CaptureProxyStatus {
	return s.proxy.Status()
}

func (s *StreamService) ClearCaptureProxy() domain.CaptureProxyStatus {
	return s.proxy.Clear()
}

// ImportCapturedTraffic converts selected proxy entries into saved Requests in collectionID.
func (s *StreamService) ImportCapturedTraffic(ctx context.Context, entryIDs []string, collectionID string) (int, error) {
	if collectionID == "" {
		cols, err := s.ws(ctx).ListCollections(ctx)
		if err != nil {
			return 0, err
		}

		if len(cols) > 0 {
			collectionID = cols[0].ID
		} else {
			collectionID = "col-starter"
		}
	}

	reqs := s.proxy.SnapshotRequests(entryIDs, collectionID)
	count := 0
	for _, r := range reqs {
		if _, err := s.ws(ctx).SaveRequest(ctx, r); err != nil {
			return count, err
		}

		count++
	}

	return count, nil
}

func (s *StreamService) ListWorkspaceCookies() []domain.WorkspaceCookie {
	if jar := s.cookieStore(); jar != nil {
		return jar.ListCookies()
	}

	return make([]domain.WorkspaceCookie, 0)
}

func (s *StreamService) DeleteWorkspaceCookie(dom, path, name string) {
	if jar := s.cookieStore(); jar != nil {
		jar.DeleteCookie(dom, path, name)
	}
}

func (s *StreamService) ClearWorkspaceCookies() {
	if jar := s.cookieStore(); jar != nil {
		jar.Clear()
	}
}

// ConnectMQTT connects to an MQTT 5 broker. insecureTLS skips certificate verification for mqtts/wss brokers.
func (s *StreamService) ConnectMQTT(ctx context.Context, brokerURL, clientID, username, password string, insecureTLS bool) (domain.StreamSession, error) {
	return s.realtime.ConnectMQTTWithOptions(ctx, brokerURL, clientID, username, password, s.streamProxyOptions(ctx, insecureTLS))
}

func (s *StreamService) SubscribeMQTT(ctx context.Context, sessionID, topic string, qos int) (domain.StreamSession, error) {
	return s.realtime.SubscribeMQTT(ctx, sessionID, topic, qos)
}

func (s *StreamService) PublishMQTT(ctx context.Context, sessionID, topic, payload string, qos int, retain bool) (domain.StreamSession, error) {
	return s.realtime.PublishMQTT(ctx, sessionID, topic, payload, qos, retain)
}
