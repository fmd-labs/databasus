package s3

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIsCloudflareR2Endpoint(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		endpoint string
		want     bool
	}{
		{"accepts the account endpoint", "https://abc123.r2.cloudflarestorage.com", true},
		{"accepts a jurisdiction endpoint", "https://abc123.eu.r2.cloudflarestorage.com", true},
		{"accepts a virtual-hosted bucket", "https://bucket.abc123.r2.cloudflarestorage.com", true},
		{"accepts an upper-case host", "https://ABC123.R2.CloudflareStorage.com", true},
		{"rejects plain HTTP", "http://abc123.r2.cloudflarestorage.com", false},
		{"rejects a look-alike host", "https://r2.cloudflarestorage.com.example.com", false},
		{"rejects a host without the R2 label", "https://abc123.cloudflarestorage.com", false},
		{"rejects AWS", "https://s3.eu-central-1.amazonaws.com", false},
		{"rejects MinIO", "https://minio.internal:9000", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			endpoint, err := url.Parse(tc.endpoint)
			assert.NoError(t, err)
			assert.Equal(t, tc.want, isCloudflareR2Endpoint(endpoint))
		})
	}
	assert.False(t, isCloudflareR2Endpoint(nil))
}
