package all

import (
	// The following are necessary as they register handlers in their init functions.

	// Mandatory features. Can't remove unless there are replacements.
	_ "github.com/unarto/Xraycorev26.1.3/app/dispatcher"
	_ "github.com/unarto/Xraycorev26.1.3/app/proxyman/inbound"
	_ "github.com/unarto/Xraycorev26.1.3/app/proxyman/outbound"

	// Default commander and all its services. This is an optional feature.
	_ "github.com/unarto/Xraycorev26.1.3/app/commander"
	_ "github.com/unarto/Xraycorev26.1.3/app/log/command"
	_ "github.com/unarto/Xraycorev26.1.3/app/proxyman/command"
	_ "github.com/unarto/Xraycorev26.1.3/app/stats/command"

	// Developer preview services
	_ "github.com/unarto/Xraycorev26.1.3/app/observatory/command"

	// Other optional features.
	_ "github.com/unarto/Xraycorev26.1.3/app/dns"
	_ "github.com/unarto/Xraycorev26.1.3/app/dns/fakedns"
	_ "github.com/unarto/Xraycorev26.1.3/app/log"
	_ "github.com/unarto/Xraycorev26.1.3/app/metrics"
	_ "github.com/unarto/Xraycorev26.1.3/app/policy"
	_ "github.com/unarto/Xraycorev26.1.3/app/reverse"
	_ "github.com/unarto/Xraycorev26.1.3/app/router"
	_ "github.com/unarto/Xraycorev26.1.3/app/stats"

	// Fix dependency cycle caused by core import in internet package
	_ "github.com/unarto/Xraycorev26.1.3/transport/internet/tagged/taggedimpl"

	// Developer preview features
	_ "github.com/unarto/Xraycorev26.1.3/app/observatory"

	// Inbound and outbound proxies.
	_ "github.com/unarto/Xraycorev26.1.3/proxy/blackhole"
	_ "github.com/unarto/Xraycorev26.1.3/proxy/dns"
	_ "github.com/unarto/Xraycorev26.1.3/proxy/dokodemo"
	_ "github.com/unarto/Xraycorev26.1.3/proxy/freedom"
	_ "github.com/unarto/Xraycorev26.1.3/proxy/http"
	_ "github.com/unarto/Xraycorev26.1.3/proxy/loopback"
	_ "github.com/unarto/Xraycorev26.1.3/proxy/shadowsocks"
	_ "github.com/unarto/Xraycorev26.1.3/proxy/socks"
	_ "github.com/unarto/Xraycorev26.1.3/proxy/trojan"
	_ "github.com/unarto/Xraycorev26.1.3/proxy/vless/inbound"
	_ "github.com/unarto/Xraycorev26.1.3/proxy/vless/outbound"
	_ "github.com/unarto/Xraycorev26.1.3/proxy/vmess/inbound"
	_ "github.com/unarto/Xraycorev26.1.3/proxy/vmess/outbound"
	_ "github.com/unarto/Xraycorev26.1.3/proxy/wireguard"

	// Transports
	_ "github.com/unarto/Xraycorev26.1.3/transport/internet/grpc"
	_ "github.com/unarto/Xraycorev26.1.3/transport/internet/httpupgrade"
	_ "github.com/unarto/Xraycorev26.1.3/transport/internet/kcp"
	_ "github.com/unarto/Xraycorev26.1.3/transport/internet/reality"
	_ "github.com/unarto/Xraycorev26.1.3/transport/internet/splithttp"
	_ "github.com/unarto/Xraycorev26.1.3/transport/internet/tcp"
	_ "github.com/unarto/Xraycorev26.1.3/transport/internet/tls"
	_ "github.com/unarto/Xraycorev26.1.3/transport/internet/udp"
	_ "github.com/unarto/Xraycorev26.1.3/transport/internet/websocket"

	// Transport headers
	_ "github.com/unarto/Xraycorev26.1.3/transport/internet/headers/http"
	_ "github.com/unarto/Xraycorev26.1.3/transport/internet/headers/noop"
	_ "github.com/unarto/Xraycorev26.1.3/transport/internet/headers/srtp"
	_ "github.com/unarto/Xraycorev26.1.3/transport/internet/headers/tls"
	_ "github.com/unarto/Xraycorev26.1.3/transport/internet/headers/utp"
	_ "github.com/unarto/Xraycorev26.1.3/transport/internet/headers/wechat"
	_ "github.com/unarto/Xraycorev26.1.3/transport/internet/headers/wireguard"

	// JSON & TOML & YAML
	_ "github.com/unarto/Xraycorev26.1.3/main/json"
	_ "github.com/unarto/Xraycorev26.1.3/main/toml"
	_ "github.com/unarto/Xraycorev26.1.3/main/yaml"

	// Load config from file or http(s)
	_ "github.com/unarto/Xraycorev26.1.3/main/confloader/external"

	// Commands
	_ "github.com/unarto/Xraycorev26.1.3/main/commands/all"
)
