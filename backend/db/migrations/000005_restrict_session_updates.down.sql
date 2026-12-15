CREATE POLICY auth_sessions_update_self ON auth_sessions
    FOR UPDATE
    USING (user_id = app_current_user_id())
    WITH CHECK (user_id = app_current_user_id());
