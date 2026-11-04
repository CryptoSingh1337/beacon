DELETE FROM user_metadata WHERE key = 'failed_totp_attempts';

DROP TABLE IF EXISTS user_recovery_codes;

DROP TABLE IF EXISTS user_totp;
