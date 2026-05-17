ALTER TABLE users
ADD CONSTRAINT users_balance_nonnegative CHECK (balance >= 0);
