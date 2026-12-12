CREATE OR REPLACE FUNCTION auth.touch_user_noop(
	user_id BIGINT
) RETURNS VOID AS $$
BEGIN
	PERFORM 1 FROM auth.users WHERE id = user_id;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION auth.count_user_devices(
	target_user_id BIGINT
) RETURNS BIGINT AS $$
	SELECT COUNT(*)::BIGINT FROM auth.devices WHERE user_id = target_user_id;
$$ LANGUAGE sql;

CREATE OR REPLACE FUNCTION auth.noop_trigger() RETURNS TRIGGER AS $$
BEGIN
	RETURN NEW;
END;
$$ LANGUAGE plpgsql;
