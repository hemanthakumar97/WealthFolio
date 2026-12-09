-- +goose Up
-- Dedicated rule for Groww redemptions (parsed as SELL by the groww_mf parser, like the
-- IndMoney BUY/SELL rules). Restore the allocation rule that 00032 had loosened: its
-- "Redemption" term also matched "Redemption in progress" and OTP emails.
UPDATE email_watch_rules
   SET subject_query = 'subject:allocated OR subject:allotted OR subject:SIP', updated_at = NOW()
 WHERE parser_type = 'groww_mf' AND name = 'Groww MF – Units Allocated';

INSERT INTO email_watch_rules (name, platform, from_email, subject_query, parser_type)
SELECT 'Groww MF – Redemption (SELL)', 'GROWW', 'noreply@groww.in', 'subject:"Redemption done"', 'groww_mf'
 WHERE NOT EXISTS (SELECT 1 FROM email_watch_rules WHERE name = 'Groww MF – Redemption (SELL)');

-- +goose Down
DELETE FROM email_watch_rules WHERE name = 'Groww MF – Redemption (SELL)';
