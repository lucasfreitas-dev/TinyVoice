package whatsappcloud

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"strings"
	"time"
)

const (
	defaultAPIBase    = "https://graph.facebook.com"
	defaultAPIVersion = "v22.0"
)

// ErrCustomerWindowClosed is Meta error 131047: a free-form message, including
// audio, was sent more than 24 hours after the user's last message.
var ErrCustomerWindowClosed = errors.New("outside the 24-hour customer service window")

func IsCustomerWindowClosed(err error) bool {
	return errors.Is(err, ErrCustomerWindowClosed)
}

type Client struct {
	accessToken   string
	phoneNumberID string
	apiBase       string
	apiVersion    string
	httpClient    *http.Client
}

func NewClient(accessToken, phoneNumberID, apiVersion string) *Client {
	return NewClientWithBase(accessToken, phoneNumberID, apiVersion, defaultAPIBase)
}

func NewClientWithBase(accessToken, phoneNumberID, apiVersion, apiBase string) *Client {
	if apiBase == "" {
		apiBase = defaultAPIBase
	}
	if apiVersion == "" {
		apiVersion = defaultAPIVersion
	}
	apiVersion = strings.Trim(apiVersion, "/")
	if !strings.HasPrefix(apiVersion, "v") {
		apiVersion = "v" + apiVersion
	}
	return &Client{
		accessToken:   accessToken,
		phoneNumberID: phoneNumberID,
		apiBase:       strings.TrimRight(apiBase, "/"),
		apiVersion:    apiVersion,
		httpClient:    &http.Client{Timeout: 60 * time.Second},
	}
}

type graphErrorBody struct {
	Error struct {
		Message   string `json:"message"`
		Type      string `json:"type"`
		Code      int    `json:"code"`
		FBTraceID string `json:"fbtrace_id"`
	} `json:"error"`
}

type mediaUploadResponse struct {
	ID string `json:"id"`
}

type mediaMetadata struct {
	URL      string `json:"url"`
	MimeType string `json:"mime_type"`
	ID       string `json:"id"`
}

func (c *Client) phoneURL(path string) string {
	return fmt.Sprintf("%s/%s/%s%s", c.apiBase, c.apiVersion, c.phoneNumberID, path)
}

func (c *Client) objectURL(objectID string) string {
	return fmt.Sprintf("%s/%s/%s", c.apiBase, c.apiVersion, objectID)
}

func (c *Client) UploadMedia(ctx context.Context, audio io.Reader, fileName, mimeType string) (string, error) {
	if fileName == "" {
		fileName = "voice.ogg"
	}
	mimeType = uploadMIME(mimeType, fileName)

	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	if err := w.WriteField("messaging_product", "whatsapp"); err != nil {
		return "", err
	}
	if err := w.WriteField("type", mimeType); err != nil {
		return "", err
	}
	partHeader := make(textproto.MIMEHeader)
	partHeader.Set("Content-Disposition", fmt.Sprintf(`form-data; name="file"; filename="%s"`, escapeQuotes(fileName)))
	partHeader.Set("Content-Type", mimeType)
	part, err := w.CreatePart(partHeader)
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(part, audio); err != nil {
		return "", fmt.Errorf("write media part: %w", err)
	}
	if err := w.Close(); err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.phoneURL("/media"), &body)
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", w.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+c.accessToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("upload media request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return "", readAPIError("upload media", resp)
	}

	var result mediaUploadResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("decode upload media: %w", err)
	}
	if result.ID == "" {
		return "", fmt.Errorf("upload media: missing media id")
	}
	return result.ID, nil
}

func (c *Client) SendAudioMessage(ctx context.Context, recipient, mediaID string, voice bool) error {
	payload := map[string]any{
		"messaging_product": "whatsapp",
		"recipient_type":    "individual",
		"to":                recipient,
		"type":              "audio",
		"audio": map[string]any{
			"id":    mediaID,
			"voice": voice,
		},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.phoneURL("/messages"), bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.accessToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("send audio request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return readAPIError("send audio", resp)
	}
	return nil
}

func (c *Client) SendTemplate(ctx context.Context, recipient, name, language string) error {
	if language == "" {
		language = "pt_BR"
	}
	payload := map[string]any{
		"messaging_product": "whatsapp",
		"recipient_type":    "individual",
		"to":                recipient,
		"type":              "template",
		"template": map[string]any{
			"name":     name,
			"language": map[string]string{"code": language},
		},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.phoneURL("/messages"), bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.accessToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("send template request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return readAPIError("send template", resp)
	}
	return nil
}

func (c *Client) DownloadMedia(ctx context.Context, mediaID string) ([]byte, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.objectURL(mediaID), nil)
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("Authorization", "Bearer "+c.accessToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("media metadata request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return nil, "", readAPIError("media metadata", resp)
	}

	var meta mediaMetadata
	if err := json.NewDecoder(resp.Body).Decode(&meta); err != nil {
		return nil, "", fmt.Errorf("decode media metadata: %w", err)
	}
	if meta.URL == "" {
		return nil, "", fmt.Errorf("media metadata missing url")
	}

	downloadReq, err := http.NewRequestWithContext(ctx, http.MethodGet, meta.URL, nil)
	if err != nil {
		return nil, "", err
	}
	downloadReq.Header.Set("Authorization", "Bearer "+c.accessToken)

	downloadResp, err := c.httpClient.Do(downloadReq)
	if err != nil {
		return nil, "", fmt.Errorf("download media: %w", err)
	}
	defer downloadResp.Body.Close()

	if downloadResp.StatusCode >= 300 {
		return nil, "", readAPIError("download media", downloadResp)
	}

	data, err := io.ReadAll(downloadResp.Body)
	if err != nil {
		return nil, "", fmt.Errorf("read media: %w", err)
	}

	mime := meta.MimeType
	if mime == "" {
		mime = downloadResp.Header.Get("Content-Type")
	}
	return data, mime, nil
}

func uploadMIME(mimeType, fileName string) string {
	mimeType = strings.ToLower(strings.TrimSpace(mimeType))
	name := strings.ToLower(fileName)
	if strings.Contains(mimeType, "ogg") || strings.Contains(mimeType, "opus") ||
		strings.HasSuffix(name, ".opus") || strings.HasSuffix(name, ".ogg") || mimeType == "" {
		return "audio/ogg; codecs=opus"
	}
	return mimeType
}

func IsVoiceMIME(mimeType, fileName string) bool {
	return strings.HasPrefix(uploadMIME(mimeType, fileName), "audio/ogg")
}

func readAPIError(op string, resp *http.Response) error {
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	var ge graphErrorBody
	if json.Unmarshal(b, &ge) == nil && ge.Error.Message != "" {
		if ge.Error.Code == 131047 {
			return fmt.Errorf("%s: %w (code=%d fbtrace_id=%s)", op, ErrCustomerWindowClosed, ge.Error.Code, ge.Error.FBTraceID)
		}
		return fmt.Errorf("%s failed: status=%d code=%d message=%s fbtrace_id=%s", op, resp.StatusCode, ge.Error.Code, ge.Error.Message, ge.Error.FBTraceID)
	}
	return fmt.Errorf("%s failed: status=%d body=%s", op, resp.StatusCode, string(b))
}

func escapeQuotes(s string) string {
	return strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s)
}
