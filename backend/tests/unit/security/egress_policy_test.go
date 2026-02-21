package security

import (
	"testing"

	"loomidbx/backend/internal/pkg/config"
	pkgsecurity "loomidbx/backend/internal/pkg/security"
)

// TestEgressPolicy_DefaultDenyAndExplicitToggle
// 对应 T047：校验默认策略拒绝外网出站，显式开关开启后允许。
func TestEgressPolicy_DefaultDenyAndExplicitToggle(t *testing.T) {
	defaultPolicy := pkgsecurity.NewEgressPolicy(config.SecurityConfig{
		AllowExternalEgress: false,
	})
	if defaultPolicy.AllowExternal() {
		t.Fatalf("expected default policy to deny external egress")
	}
	if !defaultPolicy.CanDial("localhost:8080") {
		t.Fatalf("expected localhost dial to be allowed in zero-egress mode")
	}
	if !defaultPolicy.CanDial("192.168.1.2:443") {
		t.Fatalf("expected private network dial to be allowed in zero-egress mode")
	}
	if defaultPolicy.CanDial("example.com:443") {
		t.Fatalf("expected external dial to be denied in zero-egress mode")
	}

	enabledPolicy := pkgsecurity.NewEgressPolicy(config.SecurityConfig{
		AllowExternalEgress: true,
	})
	if !enabledPolicy.AllowExternal() {
		t.Fatalf("expected explicit toggle to enable external egress")
	}
	if !enabledPolicy.CanDial("example.com:443") {
		t.Fatalf("expected external dial to be allowed when explicit toggle is on")
	}
}
