package whatsappcloud

import "testing"

func TestParseInboundAudio(t *testing.T) {
	body := []byte(`{
		"object": "whatsapp_business_account",
		"entry": [{
			"changes": [{
				"field": "messages",
				"value": {
					"metadata": {"phone_number_id": "PHONE"},
					"messages": [{
						"from": "5511999999999",
						"id": "wamid.1",
						"type": "audio",
						"audio": {"id": "media-1", "mime_type": "audio/ogg; codecs=opus", "voice": true}
					}]
				}
			}]
		}]
	}`)
	got, err := ParseInboundAudio(body, "PHONE")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].MessageID != "wamid.1" || got[0].MediaID != "media-1" || got[0].Recipient != "5511999999999" {
		t.Fatalf("%+v", got)
	}
}

func TestParseInboundAudioIgnoresStatusesAndOtherNumbers(t *testing.T) {
	body := []byte(`{
		"object": "whatsapp_business_account",
		"entry": [{
			"changes": [{
				"field": "messages",
				"value": {
					"metadata": {"phone_number_id": "OTHER"},
					"statuses": [{"id": "wamid.1", "status": "delivered"}],
					"messages": [{
						"from": "5511999999999",
						"id": "wamid.1",
						"type": "text",
						"text": {"body": "hi"}
					}]
				}
			}]
		}]
	}`)
	got, err := ParseInboundAudio(body, "PHONE")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("got %+v", got)
	}
}

func TestParseInboundActivityIncludesButtonAndSkipsReaction(t *testing.T) {
	body := []byte(`{
		"object": "whatsapp_business_account",
		"entry": [{
			"changes": [{
				"field": "messages",
				"value": {
					"metadata": {"phone_number_id": "PHONE"},
					"messages": [
						{"from": "5511999999999", "id": "wamid.btn", "type": "button", "button": {"text": "Ouvir", "payload": "Ouvir"}},
						{"from": "5511999999999", "id": "wamid.react", "type": "reaction", "reaction": {"message_id": "wamid.1", "emoji": "👍"}}
					]
				}
			}]
		}]
	}`)
	got, err := ParseInboundActivity(body, "PHONE")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Type != "button" || got[0].MessageID != "wamid.btn" {
		t.Fatalf("%+v", got)
	}
}

func TestValidSignature(t *testing.T) {
	body := []byte(`{"object":"whatsapp_business_account"}`)
	sig := SignBody("app-secret", body)
	if !ValidSignature("app-secret", body, sig) {
		t.Fatal("expected valid signature")
	}
	if ValidSignature("app-secret", body, "sha256=deadbeef") {
		t.Fatal("expected invalid signature")
	}
	if !ValidSignature("", body, "") {
		t.Fatal("empty secret skips verification")
	}
}

func TestHubChallenge(t *testing.T) {
	challenge, ok := HubChallenge("subscribe", "verify-me", "12345", "verify-me")
	if !ok || challenge != "12345" {
		t.Fatalf("challenge=%q ok=%v", challenge, ok)
	}
	if _, ok := HubChallenge("subscribe", "nope", "12345", "verify-me"); ok {
		t.Fatal("expected token mismatch")
	}
	if _, ok := HubChallenge("", "verify-me", "12345", ""); ok {
		t.Fatal("expected empty configured token to fail")
	}
}
