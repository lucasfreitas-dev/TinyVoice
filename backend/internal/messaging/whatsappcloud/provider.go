package whatsappcloud

import (
	"bytes"
	"context"
	"fmt"
	"io"

	"tinyvoice/backend/internal/messaging"
)

type Provider struct {
	client *Client
}

func NewProvider(accessToken, phoneNumberID, apiVersion string) *Provider {
	return &Provider{client: NewClient(accessToken, phoneNumberID, apiVersion)}
}

func NewProviderWithClient(client *Client) *Provider {
	return &Provider{client: client}
}

func (p *Provider) SendAudio(ctx context.Context, recipient string, audio messaging.AudioMessage) error {
	defer audio.Reader.Close()

	fileName := audio.FileName
	if fileName == "" {
		fileName = "voice.ogg"
	}

	mediaID, err := p.client.UploadMedia(ctx, audio.Reader, fileName, audio.MimeType)
	if err != nil {
		return fmt.Errorf("whatsapp cloud upload: %w", err)
	}

	voice := IsVoiceMIME(audio.MimeType, fileName)
	if err := p.client.SendAudioMessage(ctx, recipient, mediaID, voice); err != nil {
		return fmt.Errorf("whatsapp cloud send: %w", err)
	}
	return nil
}

func (p *Provider) DownloadMedia(ctx context.Context, mediaID string) (io.ReadCloser, int64, string, error) {
	data, mime, err := p.client.DownloadMedia(ctx, mediaID)
	if err != nil {
		return nil, 0, "", err
	}
	if mime == "" {
		mime = "audio/ogg"
	}
	return io.NopCloser(bytes.NewReader(data)), int64(len(data)), mime, nil
}
