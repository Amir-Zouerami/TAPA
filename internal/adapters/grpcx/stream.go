package grpcx

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/dynamicpb"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

const (
	// maxStreamMessages and maxStreamBytes bound what one streaming call may collect.
	maxStreamMessages = 1000
	maxStreamBytes    = 16 << 20
)

// invokeStreaming runs a server-, client- or bidirectional-streaming method. All request messages
// are sent up front (a JSON array for client-streaming kinds), then responses are collected until
// the server ends the stream or a limit is hit. The result's ResponseJSON is a JSON array.
func (r *rpcCall) invokeStreaming(ctx context.Context) (domain.GRPCInvokeResult, error) {
	requests, err := r.decodeRequests()
	if err != nil {
		return domain.GRPCInvokeResult{}, err
	}

	// Cancelling on return releases the stream even when a limit stops collection early.
	streamCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	desc := &grpc.StreamDesc{
		ClientStreams: r.method.IsStreamingClient(),
		ServerStreams: r.method.IsStreamingServer(),
	}

	start := time.Now()
	stream, err := r.conn.NewStream(streamCtx, desc, r.path)
	if err != nil {
		return r.streamResult(nil, nil, nil, err, start), nil
	}

	go sendAll(stream, requests)

	messages, recvErr := r.collect(stream)
	header, _ := stream.Header()

	return r.streamResult(messages, header, stream.Trailer(), recvErr, start), nil
}

// decodeRequests turns the request body into the messages to send.
func (r *rpcCall) decodeRequests() ([]*dynamicpb.Message, error) {
	texts := []string{r.body}

	if r.method.IsStreamingClient() && strings.HasPrefix(r.body, "[") {
		var items []json.RawMessage
		if err := json.Unmarshal([]byte(r.body), &items); err != nil {
			return nil, fmt.Errorf("client-streaming request must be a JSON array of messages: %w", err)
		}

		texts = texts[:0]
		for _, item := range items {
			texts = append(texts, string(item))
		}
	}

	messages := make([]*dynamicpb.Message, 0, len(texts))
	for i, text := range texts {
		msg, err := r.decodeMessage(text)
		if err != nil {
			return nil, fmt.Errorf("message %d: %w", i+1, err)
		}

		messages = append(messages, msg)
	}

	return messages, nil
}

// sendAll writes every request and half-closes. A send failure surfaces through the receive side.
func sendAll(stream grpc.ClientStream, requests []*dynamicpb.Message) {
	for _, msg := range requests {
		if err := stream.SendMsg(msg); err != nil {
			return
		}
	}

	_ = stream.CloseSend()
}

var errStreamLimit = errors.New("response collection stopped at the message/size limit")

// collect receives responses until EOF, an error, or a limit. The returned error is nil on a
// clean end of stream.
func (r *rpcCall) collect(stream grpc.ClientStream) ([]string, error) {
	var (
		messages []string
		total    int
	)

	for {
		out := dynamicpb.NewMessage(r.method.Output())
		if err := stream.RecvMsg(out); err != nil {
			if errors.Is(err, io.EOF) {
				return messages, nil
			}

			return messages, err
		}

		text, err := r.encodeMessage(out, false)
		if err != nil {
			return messages, fmt.Errorf("render streamed message %d: %w", len(messages)+1, err)
		}

		messages = append(messages, text)
		total += len(text)

		if len(messages) >= maxStreamMessages || total >= maxStreamBytes {
			return messages, errStreamLimit
		}
	}
}

func (r *rpcCall) streamResult(
	messages []string,
	header, trailer metadata.MD,
	err error,
	start time.Time,
) domain.GRPCInvokeResult {
	result := domain.GRPCInvokeResult{
		StatusCode:      status.Code(err).String(),
		ResponseJSON:    joinJSONArray(messages),
		ResponseHeaders: flattenMD(header, trailer),
		DurationMs:      msSince(start),
	}

	switch {
	case err == nil:
	case errors.Is(err, errStreamLimit):
		result.StatusCode = "OK"
		result.Error = fmt.Sprintf("stopped after %d messages (limit reached)", len(messages))
	default:
		result.Error = r.describeStatus(status.Convert(err))
	}

	return result
}

// joinJSONArray renders already-encoded JSON values as one indented JSON array.
func joinJSONArray(items []string) string {
	if len(items) == 0 {
		return "[]"
	}

	raw := "[" + strings.Join(items, ",") + "]"

	var indented bytes.Buffer
	if err := json.Indent(&indented, []byte(raw), "", "  "); err != nil {
		return raw
	}

	return indented.String()
}
