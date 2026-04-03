package server

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestLoggingInterceptor_Success(t *testing.T) {
	core, logs := observer.New(zap.InfoLevel)
	logger := zap.New(core)

	interceptor := loggingInterceptor(logger)

	handler := func(_ context.Context, _ any) (any, error) {
		return "ok", nil
	}

	info := &grpc.UnaryServerInfo{FullMethod: "/test.Service/Method"}
	resp, err := interceptor(context.Background(), nil, info, handler)

	require.NoError(t, err)
	assert.Equal(t, "ok", resp)
	assert.Equal(t, 1, logs.Len())
	assert.Equal(t, "grpc request", logs.All()[0].Message)
	assert.Equal(t, "OK", logs.All()[0].ContextMap()["code"])
}

func TestLoggingInterceptor_Error(t *testing.T) {
	core, logs := observer.New(zap.WarnLevel)
	logger := zap.New(core)

	interceptor := loggingInterceptor(logger)

	handler := func(_ context.Context, _ any) (any, error) {
		return nil, status.Errorf(codes.Internal, "boom")
	}

	info := &grpc.UnaryServerInfo{FullMethod: "/test.Service/Method"}
	_, err := interceptor(context.Background(), nil, info, handler)

	require.Error(t, err)
	require.Equal(t, 1, logs.Len())
	// Internal errors should be logged at Error level with the error itself
	assert.Equal(t, zap.ErrorLevel, logs.All()[0].Level)
	assert.Contains(t, logs.All()[0].ContextMap()["error"], "boom")
}

func TestRecoveryInterceptor_NoPanic(t *testing.T) {
	core, _ := observer.New(zap.InfoLevel)
	logger := zap.New(core)

	interceptor := recoveryInterceptor(logger)

	handler := func(_ context.Context, _ any) (any, error) {
		return "ok", nil
	}

	info := &grpc.UnaryServerInfo{FullMethod: "/test.Service/Method"}
	resp, err := interceptor(context.Background(), nil, info, handler)

	require.NoError(t, err)
	assert.Equal(t, "ok", resp)
}

func TestRecoveryInterceptor_CatchesPanic(t *testing.T) {
	core, logs := observer.New(zap.ErrorLevel)
	logger := zap.New(core)

	interceptor := recoveryInterceptor(logger)

	handler := func(_ context.Context, _ any) (any, error) {
		panic("test panic")
	}

	info := &grpc.UnaryServerInfo{FullMethod: "/test.Service/Method"}
	resp, err := interceptor(context.Background(), nil, info, handler)

	assert.Nil(t, resp)
	require.Error(t, err)

	st, ok := status.FromError(err)
	require.True(t, ok)
	assert.Equal(t, codes.Internal, st.Code())

	assert.Equal(t, 1, logs.Len())
	assert.Equal(t, "panic recovered", logs.All()[0].Message)
}
