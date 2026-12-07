# WhatsApp Cloud API (official Meta)

TinyVoice can deliver voice notes through Meta's WhatsApp Cloud API in addition to Evolution and Telegram. Official WhatsApp uses the channel `whatsapp_cloud`. Existing Evolution conversations stay on `whatsapp` and keep working.

The API code, webhook, and worker are in this repo. The Meta account, phone number, token, and webhook subscription are created in Meta's consoles. This page is that console checklist.

## What you need before starting

- A Meta account that can open [developers.facebook.com](https://developers.facebook.com/).
- A [Meta Business Portfolio](https://business.facebook.com/) (Business Manager). Personal Facebook login is not enough for a permanent token.
- A phone number that is **not** currently registered on the WhatsApp mobile app or WhatsApp Business app. Meta takes over that number. Use a spare SIM or a number you can receive SMS or a voice call on.
- HTTPS on TinyVoice. `TINYVOICE_PUBLIC_URL` must be `https://...` with a certificate Meta can validate. Caddy in `deploy/Caddyfile.prod` already proxies `/api/*` to the API, so no Caddy change is required.

## 1. Create the app

1. Open [developers.facebook.com/apps](https://developers.facebook.com/apps/) and create an app.
2. Use case: **Other**, then type **Business**.
3. On the app dashboard, add the **WhatsApp** product.
4. The **API Setup** screen shows a temporary access token, a test phone number, and a **Phone number ID**. The temporary token expires in about 24 hours. Use it only for the first test (step 7). Production uses a system-user token (step 5).

Copy these values while you are on API Setup. They are different IDs:

| Value | Where it goes | What it is not |
| --- | --- | --- |
| Phone number ID | `WHATSAPP_CLOUD_PHONE_NUMBER_ID` | Not the display number, not the WABA ID |
| Temporary access token | `WHATSAPP_CLOUD_ACCESS_TOKEN` for a short test | Not the app secret |
| WhatsApp Business Account ID | keep it; you need it when assigning the system user | Not sent to TinyVoice |

## 2. App secret and verify token

1. App dashboard → **App settings** → **Basic** → **App secret** → Show. This is `WHATSAPP_CLOUD_APP_SECRET`. Meta signs every webhook with it (`X-Hub-Signature-256`).
2. On the TinyVoice host, generate the verify token Meta will send back during webhook setup:

```bash
openssl rand -hex 32
```

That value is `WHATSAPP_CLOUD_VERIFY_TOKEN`. You type the same string into Meta in step 6.

## 3. Add the number to the WhatsApp Business Account

Still under **WhatsApp** → **API Setup** (or [WhatsApp Manager](https://business.facebook.com/wa/manage/home/)):

1. **Add phone number**.
2. Enter the display name parents will see. Meta reviews the display name; a personal name is often rejected. A family or household name is safer.
3. Choose SMS or voice for the verification code and enter the code.
4. Copy the new **Phone number ID** into `WHATSAPP_CLOUD_PHONE_NUMBER_ID`.

Until the display name is approved, the number can still be used for testing with recipients you add in the dashboard. Cloud API messaging to arbitrary customers requires **business verification** in Business Settings → Security Center. Start that early; it can take a few days and asks for a legal business document.

## 4. Permanent token (system user)

Do this before relying on the integration. Temporary tokens die overnight and outbound sends start failing.

1. [business.facebook.com](https://business.facebook.com/) → **Settings** (gear) → **Users** → **System users**.
2. Add a system user, role **Admin**.
3. **Add assets**:
   - Your app, full control.
   - Your WhatsApp account, full control.
4. **Generate token**. Select the app. Expiration: **Never** (or 60 days if your business policy forbids never; then you must rotate `WHATSAPP_CLOUD_ACCESS_TOKEN` before it expires).
5. Permissions:
   - `whatsapp_business_messaging`
   - `whatsapp_business_management`
6. Copy the token once. Meta will not show it again. This is `WHATSAPP_CLOUD_ACCESS_TOKEN`.

## 5. Configure TinyVoice

In `.env`:

```bash
WHATSAPP_CLOUD_ACCESS_TOKEN=<system user token>
WHATSAPP_CLOUD_PHONE_NUMBER_ID=<phone number id>
WHATSAPP_CLOUD_APP_SECRET=<app secret>
WHATSAPP_CLOUD_VERIFY_TOKEN=<the hex string from step 2>
WHATSAPP_CLOUD_API_VERSION=v22.0
TINYVOICE_PUBLIC_URL=https://tinyvoice.example.com
```

`v22.0` is the default Graph API version this build calls. If Meta returns an "unsupported version" error, set `WHATSAPP_CLOUD_API_VERSION` to the version shown in your app's API Setup screen (for example `v23.0`) and recreate the API container.

Restart so the process picks up the variables:

```bash
cd deploy
docker compose --env-file ../.env -f docker-compose.yml -f docker-compose.prod.yml up -d tinyvoice-api
```

Logs should include `whatsapp_cloud_enabled` with the phone number id.

Create the conversation and bind the device. The recipient is the parent's personal WhatsApp number, country code first, digits only. The CLI strips spaces, plus signs, and punctuation.

```bash
docker compose --env-file ../.env exec tinyvoice-api \
  tinyvoice conversation create --name "Family" --channel whatsapp_cloud --recipient "5511999999999"

docker compose --env-file ../.env exec tinyvoice-api \
  tinyvoice device bind --device <device-id> --conversation <conversation-id>
```

A device can be bound to an Evolution conversation and a Cloud conversation at the same time. Outbound audio is sent on the conversation you bind.

## 6. Subscribe the webhook in Meta

1. App dashboard → **WhatsApp** → **Configuration** (or **API Setup** → Webhook).
2. Callback URL: `https://tinyvoice.example.com/api/v1/webhooks/whatsapp`
3. Verify token: the same string as `WHATSAPP_CLOUD_VERIFY_TOKEN`.
4. Click **Verify and save**. Meta sends `GET /api/v1/webhooks/whatsapp?hub.mode=subscribe&hub.verify_token=...&hub.challenge=...`. TinyVoice echoes the challenge. A failure here means the URL is not public HTTPS, the API container does not have the verify token, or the token does not match.
5. Under **Webhook fields**, subscribe to **messages**. Leave the other fields off.

That subscription is per app. Also confirm the app is subscribed to the WhatsApp Business Account (WhatsApp Manager → the account → **Linked apps**, or the Configuration page's "subscribe" action). Without that, the callback URL verifies and then no messages arrive.

## 7. First test

Meta will not deliver inbound messages from numbers that are not allowed, and a test number only messages numbers listed as recipients.

1. App dashboard → **WhatsApp** → **API Setup** → **To** → add the parent's WhatsApp number and have them accept the confirmation on their phone.
2. From the parent's phone, send a voice note to the business number. Within a few seconds the device LED should turn green.
3. Hold the device button, record, release. The parent should receive a voice note.

If the parent sends text, a button tap, or a photo, the API answers `200` and does not store that message on the device. A text message or a button tap does open the 24-hour window, and any voice note that was waiting is sent. Only `audio` messages are stored for the device. Status callbacks are ignored.

Watch the API log:

```bash
docker compose --env-file ../.env logs -f tinyvoice-api | grep -E "whatsapp_cloud|message_received|webhook_no_device"
```

`webhook_no_device` means the sender's number does not match a `whatsapp_cloud` conversation. The log line includes `recipient`. Create the conversation with that exact number and ask the parent to send the voice note again.

## 24-hour window and the notice template

Cloud API lets a business send a voice note only within **24 hours after the parent last messaged or called the business number**. Outside that window Meta rejects the audio with error `131047`. A template cannot carry the recording itself. Template headers are text, image, video, or document.

When `WHATSAPP_CLOUD_TEMPLATE_NAME` is set, TinyVoice does this instead of failing the recording:

1. The worker tries to send the voice note.
2. If Meta returns `131047`, TinyVoice sends the approved template once to that parent.
3. The recording stays in status `AWAITING_REPLY`, together with any other voice notes already queued for that conversation. The worker does not send a second template while one is already waiting.
4. When the parent taps the button, or sends any message (text, audio, photo), Meta opens a new 24-hour window. The webhook releases the waiting recordings and the worker sends them as voice notes.

Inbound audio from the parent to the device does not have this limit. If the template name is empty, behavior stays as a retry and then `FAILED`.

The template is a Meta charge on delivery. For a Brazilian number that is about R$ 0.035 when Meta keeps it as utility, or about R$ 0.322 if Meta reclassifies it as marketing. The voice note that follows is a service message: the first 1,000 service messages per business number each month are free, then the same utility rate. See [Meta's pricing page](https://developers.facebook.com/documentation/business-messaging/whatsapp/pricing). Rates change on the first day of a quarter.

### Create the template in Meta

Do this in WhatsApp Manager before setting the env var. The name and language code must match the env vars character for character.

1. Open [WhatsApp Manager](https://business.facebook.com/wa/manage/message-templates/) → **Message templates** → **Create template**.
2. Category: **Utility**. Meta reviews this and may move it to Marketing if the text looks like a promotion or a generic re-engagement. Keep the text as a notice that a recording the parent already expects is waiting.
3. Name: `tinyvoice_new_message`
4. Language: **Portuguese (BR)**. The API language code is `pt_BR`.
5. Header: none. Do not add an image, video, document, or variables. The send payload is only the name and the language, so a variable in the body would make the send fail.
6. Body, paste exactly:

```
Tem um recado de voz novo. Toque em Ouvir para receber o áudio aqui.
```

7. Buttons: **Quick reply**, one button, label `Ouvir`. No URL button and no phone button.
8. Submit and wait until the status is **Approved**. Pending or rejected templates cannot be sent. If Meta rejects it, shorten the text or remove anything that sounds promotional, then submit again. If they approve it as Marketing, it still works; the price is the marketing rate.

Then in `.env`:

```bash
WHATSAPP_CLOUD_TEMPLATE_NAME=tinyvoice_new_message
WHATSAPP_CLOUD_TEMPLATE_LANG=pt_BR
```

Restart `tinyvoice-api`. The startup log `whatsapp_cloud_enabled` includes the template name. Leave `WHATSAPP_CLOUD_TEMPLATE_NAME` empty until the template is approved. A name that Meta does not know makes the voice note retry and then fail.

To confirm: leave the window closed (or use a parent who has not messaged in 24 hours), record on the device, and check that the parent receives the template and not an error in the logs. Tap **Ouvir**. The voice note should arrive without another template. A second recording while the first is still waiting does not send a second template; one tap releases both.

## Production checklist

- Business verification approved.
- Display name approved.
- System-user token in `WHATSAPP_CLOUD_ACCESS_TOKEN`, not the 24-hour temporary token.
- App secret set, so unsigned webhook posts are rejected.
- Webhook field `messages` subscribed, and the app subscribed to the WABA.
- The number removed from the WhatsApp app on any phone. If it stays logged in on a phone, Cloud API registration fails or drops.
- Payment method added in WhatsApp Manager if you leave the free test tier. Conversation pricing is billed by Meta, not by TinyVoice. Check current rates in WhatsApp Manager → **Insights** / billing, because Meta changes them.

## Values TinyVoice reads

| Variable | Required | Purpose |
| --- | --- | --- |
| `WHATSAPP_CLOUD_ACCESS_TOKEN` | yes | Bearer token for send and media download |
| `WHATSAPP_CLOUD_PHONE_NUMBER_ID` | yes | Which business number sends and which webhook events are accepted |
| `WHATSAPP_CLOUD_APP_SECRET` | yes in production | HMAC check of `X-Hub-Signature-256` |
| `WHATSAPP_CLOUD_VERIFY_TOKEN` | yes | Answer Meta's webhook setup GET |
| `WHATSAPP_CLOUD_API_VERSION` | no | Graph version, default `v22.0` |
| `WHATSAPP_CLOUD_TEMPLATE_NAME` | no | Approved template sent when the 24-hour window is closed. Empty disables it |
| `WHATSAPP_CLOUD_TEMPLATE_LANG` | no | Template language code, default `pt_BR` |
| `TINYVOICE_PUBLIC_URL` | yes | Public HTTPS origin Meta calls |

The channel is enabled only when both the access token and the phone number id are set. Clearing the token disables Cloud API without affecting Evolution or Telegram.
