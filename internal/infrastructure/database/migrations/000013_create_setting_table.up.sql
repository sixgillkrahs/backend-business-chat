DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'language_code') THEN
        CREATE TYPE language_code AS ENUM ('vi', 'en');
    END IF;
END $$;

CREATE TABLE IF NOT EXISTS settings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    website_title VARCHAR(100) NOT NULL,
    website_description VARCHAR(255),
    is_maintenance BOOLEAN NOT NULL DEFAULT false,
    maintenance_message TEXT,
    is_default BOOLEAN NOT NULL DEFAULT false,
    allow_registration BOOLEAN NOT NULL DEFAULT true,
    logo_url VARCHAR(255),
    favicon_url VARCHAR(255),
    default_language language_code NOT NULL DEFAULT 'vi',
    timezone VARCHAR(50) NOT NULL DEFAULT 'Asia/Ho_Chi_Minh',
    support_email VARCHAR(100),
    support_phone VARCHAR(20),
    is_deleted BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    created_by VARCHAR(50) DEFAULT 'system',
    updated_by VARCHAR(50) DEFAULT 'system',
    deleted_by VARCHAR(50),
    deleted_at TIMESTAMP WITH TIME ZONE
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_settings_single_default
ON settings (is_default)
WHERE is_default = true AND is_deleted = false;