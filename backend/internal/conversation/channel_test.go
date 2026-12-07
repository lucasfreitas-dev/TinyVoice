package conversation

import "testing"

func TestParseChannelDefaultWhatsApp(t *testing.T) {
	got, err := ParseChannel("")
	if err != nil {
		t.Fatal(err)
	}
	if got != ChannelWhatsApp {
		t.Fatalf("got %q, want %s", got, ChannelWhatsApp)
	}
}

func TestParseChannelTelegram(t *testing.T) {
	got, err := ParseChannel(" Telegram ")
	if err != nil {
		t.Fatal(err)
	}
	if got != ChannelTelegram {
		t.Fatalf("got %q, want %s", got, ChannelTelegram)
	}
}

func TestParseChannelWhatsAppCloud(t *testing.T) {
	got, err := ParseChannel(" WhatsApp_Cloud ")
	if err != nil {
		t.Fatal(err)
	}
	if got != ChannelWhatsAppCloud {
		t.Fatalf("got %q, want %s", got, ChannelWhatsAppCloud)
	}
}

func TestNormalizePhoneRecipient(t *testing.T) {
	got := NormalizePhoneRecipient("+55 (11) 99999-9999")
	if got != "5511999999999" {
		t.Fatalf("got %q", got)
	}
}

func TestParseChannelRejectsUnknown(t *testing.T) {
	if _, err := ParseChannel("signal"); err == nil {
		t.Fatal("expected error")
	}
}
