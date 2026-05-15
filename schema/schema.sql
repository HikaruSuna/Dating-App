CREATE EXTENSION IF NOT EXISTS "uuid-ossp"; -- UUIDを使うための拡張機能

CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    email VARCHAR(255) UNIQUE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE EXTENSION IF NOT EXISTS postgis; -- 位置情報を扱うための拡張機能

CREATE TABLE profiles (
    user_id UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    nickname VARCHAR(50) NOT NULL,
    bio TEXT,
    gender VARCHAR(10),
    birth_date DATE,
    profile_image_url VARCHAR(255),
    location GEOGRAPHY(Point, 4326), -- 緯度経度を保存するPostGISの型
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 位置情報検索を爆速にするための空間インデックス
CREATE INDEX profiles_location_idx ON profiles USING GIST (location);

CREATE TABLE likes (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    from_user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    to_user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    
    -- 同じ人に何度もいいねできないようにする制約
    UNIQUE (from_user_id, to_user_id)
);

CREATE INDEX likes_to_user_id_idx ON likes(to_user_id);

CREATE TABLE likes (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    from_user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    to_user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    
    -- 同じ人に何度もいいねできないようにする制約
    UNIQUE (from_user_id, to_user_id)
);

CREATE INDEX likes_to_user_id_idx ON likes(to_user_id);

-- 5. ワンタイムパスワード一時保存テーブル
CREATE TABLE auth_otps (
    email VARCHAR(255) PRIMARY KEY,
    code VARCHAR(6) NOT NULL,
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);