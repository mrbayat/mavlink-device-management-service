package redis

import (
	"testing"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain/refreshtoken"
)

func TestReplayCacheKeyMatchesDomainPrefix(t *testing.T) {
	jti := uuid.MustParse("0193b000-0000-7000-8000-000000000011")
	got := refreshtoken.ReplayCacheKey(jti)
	want := refreshtoken.RefreshReplayCachePrefix + jti.String()
	if got != want {
		t.Fatalf("key = %q want %q", got, want)
	}
	if got[:len(refreshtoken.RefreshReplayCachePrefix)] != "auth:refresh_token:replay:" {
		t.Fatalf("prefix = %q", got)
	}
}
