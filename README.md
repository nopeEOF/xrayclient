# xrayclient

Go client for managing users on a running [Xray-core](https://github.com/xtls/xray-core) instance via its gRPC API.

Supports VMess, VLESS, and Trojan protocols.

## Requirements

- Xray-core with the API listener enabled in its config
- Go 1.22+

**Xray config (minimum):**
```json
{
  "api": {
    "tag": "api",
    "services": ["HandlerService", "StatsService", "LoggerService"]
  },
  "inbounds": [{
    "tag": "api",
    "port": 10085,
    "protocol": "dokodemo-door",
    "settings": { "address": "127.0.0.1" }
  }]
}
```

## Installation

```bash
go get github.com/amirzabihpour/xrayclient
```

## Usage

```go
client, err := xrayclient.NewClient("127.0.0.1", 10085)
if err != nil {
    log.Fatal(err)
}
defer client.Close()

// Add VLESS user
err = client.AddVLESSUser("vless-in", "user@example.com", 0, xrayclient.VLESSConfig{
    UserID:     "550e8400-e29b-41d4-a716-446655440000",
    Flow:       xrayclient.VLESSFlowXtlsRprxVision,
    Encryption: xrayclient.VLESSEncryptionNone,
})

// Add VMess user
err = client.AddVMessUser("vmess-in", "user@example.com", 0, xrayclient.VMESSConfig{
    UserID:   "550e8400-e29b-41d4-a716-446655440000",
    Security: xrayclient.SecurityAuto,
})

// Add Trojan user
err = client.AddTrojanUser("trojan-in", "user@example.com", 0, xrayclient.TrojanConfig{
    Password: "secret",
})

// Remove user
err = client.RemoveUser("vless-in", "user@example.com")

// Get traffic usage
usage, err := client.GetUserUsage("user@example.com", false)
fmt.Printf("Download: %d bytes, Upload: %d bytes\n", usage.Download, usage.Upload)

// Query all user stats
entries, err := client.QueryStats("user>>>", false)

// System stats
sys, err := client.GetSysStats()
fmt.Printf("Uptime: %d seconds\n", sys.Uptime)

// Restart logger
err = client.RestartLogger()
```

## API

### User management

| Method | Description |
|---|---|
| `AddVLESSUser(inboundTag, email string, level uint32, cfg VLESSConfig)` | Add a VLESS user |
| `AddVMessUser(inboundTag, email string, level uint32, cfg VMESSConfig)` | Add a VMess user |
| `AddTrojanUser(inboundTag, email string, level uint32, cfg TrojanConfig)` | Add a Trojan user |
| `RemoveUser(inboundTag, email string)` | Remove a user from an inbound |

### Stats

| Method | Description |
|---|---|
| `GetUserUsage(email string, reset bool)` | Get download/upload bytes for a user |
| `QueryStats(pattern string, reset bool)` | Query stats by pattern |
| `GetSysStats()` | Get system-level stats (goroutines, memory, uptime) |

### Other

| Method | Description |
|---|---|
| `RestartLogger()` | Restart the Xray logger |

## Updating

When a new version of xray-core is released:

```bash
GOPROXY=direct go get github.com/xtls/xray-core@latest
GOPROXY=direct go mod tidy
go build ./...
```

The compiler will point out any breaking changes. Files likely to be affected are `proxy.go`, `stats.go`, `log.go`, and `types.go`.
