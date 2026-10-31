package service

import (
	"context"
	"log"
	"strings"
	"time"

	xrayclient "github.com/amirzabihpour/xrayclient"
	"github.com/amirzabihpour/xrayclient/internal/config"
	"github.com/amirzabihpour/xrayclient/internal/db"
)

type Service struct {
	client *xrayclient.XrayClient
	db     *db.DB
	cfg    *config.Config
}

func New(client *xrayclient.XrayClient, database *db.DB, cfg *config.Config) *Service {
	return &Service{client: client, db: database, cfg: cfg}
}

// LoadUsersIntoXray adds all active DB users to xray — call once on startup.
func (s *Service) LoadUsersIntoXray() error {
	users, err := s.db.GetActiveUsers()
	if err != nil {
		return err
	}
	for _, u := range users {
		if err := s.addToXray(u); err != nil {
			log.Printf("warn: failed to add %s to xray: %v", u.Email, err)
		}
	}
	log.Printf("loaded %d users into xray", len(users))
	return nil
}

func (s *Service) addToXray(u db.User) error {
	tag := s.cfg.Xray.InboundTag
	switch u.Protocol {
	case "vmess":
		return s.client.AddVMessUser(tag, u.Email, 0, xrayclient.VMESSConfig{
			UserID:   u.UUID,
			Security: xrayclient.SecurityAuto,
		})
	case "vless":
		return s.client.AddVLESSUser(tag, u.Email, 0, xrayclient.VLESSConfig{
			UserID:     u.UUID,
			Flow:       u.Flow,
			Encryption: xrayclient.VLESSEncryptionNone,
		})
	case "trojan":
		return s.client.AddTrojanUser(tag, u.Email, 0, xrayclient.TrojanConfig{
			Password: u.Password,
		})
	}
	return nil
}

// Run starts the periodic sync loop. Blocks until ctx is cancelled.
func (s *Service) Run(ctx context.Context) {
	interval := time.Duration(s.cfg.Service.RefreshTime) * time.Second
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	log.Printf("service started (refresh every %s)", interval)
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.syncUsage()
			s.checkUsers()
		}
	}
}

func (s *Service) syncUsage() {
	entries, err := s.client.QueryStats("user>>>", true)
	if err != nil {
		log.Printf("warn: query stats failed: %v", err)
		return
	}

	type usage struct{ down, up int64 }
	byEmail := make(map[string]*usage)

	for _, e := range entries {
		// name format: user>>>email>>>traffic>>>downlink|uplink
		parts := strings.SplitN(e.Name, ">>>", 4)
		if len(parts) != 4 || parts[0] != "user" || parts[2] != "traffic" {
			continue
		}
		email, dir := parts[1], parts[3]
		if byEmail[email] == nil {
			byEmail[email] = &usage{}
		}
		if dir == "downlink" {
			byEmail[email].down += e.Value
		} else {
			byEmail[email].up += e.Value
		}
	}

	for email, u := range byEmail {
		if err := s.db.AddUsage(email, u.down, u.up); err != nil {
			log.Printf("warn: update usage for %s: %v", email, err)
		}
	}
}

func (s *Service) checkUsers() {
	users, err := s.db.GetActiveUsers()
	if err != nil {
		log.Printf("warn: get active users: %v", err)
		return
	}

	now := time.Now()
	for _, u := range users {
		expired := u.ExpireAt != nil && now.After(*u.ExpireAt)
		overQuota := u.Traffic != -1 && (u.Download+u.Upload) >= u.Traffic

		if !expired && !overQuota {
			continue
		}

		reason := "expired"
		if overQuota {
			reason = "traffic quota exceeded"
		}

		if err := s.client.RemoveUser(s.cfg.Xray.InboundTag, u.Email); err != nil {
			log.Printf("warn: remove %s from xray: %v", u.Email, err)
		}
		if err := s.db.SetActive(u.Email, false); err != nil {
			log.Printf("warn: deactivate %s in db: %v", u.Email, err)
		}
		log.Printf("deactivated %s (%s)", u.Email, reason)
	}
}
