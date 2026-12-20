package cli

import (
	"bufio"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"

	xrayclient "github.com/amirzabihpour/xrayclient"
	"github.com/amirzabihpour/xrayclient/internal/db"
)

var userCmd = &cobra.Command{
	Use:   "user",
	Short: "Manage xray users",
}

// ── add-vmess ──────────────────────────────────────────────────────────────

var addVMessCmd = &cobra.Command{
	Use:   "add-vmess",
	Short: "Add a VMess user",
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		email, _ := f.GetString("email")
		uuid, _ := f.GetString("uuid")
		security, _ := f.GetString("security")
		days, _ := f.GetInt("expire-days")
		trafficGB, _ := f.GetFloat64("traffic")

		if uuid == "" {
			uuid = newUUID()
		}

		secType := parseSecurityType(security)
		if err := client.AddVMessUser(cfg.Xray.InboundTag, email, 0, xrayclient.VMESSConfig{
			UserID:   uuid,
			Security: secType,
		}); err != nil {
			return fmt.Errorf("xray: %w", err)
		}

		user := &db.User{
			Email:    email,
			UUID:     uuid,
			Protocol: "vmess",
			Security: security,
			Traffic:  gbToBytes(trafficGB),
			Active:   true,
		}
		if days > 0 {
			t := time.Now().AddDate(0, 0, days)
			user.ExpireAt = &t
		}
		if err := database.CreateUser(user); err != nil {
			return fmt.Errorf("db: %w", err)
		}

		fmt.Printf("added vmess user\n  email:    %s\n  uuid:     %s\n  security: %s\n  traffic:  %s\n  expires:  %s\n",
			email, uuid, security, formatBytes(user.Traffic), formatExpiry(user.ExpireAt))
		return nil
	},
}

// ── add-vless ──────────────────────────────────────────────────────────────

var addVLESSCmd = &cobra.Command{
	Use:   "add-vless",
	Short: "Add a VLESS user",
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		email, _ := f.GetString("email")
		uuid, _ := f.GetString("uuid")
		flow, _ := f.GetString("flow")
		days, _ := f.GetInt("expire-days")
		trafficGB, _ := f.GetFloat64("traffic")

		if uuid == "" {
			uuid = newUUID()
		}

		if err := client.AddVLESSUser(cfg.Xray.InboundTag, email, 0, xrayclient.VLESSConfig{
			UserID:     uuid,
			Flow:       flow,
			Encryption: xrayclient.VLESSEncryptionNone,
		}); err != nil {
			return fmt.Errorf("xray: %w", err)
		}

		user := &db.User{
			Email:    email,
			UUID:     uuid,
			Protocol: "vless",
			Flow:     flow,
			Traffic:  gbToBytes(trafficGB),
			Active:   true,
		}
		if days > 0 {
			t := time.Now().AddDate(0, 0, days)
			user.ExpireAt = &t
		}
		if err := database.CreateUser(user); err != nil {
			return fmt.Errorf("db: %w", err)
		}

		fmt.Printf("added vless user\n  email:   %s\n  uuid:    %s\n  flow:    %s\n  traffic: %s\n  expires: %s\n",
			email, uuid, flow, formatBytes(user.Traffic), formatExpiry(user.ExpireAt))
		return nil
	},
}

// ── add-trojan ─────────────────────────────────────────────────────────────

var addTrojanCmd = &cobra.Command{
	Use:   "add-trojan",
	Short: "Add a Trojan user",
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		email, _ := f.GetString("email")
		password, _ := f.GetString("password")
		days, _ := f.GetInt("expire-days")
		trafficGB, _ := f.GetFloat64("traffic")

		if err := client.AddTrojanUser(cfg.Xray.InboundTag, email, 0, xrayclient.TrojanConfig{
			Password: password,
		}); err != nil {
			return fmt.Errorf("xray: %w", err)
		}

		user := &db.User{
			Email:    email,
			Password: password,
			Protocol: "trojan",
			Traffic:  gbToBytes(trafficGB),
			Active:   true,
		}
		if days > 0 {
			t := time.Now().AddDate(0, 0, days)
			user.ExpireAt = &t
		}
		if err := database.CreateUser(user); err != nil {
			return fmt.Errorf("db: %w", err)
		}

		fmt.Printf("added trojan user\n  email:   %s\n  traffic: %s\n  expires: %s\n",
			email, formatBytes(user.Traffic), formatExpiry(user.ExpireAt))
		return nil
	},
}

// ── delete ─────────────────────────────────────────────────────────────────

var deleteUserCmd = &cobra.Command{
	Use:   "delete",
	Short: "Remove a user from xray and database",
	RunE: func(cmd *cobra.Command, args []string) error {
		email, _ := cmd.Flags().GetString("email")

		if err := client.RemoveUser(cfg.Xray.InboundTag, email); err != nil && !xrayclient.IsNotFound(err) {
			return fmt.Errorf("xray: %w", err)
		}
		if err := database.DeleteUser(email); err != nil {
			return fmt.Errorf("db: %w", err)
		}
		fmt.Printf("deleted user: %s\n", email)
		return nil
	},
}

// ── usage ──────────────────────────────────────────────────────────────────

var userUsageCmd = &cobra.Command{
	Use:   "usage",
	Short: "Show traffic usage for a user",
	RunE: func(cmd *cobra.Command, args []string) error {
		email, _ := cmd.Flags().GetString("email")

		u, err := database.GetUser(email)
		if err != nil {
			return fmt.Errorf("user not found: %w", err)
		}

		fmt.Printf("usage for %s\n  download: %s\n  upload:   %s\n  total:    %s / %s\n  expires:  %s\n",
			email,
			formatBytes(u.Download),
			formatBytes(u.Upload),
			formatBytes(u.Download+u.Upload),
			formatBytes(u.Traffic),
			formatExpiry(u.ExpireAt),
		)
		return nil
	},
}

// ── list ───────────────────────────────────────────────────────────────────

var listUsersCmd = &cobra.Command{
	Use:   "list",
	Short: "List all users",
	RunE: func(cmd *cobra.Command, args []string) error {
		users, err := database.GetAllUsers()
		if err != nil {
			return err
		}
		if len(users) == 0 {
			fmt.Println("no users found")
			return nil
		}

		w := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "EMAIL\tPROTOCOL\tUSED\tLIMIT\tACTIVE\tEXPIRES")
		for _, u := range users {
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%v\t%s\n",
				u.Email,
				u.Protocol,
				formatBytes(u.Download+u.Upload),
				formatBytes(u.Traffic),
				u.Active,
				formatExpiry(u.ExpireAt),
			)
		}
		return w.Flush()
	},
}

var getUUIDCmd = &cobra.Command{
	Use: "uuid", Short: "Show a user's UUID",
	RunE: func(cmd *cobra.Command, args []string) error {
		email, _ := cmd.Flags().GetString("email")
		u, err := database.GetUser(email)
		if err != nil {
			return fmt.Errorf("user not found: %w", err)
		}
		if u.Protocol != "vmess" && u.Protocol != "vless" {
			return fmt.Errorf("%s user has no UUID (protocol: %s)", email, u.Protocol)
		}
		fmt.Println(u.UUID)
		return nil
	},
}

var userConfigCmd = &cobra.Command{
	Use: "config", Short: "Generate a VMess share link",
	RunE: func(cmd *cobra.Command, args []string) error {
		email, _ := cmd.Flags().GetString("email")
		u, err := database.GetUser(email)
		if err != nil {
			return fmt.Errorf("user not found: %w", err)
		}
		if u.Protocol != "vmess" {
			return fmt.Errorf("config only supports vmess users")
		}
		profile := map[string]string{
			"add": cfg.Xray.Domain, "aid": "0", "alpn": "", "fp": "", "host": cfg.Xray.Domain,
			"id": u.UUID, "insecure": "0", "net": "ws", "path": "/BIMN98poQAZ", "pcs": "",
			"port": "443", "ps": email, "scy": "aes-128-gcm", "sni": cfg.Xray.Domain,
			"tls": "tls", "type": "", "v": "2", "vcn": "",
		}
		data, err := json.Marshal(profile)
		if err != nil {
			return fmt.Errorf("encode config: %w", err)
		}
		fmt.Printf("vmess://%s\n", base64.RawStdEncoding.EncodeToString(data))
		return nil
	},
}

var resetUUIDCmd = &cobra.Command{
	Use: "reset-uuid", Short: "Generate and apply a new VMess UUID",
	RunE: func(cmd *cobra.Command, args []string) error {
		email, _ := cmd.Flags().GetString("email")
		u, err := database.GetUser(email)
		if err != nil {
			return fmt.Errorf("user not found: %w", err)
		}
		if u.Protocol != "vmess" {
			return fmt.Errorf("reset-uuid only supports vmess users")
		}
		if !u.Active {
			return fmt.Errorf("user is inactive; activate it before resetting the UUID")
		}
		newID := newUUID()
		if err := client.RemoveUser(cfg.Xray.InboundTag, email); err != nil && !xrayclient.IsNotFound(err) {
			return fmt.Errorf("remove old user from xray: %w", err)
		}
		if err := client.AddVMessUser(cfg.Xray.InboundTag, email, 0, xrayclient.VMESSConfig{UserID: newID, Security: parseSecurityType(u.Security)}); err != nil {
			return fmt.Errorf("add new user to xray: %w", err)
		}
		if err := database.UpdateUUID(email, newID); err != nil {
			return fmt.Errorf("update database (new UUID is active in xray): %w", err)
		}
		fmt.Printf("new uuid: %s\n", newID)
		return nil
	},
}

// ── set-traffic ────────────────────────────────────────────────────────────

var setTrafficCmd = &cobra.Command{
	Use:   "set-traffic",
	Short: "Update traffic limit for a user",
	RunE: func(cmd *cobra.Command, args []string) error {
		email, _ := cmd.Flags().GetString("email")
		trafficGB, _ := cmd.Flags().GetFloat64("traffic")

		if err := database.SetTraffic(email, gbToBytes(trafficGB)); err != nil {
			return err
		}
		fmt.Printf("updated traffic for %s: %s\n", email, formatBytes(gbToBytes(trafficGB)))
		return nil
	},
}

// ── set-expiry ─────────────────────────────────────────────────────────────

var setExpiryCmd = &cobra.Command{
	Use:   "set-expiry",
	Short: "Update expiry date for a user",
	RunE: func(cmd *cobra.Command, args []string) error {
		email, _ := cmd.Flags().GetString("email")
		days, _ := cmd.Flags().GetInt("expire-days")

		var t *time.Time
		if days > 0 {
			v := time.Now().AddDate(0, 0, days)
			t = &v
		}
		if err := database.SetExpiry(email, t); err != nil {
			return err
		}
		fmt.Printf("updated expiry for %s: %s\n", email, formatExpiry(t))
		return nil
	},
}

// ── reactivateUser ─────────────────────────────────────────────────────────

func reactivateUser(email string) error {
	u, err := database.GetUser(email)
	if err != nil {
		return fmt.Errorf("db: %w", err)
	}
	tag := cfg.Xray.InboundTag
	switch u.Protocol {
	case "vmess":
		err = client.AddVMessUser(tag, u.Email, 0, xrayclient.VMESSConfig{
			UserID:   u.UUID,
			Security: parseSecurityType(u.Security),
		})
	case "vless":
		err = client.AddVLESSUser(tag, u.Email, 0, xrayclient.VLESSConfig{
			UserID:     u.UUID,
			Flow:       u.Flow,
			Encryption: xrayclient.VLESSEncryptionNone,
		})
	case "trojan":
		err = client.AddTrojanUser(tag, u.Email, 0, xrayclient.TrojanConfig{
			Password: u.Password,
		})
	}
	if err != nil && !xrayclient.IsAlreadyExists(err) {
		return fmt.Errorf("xray: %w", err)
	}
	return database.SetActive(email, true)
}

// ── reset-traffic ──────────────────────────────────────────────────────────

var resetTrafficCmd = &cobra.Command{
	Use:   "reset-traffic",
	Short: "Reset traffic usage for a user",
	RunE: func(cmd *cobra.Command, args []string) error {
		email, _ := cmd.Flags().GetString("email")

		if _, err := client.GetUserUsage(email, true); err != nil && !xrayclient.IsNotFound(err) {
			return fmt.Errorf("xray: %w", err)
		}
		if err := database.ResetUsage(email); err != nil {
			return fmt.Errorf("db: %w", err)
		}
		if err := reactivateUser(email); err != nil {
			return err
		}
		fmt.Printf("reset traffic for %s\n", email)
		return nil
	},
}

// ── reset-traffic-bulk ─────────────────────────────────────────────────────

var resetTrafficBulkCmd = &cobra.Command{
	Use:   "reset-traffic-bulk [email...]",
	Short: "Reset traffic for a list of users (empty = all users)",
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) == 0 {
			fmt.Print("This will reset traffic for ALL users. Are you sure? [y/N]: ")
			reader := bufio.NewReader(os.Stdin)
			answer, _ := reader.ReadString('\n')
			if strings.ToLower(strings.TrimSpace(answer)) != "y" {
				fmt.Println("aborted")
				return nil
			}

			users, err := database.GetAllUsers()
			if err != nil {
				return fmt.Errorf("db: %w", err)
			}
			for _, u := range users {
				if _, err := client.GetUserUsage(u.Email, true); err != nil && !xrayclient.IsNotFound(err) {
					fmt.Fprintf(os.Stderr, "xray reset failed for %s: %v\n", u.Email, err)
				}
			}
			if err := database.ResetAllUsage(); err != nil {
				return fmt.Errorf("db: %w", err)
			}
			for _, u := range users {
				if err := reactivateUser(u.Email); err != nil {
					fmt.Fprintf(os.Stderr, "reactivate failed for %s: %v\n", u.Email, err)
				}
			}
			fmt.Printf("reset traffic for all %d users\n", len(users))
			return nil
		}

		for _, email := range args {
			if _, err := client.GetUserUsage(email, true); err != nil && !xrayclient.IsNotFound(err) {
				fmt.Fprintf(os.Stderr, "xray reset failed for %s: %v\n", email, err)
			}
			if err := database.ResetUsage(email); err != nil {
				fmt.Fprintf(os.Stderr, "db reset failed for %s: %v\n", email, err)
				continue
			}
			if err := reactivateUser(email); err != nil {
				fmt.Fprintf(os.Stderr, "reactivate failed for %s: %v\n", email, err)
				continue
			}
			fmt.Printf("reset traffic for %s\n", email)
		}
		return nil
	},
}

// ── activate / deactivate ──────────────────────────────────────────────────

var activateUserCmd = &cobra.Command{
	Use:   "activate",
	Short: "Activate a user (re-add to xray, set active=true)",
	RunE: func(cmd *cobra.Command, args []string) error {
		email, _ := cmd.Flags().GetString("email")
		if err := reactivateUser(email); err != nil {
			return err
		}
		fmt.Printf("activated %s\n", email)
		return nil
	},
}

var deactivateUserCmd = &cobra.Command{
	Use:   "deactivate",
	Short: "Deactivate a user (remove from xray, set active=false)",
	RunE: func(cmd *cobra.Command, args []string) error {
		email, _ := cmd.Flags().GetString("email")
		if err := client.RemoveUser(cfg.Xray.InboundTag, email); err != nil && !xrayclient.IsNotFound(err) {
			return fmt.Errorf("xray: %w", err)
		}
		if err := database.SetActive(email, false); err != nil {
			return fmt.Errorf("db: %w", err)
		}
		fmt.Printf("deactivated %s\n", email)
		return nil
	},
}

// ── init ───────────────────────────────────────────────────────────────────

func init() {
	// add-vmess
	addVMessCmd.Flags().StringP("email", "e", "", "user email (required)")
	addVMessCmd.Flags().StringP("uuid", "u", "", "UUID (auto-generated if empty)")
	addVMessCmd.Flags().StringP("security", "s", "auto", "security type (auto/aes-128-gcm/chacha20-poly1305/none)")
	addVMessCmd.Flags().IntP("expire-days", "d", 0, "expiry in days (0 = never)")
	addVMessCmd.Flags().Float64P("traffic", "t", -1, "traffic limit in GB (-1 = unlimited)")
	addVMessCmd.MarkFlagRequired("email")

	// add-vless
	addVLESSCmd.Flags().StringP("email", "e", "", "user email (required)")
	addVLESSCmd.Flags().StringP("uuid", "u", "", "UUID (auto-generated if empty)")
	addVLESSCmd.Flags().StringP("flow", "f", "", "flow type (e.g. xtls-rprx-vision)")
	addVLESSCmd.Flags().IntP("expire-days", "d", 0, "expiry in days (0 = never)")
	addVLESSCmd.Flags().Float64P("traffic", "t", -1, "traffic limit in GB (-1 = unlimited)")
	addVLESSCmd.MarkFlagRequired("email")

	// add-trojan
	addTrojanCmd.Flags().StringP("email", "e", "", "user email (required)")
	addTrojanCmd.Flags().StringP("password", "p", "", "password (required)")
	addTrojanCmd.Flags().IntP("expire-days", "d", 0, "expiry in days (0 = never)")
	addTrojanCmd.Flags().Float64P("traffic", "t", -1, "traffic limit in GB (-1 = unlimited)")
	addTrojanCmd.MarkFlagRequired("email")
	addTrojanCmd.MarkFlagRequired("password")

	// delete
	deleteUserCmd.Flags().StringP("email", "e", "", "user email (required)")
	deleteUserCmd.MarkFlagRequired("email")

	// usage
	userUsageCmd.Flags().StringP("email", "e", "", "user email (required)")
	userUsageCmd.MarkFlagRequired("email")

	// set-traffic
	setTrafficCmd.Flags().StringP("email", "e", "", "user email (required)")
	setTrafficCmd.Flags().Float64P("traffic", "t", -1, "traffic limit in GB (-1 = unlimited)")
	setTrafficCmd.MarkFlagRequired("email")
	setTrafficCmd.MarkFlagRequired("traffic")

	// set-expiry
	setExpiryCmd.Flags().StringP("email", "e", "", "user email (required)")
	setExpiryCmd.Flags().IntP("expire-days", "d", 0, "days from now (0 = remove expiry)")
	setExpiryCmd.MarkFlagRequired("email")

	// reset-traffic
	resetTrafficCmd.Flags().StringP("email", "e", "", "user email (required)")
	resetTrafficCmd.MarkFlagRequired("email")

	// activate / deactivate
	activateUserCmd.Flags().StringP("email", "e", "", "user email (required)")
	activateUserCmd.MarkFlagRequired("email")

	deactivateUserCmd.Flags().StringP("email", "e", "", "user email (required)")
	deactivateUserCmd.MarkFlagRequired("email")

	getUUIDCmd.Flags().StringP("email", "e", "", "user email (required)")
	getUUIDCmd.MarkFlagRequired("email")
	resetUUIDCmd.Flags().StringP("email", "e", "", "user email (required)")
	resetUUIDCmd.MarkFlagRequired("email")
	userConfigCmd.Flags().StringP("email", "e", "", "user email (required)")
	userConfigCmd.MarkFlagRequired("email")
	userCmd.AddCommand(addVMessCmd, addVLESSCmd, addTrojanCmd, deleteUserCmd, userUsageCmd, listUsersCmd, getUUIDCmd, resetUUIDCmd, userConfigCmd, setTrafficCmd, setExpiryCmd, resetTrafficCmd, resetTrafficBulkCmd, activateUserCmd, deactivateUserCmd)
}

// ── helpers ────────────────────────────────────────────────────────────────

func newUUID() string {
	var b [16]byte
	rand.Read(b[:])
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}

func gbToBytes(gb float64) int64 {
	if gb < 0 {
		return -1
	}
	return int64(gb * 1024 * 1024 * 1024)
}

func formatBytes(b int64) string {
	if b < 0 {
		return "unlimited"
	}
	switch {
	case b >= 1024*1024*1024:
		return fmt.Sprintf("%.2f GB", float64(b)/(1024*1024*1024))
	case b >= 1024*1024:
		return fmt.Sprintf("%.1f MB", float64(b)/(1024*1024))
	case b >= 1024:
		return fmt.Sprintf("%.1f KB", float64(b)/1024)
	default:
		return fmt.Sprintf("%d B", b)
	}
}

func formatExpiry(t *time.Time) string {
	if t == nil {
		return "never"
	}
	days := int(time.Until(*t).Hours() / 24)
	return fmt.Sprintf("%s (%d days left)", t.Format("2006-01-02"), days)
}

func parseSecurityType(s string) xrayclient.SecurityType {
	switch s {
	case "aes-128-gcm":
		return xrayclient.SecurityAES128
	case "chacha20-poly1305":
		return xrayclient.SecurityChaCha
	case "none":
		return xrayclient.SecurityNone
	case "zero":
		return xrayclient.SecurityZero
	default:
		return xrayclient.SecurityAuto
	}
}
