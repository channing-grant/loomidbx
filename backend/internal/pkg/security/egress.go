package security

import (
	"net"
	"net/url"
	"strings"

	"loomidbx/backend/internal/pkg/config"
)

// EgressPolicy 判断对目标主机是否允许出站连接。
type EgressPolicy struct {
	allowExternal bool
}

// NewEgressPolicy 根据安全配置构建出站策略。
//
// 输入：
//   - cfg: 为运行时配置中的安全配置。
//
// 输出：
//   - EgressPolicy: 出站策略对象。
func NewEgressPolicy(cfg config.SecurityConfig) EgressPolicy {
	return EgressPolicy{
		allowExternal: cfg.AllowExternalEgress,
	}
}

// AllowExternal 返回是否显式允许外网出站。
//
// 输入：无。
//
// 输出：
//   - bool: 允许外网出站时为 true。
func (p EgressPolicy) AllowExternal() bool {
	return p.allowExternal
}

// CanDial 判断当前策略下是否允许连接目标。
//
// 输入：
//   - target: 为 host[:port] 或 URL 目标。
//
// 输出：
//   - bool: 允许连接目标时为 true。
func (p EgressPolicy) CanDial(target string) bool {
	host := normalizeHost(target)
	if host == "" {
		return false
	}

	// 本机与 RFC1918 私网在零出网模式下仍允许访问。
	if isLocalHost(host) || isPrivateIP(host) {
		return true
	}
	return p.allowExternal
}

// normalizeHost 规范化目标主机名。
//
// 输入：
//   - target: 为 host[:port] 或 URL 目标。
//
// 输出：
//   - string: 规范化后的主机名。
func normalizeHost(target string) string {
	if strings.Contains(target, "://") {
		if parsed, err := url.Parse(target); err == nil {
			return parsed.Hostname()
		}
	}
	if host, _, err := net.SplitHostPort(target); err == nil {
		return host
	}
	return target
}

// isLocalHost 判断是否为本机。
//
// 输入：
//   - host: 为主机名。
//
// 输出：
//   - bool: 是否为本机。
func isLocalHost(host string) bool {
	switch strings.ToLower(host) {
	case "localhost", "127.0.0.1", "::1":
		return true
	default:
		return false
	}
}

// isPrivateIP 判断是否为私有 IP。
//
// 输入：
//   - host: 为主机名。
//
// 输出：
//   - bool: 是否为私有 IP。
func isPrivateIP(host string) bool {
	ip := net.ParseIP(host)
	if ip == nil {
		return false
	}

	// 私有 IP 段。
	privateCIDRs := []string{
		"10.0.0.0/8",
		"172.16.0.0/12",
		"192.168.0.0/16",
	}
	for _, cidr := range privateCIDRs {
		_, block, _ := net.ParseCIDR(cidr)
		if block.Contains(ip) {
			return true
		}
	}
	return false
}
