package conversation

import (
	"fmt"
	"strings"
)

const (
	ChannelWhatsApp      = "whatsapp"
	ChannelTelegram      = "telegram"
	ChannelWhatsAppCloud = "whatsapp_cloud"
)

func NormalizePhoneRecipient(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func ParseChannel(s string) (string, error) {
	c := strings.ToLower(strings.TrimSpace(s))
	if c == "" {
		return ChannelWhatsApp, nil
	}
	switch c {
	case ChannelWhatsApp, ChannelTelegram, ChannelWhatsAppCloud:
		return c, nil
	default:
		return "", fmt.Errorf("unsupported channel %q (use whatsapp, whatsapp_cloud, or telegram)", s)
	}
}
