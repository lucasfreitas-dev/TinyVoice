UPDATE messages SET status = 'PENDING' WHERE status = 'AWAITING_REPLY';

ALTER TABLE messages DROP CONSTRAINT IF EXISTS messages_status_check;

ALTER TABLE messages
    ADD CONSTRAINT messages_status_check
    CHECK (status IN ('PENDING', 'PROCESSING', 'SENT', 'AVAILABLE', 'PLAYED', 'FAILED'));
