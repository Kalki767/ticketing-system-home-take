CREATE TABLE organizer_profiles (
    user_id           UUID PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    organization_name TEXT NOT NULL,
    phone             TEXT NOT NULL DEFAULT ''
);
