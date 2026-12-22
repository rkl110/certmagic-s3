package s3

import (
	"context"
	"errors"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"testing"

	"go.uber.org/zap"
)

func TestS3_validateConfig(t *testing.T) {
	tests := []struct {
		name         string
		s3           S3
		wantErr      bool
		wantEndpoint string
	}{
		{name: "valid", s3: S3{Bucket: "b"}},
		{name: "missing bucket", s3: S3{}, wantErr: true},
		{name: "access key only", s3: S3{Bucket: "b", AccessKey: "a"}, wantErr: true},
		{name: "secret key only", s3: S3{Bucket: "b", SecretKey: "s"}, wantErr: true},
		{name: "both keys", s3: S3{Bucket: "b", AccessKey: "a", SecretKey: "s"}},
		{name: "host becomes endpoint", s3: S3{Bucket: "b", Host: "minio.example.com"}, wantEndpoint: "https://minio.example.com"},
		{
			// The Caddyfile adapter emits both fields.
			name:         "host with endpoint",
			s3:           S3{Bucket: "b", Host: "minio.example.com", Endpoint: "https://minio.example.com"},
			wantEndpoint: "https://minio.example.com",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.s3.Logger = zap.NewNop()
			if err := tt.s3.validateConfig(); (err != nil) != tt.wantErr {
				t.Fatalf("validateConfig() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.s3.Endpoint != tt.wantEndpoint {
				t.Errorf("Endpoint = %q, want %q", tt.s3.Endpoint, tt.wantEndpoint)
			}
		})
	}
}

func TestS3_StatErrors(t *testing.T) {
	for status, wantNotExist := range map[int]bool{
		http.StatusNotFound:  true,
		http.StatusForbidden: false,
	} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(status)
			}))
			defer srv.Close()

			s := &S3{
				Logger: zap.NewNop(), Bucket: "b", Region: "us-east-1", Endpoint: srv.URL,
				UsePathStyle: true, AccessKey: "a", SecretKey: "s",
			}
			client, err := s.buildS3Client()
			if err != nil {
				t.Fatal(err)
			}
			s.Client = client

			_, err = s.Stat(context.Background(), "missing")
			if err == nil {
				t.Fatal("Stat() should fail")
			}
			if got := errors.Is(err, fs.ErrNotExist); got != wantNotExist {
				t.Errorf("Stat() error = %v, is ErrNotExist = %v, want %v", err, got, wantNotExist)
			}
		})
	}
}
