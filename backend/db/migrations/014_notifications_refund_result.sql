ALTER TABLE notifications DROP CONSTRAINT IF EXISTS notifications_result_check;
ALTER TABLE notifications ADD CONSTRAINT notifications_result_check CHECK (result IN ('win', 'loss', 'refund'));
