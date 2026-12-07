DELETE FROM conversations WHERE channel = 'whatsapp_cloud';

ALTER TABLE conversations DROP CONSTRAINT IF EXISTS conversations_channel_check;

ALTER TABLE conversations
    ADD CONSTRAINT conversations_channel_check
    CHECK (channel IN ('whatsapp', 'telegram'));
