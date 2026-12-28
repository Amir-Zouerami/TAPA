package services

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/httpx"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/scripting"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/sqlite"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

type stubRealtime struct{}

func (stubRealtime) ConnectWebSocketWithOptions(context.Context, string, map[string]string, domain.StreamConnectOptions) (domain.StreamSession, error) {
	return domain.StreamSession{ID: "ws-1", Connected: true}, nil
}
func (stubRealtime) SendWebSocket(context.Context, string, string) (domain.StreamSession, error) {
	return domain.StreamSession{ID: "ws-1", Connected: true}, nil
}
func (stubRealtime) ConnectSSEWithOptions(context.Context, string, map[string]string, domain.StreamConnectOptions) (domain.StreamSession, error) {
	return domain.StreamSession{ID: "sse-1", Connected: true}, nil
}
func (stubRealtime) ConnectSocketIOWithOptions(context.Context, string, string, string, map[string]string, domain.StreamConnectOptions) (domain.StreamSession, error) {
	return domain.StreamSession{ID: "sio-1", Connected: true}, nil
}
func (stubRealtime) EmitSocketIO(context.Context, string, string, string) (domain.StreamSession, error) {
	return domain.StreamSession{ID: "sio-1", Connected: true}, nil
}
func (stubRealtime) ConnectMQTTWithOptions(context.Context, string, string, string, string, domain.StreamConnectOptions) (domain.StreamSession, error) {
	return domain.StreamSession{ID: "mqtt-1", Connected: true}, nil
}
func (stubRealtime) SubscribeMQTT(context.Context, string, string, int) (domain.StreamSession, error) {
	return domain.StreamSession{ID: "mqtt-1", Connected: true}, nil
}
func (stubRealtime) PublishMQTT(context.Context, string, string, string, int, bool) (domain.StreamSession, error) {
	return domain.StreamSession{ID: "mqtt-1", Connected: true}, nil
}
func (stubRealtime) GetSession(id string) (domain.StreamSession, error) {
	return domain.StreamSession{ID: id}, nil
}
func (stubRealtime) GetSessionSince(id string, _ int) (domain.StreamSession, error) {
	return domain.StreamSession{ID: id}, nil
}
func (stubRealtime) Disconnect(id string) (domain.StreamSession, error) {
	return domain.StreamSession{ID: id, Connected: false}, nil
}
func (stubRealtime) CloseAll() {}

type stubGRPC struct{}

func (stubGRPC) DiscoverServices(context.Context, string, string, bool, bool) ([]domain.GRPCMethodInfo, error) {
	return []domain.GRPCMethodInfo{{Service: "S", Method: "M"}}, nil
}
func (stubGRPC) InvokeUnary(context.Context, domain.GRPCInvokeRequest) (domain.GRPCInvokeResult, error) {
	return domain.GRPCInvokeResult{StatusCode: "OK"}, nil
}

type stubSchematica struct{}

func (stubSchematica) CheckHealth(context.Context, string, string) (bool, error) { return true, nil }
func (stubSchematica) ListProjects(context.Context, string, string) ([]domain.SchematicaProject, error) {
	return []domain.SchematicaProject{{ID: "p1", Name: "Proj 1"}}, nil
}
func (stubSchematica) PullProjectContract(context.Context, string, string, string) (domain.Collection, []domain.Folder, []domain.Request, *domain.Environment, error) {
	col := domain.Collection{ID: "sc-col", Name: "Schematica API", SchematicaProjectID: "p1"}
	folders := []domain.Folder{{ID: "sc-f1", CollectionID: "sc-col", Name: "V1"}}
	reqs := []domain.Request{{
		ID: "sc-r1", CollectionID: "sc-col", FolderID: "sc-f1", Name: "List", Method: domain.MethodGET,
		URL: "{{baseUrl}}/v1/items", SchematicaEndpointID: "ep-1",
	}}
	env := &domain.Environment{ID: "sc-env", Name: "Schematica Env", Variables: []domain.KeyValue{{Key: "baseUrl", Value: "https://api.example.com", Enabled: true}}}
	return col, folders, reqs, env, nil
}
func (stubSchematica) PushExampleFeedback(context.Context, string, string, string, string, domain.RequestExample) error {
	return nil
}
func (stubSchematica) ListNotes(context.Context, string, string, string, string) ([]domain.SchematicaNote, error) {
	return []domain.SchematicaNote{{ID: "n1", Author: "dev", Body: "hi"}}, nil
}
func (stubSchematica) PostNote(_ context.Context, _, _, _, _, body string) (domain.SchematicaNote, error) {
	return domain.SchematicaNote{ID: "n2", Author: "dev", Body: body}, nil
}
func (stubSchematica) DiffRequests(local, remote []domain.Request) []domain.ContractDiffEntry {
	return []domain.ContractDiffEntry{{Kind: "same", Method: "GET", Path: "/v1/items"}}
}

type stubBYOB struct {
	bundle domain.SyncBundle
}

func (s *stubBYOB) Push(_ context.Context, _, _ string, b domain.SyncBundle) error {
	s.bundle = b
	return nil
}
func (s *stubBYOB) Pull(context.Context, string, string) (domain.SyncBundle, error) {
	return s.bundle, nil
}
func (s *stubBYOB) Encrypt(b domain.SyncBundle, _ string) (domain.SyncBundle, error) { return b, nil }
func (s *stubBYOB) Decrypt(b domain.SyncBundle, _ string) (domain.SyncBundle, error) { return b, nil }
func (s *stubBYOB) ComputeConflicts(_ []domain.Collection, _ []domain.Request, _ []domain.Environment, _ domain.SyncBundle) []domain.SyncConflict {
	return []domain.SyncConflict{{EntityType: "collection", EntityID: "c1", Name: "C1"}}
}

type stubStorageProbe struct{}

func (stubStorageProbe) TestPostgres(context.Context, string) error { return nil }
func (stubStorageProbe) DataDir() (string, error)                   { return os.TempDir(), nil }

func TestCoverageBoost2_StreamsSyncAndSchematica(t *testing.T) {
	ctx := context.Background()
	store, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "svc-cov2.sqlite"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = store.Close() })

	byob := &stubBYOB{}
	ad := testAdapters()
	ad.Realtime = stubRealtime{}
	ad.GRPC = stubGRPC{}
	ad.Schematica = stubSchematica{}
	ad.BYOB = byob
	ad.Storage = stubStorageProbe{}

	exec := httpx.NewExecutor()
	svc := NewSuite(store, store, store, memSecrets{}, exec, scripting.NewGojaRunner().WithExecutor(exec), ad)
	t.Cleanup(func() { Shutdown(ctx, svc) })

	// Streams & gRPC
	_, err = svc.DiscoverGRPCServices(ctx, "localhost:50051", "", false, false)
	require.NoError(t, err)
	_, err = svc.InvokeGRPCUnary(ctx, domain.GRPCInvokeRequest{ServiceMethod: "S/M"})
	require.NoError(t, err)
	_, err = svc.ConnectWebSocket(ctx, "ws://localhost", nil, false)
	require.NoError(t, err)
	_, err = svc.SendWebSocket(ctx, "ws-1", "hi")
	require.NoError(t, err)
	_, err = svc.ConnectSSE(ctx, "http://localhost", nil, false)
	require.NoError(t, err)
	_, err = svc.ConnectSocketIO(ctx, "http://localhost", "/", "", nil, false)
	require.NoError(t, err)
	_, err = svc.EmitSocketIO(ctx, "sio-1", "ev", "data")
	require.NoError(t, err)
	_, err = svc.GetStreamSession("ws-1")
	require.NoError(t, err)
	_, err = svc.GetStreamSessionSince("ws-1", 0)
	require.NoError(t, err)
	_, err = svc.DisconnectStream("ws-1")
	require.NoError(t, err)
	_, err = svc.ConnectMQTT(ctx, "mqtt://localhost", "cid", "u", "p", false)
	require.NoError(t, err)
	_, err = svc.SubscribeMQTT(ctx, "mqtt-1", "topic", 0)
	require.NoError(t, err)
	_, err = svc.PublishMQTT(ctx, "mqtt-1", "topic", "payload", 0, false)
	require.NoError(t, err)

	// Schematica full lifecycle (save, list projects, pull twice to hit align/reuse, diff, push example, notes, delete)
	inst, err := svc.SaveSchematicaInstance(ctx, domain.SchematicaInstance{
		ID: "inst-1", Name: "Local Sch", BaseURL: "https://sch.example.com", AuthType: "bearer",
	}, "sch-tok")
	require.NoError(t, err)
	assert.True(t, inst.Healthy)
	assert.Empty(t, inst.HealthError)
	projs, err := svc.ListSchematicaProjects(ctx, inst.ID)
	require.NoError(t, err)
	assert.Len(t, projs, 1)

	col, err := svc.PullSchematicaProject(ctx, inst.ID, "p1")
	require.NoError(t, err)
	// Pull again to exercise alignWithExisting / reuseEnvironment / reuseFolders / reuseRequests.
	_, err = svc.PullSchematicaProject(ctx, inst.ID, "p1")
	require.NoError(t, err)

	_, err = svc.PreviewSchematicaDiff(ctx, inst.ID, "p1", col.ID)
	require.NoError(t, err)

	snap, err := svc.GetWorkspaceSnapshot(ctx)
	require.NoError(t, err)
	var scReq domain.Request
	for _, r := range snap.Requests {
		if r.CollectionID == col.ID {
			scReq = r
			break
		}
	}
	require.NotEmpty(t, scReq.ID)
	ex, err := svc.SaveExample(ctx, domain.RequestExample{ID: "sc-ex", RequestID: scReq.ID, Name: "200", StatusCode: 200, Body: "{}"})
	require.NoError(t, err)
	require.NoError(t, svc.PushSchematicaExample(ctx, col.ID, scReq.ID, ex.ID))
	_, err = svc.ListSchematicaNotes(ctx, col.ID, scReq.ID)
	require.NoError(t, err)
	_, err = svc.PostSchematicaNote(ctx, col.ID, scReq.ID, "looks good")
	require.NoError(t, err)
	require.NoError(t, svc.DeleteSchematicaInstance(ctx, inst.ID))

	// BYOB Sync full lifecycle
	cfg, err := svc.GetSettings(ctx)
	require.NoError(t, err)
	cfg.BYOBSyncURL = "https://sync.example.com"
	_, err = svc.SaveSettings(ctx, cfg)
	require.NoError(t, err)
	require.NoError(t, svc.SetBYOBToken(ctx, "byob-tok"))
	require.NoError(t, svc.SetBYOBPassphrase(ctx, "pass-123"))
	require.NoError(t, svc.PushBYOBSync(ctx))
	_, err = svc.PreviewBYOBConflicts(ctx)
	require.NoError(t, err)
	require.NoError(t, svc.ResolveBYOBConflict(ctx, "collection", col.ID, "local"))
	require.NoError(t, svc.ResolveBYOBConflict(ctx, "collection", col.ID, "remote"))
	_, err = svc.PullBYOBSync(ctx)
	require.NoError(t, err)
	require.NoError(t, svc.SetBYOBPassphrase(ctx, ""))

	// Storage probe, Bruno import, launch args & workspace cookies
	require.NoError(t, svc.TestPostgresConnection(ctx, "postgres://example"))
	_, err = svc.ImportBrunoFile("meta {\n  name: Ping\n  type: http\n  seq: 1\n}\nget {\n  url: https://example.com\n}\n", "ping.bru")
	require.NoError(t, err)
	_, err = svc.ImportCapturedTraffic(ctx, nil, col.ID)
	require.NoError(t, err)

	SetPendingLaunchArgs(svc, []string{"tapa://request/req-1"})
	act, err := svc.ConsumePendingLaunchAction(ctx)
	require.NoError(t, err)
	assert.Equal(t, "deeplink", act.Kind)

	SetPendingLaunchArgs(svc, []string{"/tmp/demo.tapa"})
	act, err = svc.ConsumePendingLaunchAction(ctx)
	require.NoError(t, err)
	assert.Equal(t, "archive", act.Kind)
	assert.True(t, svc.takeLaunchArchive("/tmp/demo.tapa"))
	assert.False(t, svc.takeLaunchArchive("/tmp/demo.tapa"))
}

// refusingSchematica is a Schematica that is up but does not accept the token.
type refusingSchematica struct{ stubSchematica }

func (refusingSchematica) CheckHealth(context.Context, string, string) (bool, error) {
	return false, errors.New("Schematica at sch.example.com did not accept the token: it may be wrong, expired or revoked")
}

func TestSaveSchematicaInstance_SaysWhyItIsNotHealthy(t *testing.T) {
	ctx := context.Background()
	store, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "svc-health.sqlite"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = store.Close() })

	ad := testAdapters()
	ad.Schematica = refusingSchematica{}

	exec := httpx.NewExecutor()
	svc := NewSuite(store, store, store, memSecrets{}, exec, scripting.NewGojaRunner().WithExecutor(exec), ad)
	t.Cleanup(func() { Shutdown(ctx, svc) })

	inst, err := svc.SaveSchematicaInstance(ctx, domain.SchematicaInstance{Name: "Local", BaseURL: "https://sch.example.com", AuthType: "token"}, "wrong")
	require.NoError(t, err)
	assert.False(t, inst.Healthy)
	assert.Contains(t, inst.HealthError, "did not accept the token")

	listed, err := store.ListSchematicaInstances(ctx)
	require.NoError(t, err)
	require.Len(t, listed, 1)
	assert.Equal(t, inst.HealthError, listed[0].HealthError)
}
