-- +goose Up
UPDATE email_watch_rules
   SET subject_query = 'subject:allocated OR subject:allotted OR subject:SIP OR subject:Redemption',
       updated_at = NOW()
 WHERE parser_type = 'groww_mf';

-- +goose Down
UPDATE email_watch_rules
   SET subject_query = 'subject:allocated OR subject:allotted OR subject:SIP',
       updated_at = NOW()
 WHERE parser_type = 'groww_mf';
