package whatsappcloud

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"strings"
)

type InboundAudio struct {
	Recipient string
	MessageID string
	MediaID   string
	MimeType  string
}

type InboundActivity struct {
	Recipient string
	MessageID string
	Type      string
}

type cloudWebhook struct {
	Object string `json:"object"`
	Entry  []struct {
		Changes []struct {
			Field string `json:"field"`
			Value struct {
				Metadata struct {
					PhoneNumberID string `json:"phone_number_id"`
				} `json:"metadata"`
				Messages []struct {
					From  string `json:"from"`
					ID    string `json:"id"`
					Type  string `json:"type"`
					Audio *struct {
						ID       string `json:"id"`
						MimeType string `json:"mime_type"`
					} `json:"audio"`
				} `json:"messages"`
			} `json:"value"`
		} `json:"changes"`
	} `json:"entry"`
}

func ParseInboundAudio(body []byte, expectedPhoneNumberID string) ([]InboundAudio, error) {
	var payload cloudWebhook
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, err
	}
	if payload.Object != "" && payload.Object != "whatsapp_business_account" {
		return nil, nil
	}

	var out []InboundAudio
	for _, entry := range payload.Entry {
		for _, change := range entry.Changes {
			if change.Field != "" && change.Field != "messages" {
				continue
			}
			phoneNumberID := change.Value.Metadata.PhoneNumberID
			if expectedPhoneNumberID != "" && phoneNumberID != "" && phoneNumberID != expectedPhoneNumberID {
				continue
			}
			for _, msg := range change.Value.Messages {
				if msg.Type != "audio" || msg.Audio == nil || msg.Audio.ID == "" || msg.ID == "" || msg.From == "" {
					continue
				}
				out = append(out, InboundAudio{
					Recipient: msg.From,
					MessageID: msg.ID,
					MediaID:   msg.Audio.ID,
					MimeType:  msg.Audio.MimeType,
				})
			}
		}
	}
	return out, nil
}

func ParseInboundActivity(body []byte, expectedPhoneNumberID string) ([]InboundActivity, error) {
	var payload cloudWebhook
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, err
	}
	if payload.Object != "" && payload.Object != "whatsapp_business_account" {
		return nil, nil
	}

	var out []InboundActivity
	for _, entry := range payload.Entry {
		for _, change := range entry.Changes {
			if change.Field != "" && change.Field != "messages" {
				continue
			}
			phoneNumberID := change.Value.Metadata.PhoneNumberID
			if expectedPhoneNumberID != "" && phoneNumberID != "" && phoneNumberID != expectedPhoneNumberID {
				continue
			}
			for _, msg := range change.Value.Messages {
				if msg.From == "" || msg.ID == "" || !opensCustomerWindow(msg.Type) {
					continue
				}
				out = append(out, InboundActivity{
					Recipient: msg.From,
					MessageID: msg.ID,
					Type:      msg.Type,
				})
			}
		}
	}
	return out, nil
}

func opensCustomerWindow(messageType string) bool {
	switch messageType {
	case "", "reaction", "system", "unsupported":
		return false
	default:
		return true
	}
}

func ValidSignature(appSecret string, body []byte, header string) bool {
	if appSecret == "" {
		return true
	}
	const prefix = "sha256="
	if !strings.HasPrefix(header, prefix) {
		return false
	}
	got, err := hex.DecodeString(strings.TrimPrefix(header, prefix))
	if err != nil {
		return false
	}
	mac := hmac.New(sha256.New, []byte(appSecret))
	mac.Write(body)
	expected := mac.Sum(nil)
	return hmac.Equal(got, expected)
}

func SignBody(appSecret string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(appSecret))
	mac.Write(body)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

func HubChallenge(mode, token, challenge, expectedToken string) (string, bool) {
	if mode != "subscribe" || expectedToken == "" || challenge == "" {
		return "", false
	}
	if subtle.ConstantTimeCompare([]byte(token), []byte(expectedToken)) != 1 {
		return "", false
	}
	return challenge, true
}
