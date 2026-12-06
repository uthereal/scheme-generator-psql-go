CREATE TABLE auth.devices (
	id UUID PRIMARY KEY,
	user_id BIGINT REFERENCES auth.users(id),
	session_token UUID
);
