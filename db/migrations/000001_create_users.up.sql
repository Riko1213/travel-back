CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
    phone_number TEXT NOT NULL UNIQUE,
    full_name TEXT NOT NULL,
    register_number TEXT UNIQUE,
    password_hash TEXT NOT NULL,
    role TEXT NOT NULL DEFAULT 'user' CHECK (role IN ('user', 'admin')),
    passport_photo_url TEXT,
    public_id TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE documents (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL,
    name TEXT,
    url TEXT NOT NULL,
    type TEXT NOT NULL,
    public_id TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE TABLE packages(
    id BIGSERIAL PRIMARY KEY,
    title_mn TEXT NOT NULL,
    title_en TEXT NOT NULL,
    title_ja TEXT NOT NULL,
    description_mn TEXT,
    description_en TEXT,
    description_ja TEXT,
    duration_days INT NOT NULL,
    duration_night INT,
    price BIGINT NOT NULL,
    currency TEXT DEFAULT 'MNT',
    image_url TEXT,
    public_id TEXT,
    destination TEXT NOT NULL CHECK (destination IN ('japan','mongolia')),
    included_mn TEXT[],
    included_en TEXT[],
    included_ja TEXT[],
    start_date DATE NOT NULL,
    end_date DATE NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE booking (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL,
    package_id BIGINT NOT NULL,
    travel_date DATE NOT NULL,
    num_travelers INT NOT NULL,
    total_amount BIGINT NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'confirmed', 'cancelled', 'completed')),
    payment_status TEXT NOT NULL DEFAULT 'pending' CHECK (payment_status IN ('pending', 'paid', 'cancelled')),
    payment_method TEXT CHECK (payment_method IN ('bank_transfer', 'cash', 'card', 'qpay')),
    payment_note TEXT,
    payment_verified_at TIMESTAMPTZ,
    payment_verified_by BIGINT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE visas (
    id BIGSERIAL PRIMARY KEY,
    label_mn TEXT NOT NULL,
    label_en TEXT NOT NULL,
    label_ja TEXT NOT NULL,
    description_mn TEXT NOT NULL,
    description_en TEXT NOT NULL,
    description_ja TEXT NOT NULL,
    duration TEXT NOT NULL,
    processing_mn TEXT NOT NULL,
    processing_en TEXT NOT NULL,
    processing_ja TEXT NOT NULL,
    image_url TEXT,
    public_id TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE visa_groups (
    id BIGSERIAL PRIMARY KEY,
    visa_id BIGINT NOT NULL,
    name_mn TEXT NOT NULL,
    name_en TEXT NOT NULL,
    name_ja TEXT NOT NULL,
    docs_mn TEXT[],
    docs_en TEXT[],
    docs_ja TEXT[],
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE visa_applications (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL,
    visa_id BIGINT NOT NULL,
    visa_group_id BIGINT NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'processing', 'approved', 'rejected')),
    full_name TEXT,
    passport_number TEXT NOT NULL,
    birth_date DATE,
    phone_number TEXT,
    travel_date DATE,
    notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE packages_history(
    id BIGSERIAL PRIMARY KEY,
    package_id BIGINT NOT NULL,
    start_date DATE NOT NULL,
    end_date DATE NOT NULL,
    tourist_count INT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
)