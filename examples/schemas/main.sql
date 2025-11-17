-- ユーザー情報テーブル
CREATE TABLE users (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    email VARCHAR(255) NOT NULL COMMENT 'メールアドレス',
    username VARCHAR(100) NOT NULL COMMENT 'ユーザー名',
    password_hash VARCHAR(255) NOT NULL COMMENT 'パスワードハッシュ',
    status ENUM('active', 'inactive', 'suspended') NOT NULL DEFAULT 'active' COMMENT 'ユーザーステータス',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '作成日時',
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新日時',
    UNIQUE KEY uq_users_email (email),
    UNIQUE KEY uq_users_username (username),
    KEY idx_users_status (status),
    KEY idx_users_created_at (created_at)
) COMMENT='ユーザー情報';

-- プロフィール情報テーブル
CREATE TABLE user_profiles (
    user_id BIGINT PRIMARY KEY COMMENT 'ユーザーID',
    display_name VARCHAR(200) COMMENT '表示名',
    bio TEXT COMMENT '自己紹介',
    avatar_url VARCHAR(500) COMMENT 'アバター画像URL',
    website_url VARCHAR(500) COMMENT 'ウェブサイトURL',
    location VARCHAR(200) COMMENT '所在地',
    birthday DATE COMMENT '誕生日',
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新日時'
) COMMENT='ユーザープロフィール';

-- 投稿テーブル
CREATE TABLE posts (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    user_id BIGINT NOT NULL COMMENT '投稿者ユーザーID',
    title VARCHAR(255) NOT NULL COMMENT '投稿タイトル',
    content TEXT NOT NULL COMMENT '投稿内容',
    status ENUM('draft', 'published', 'archived') NOT NULL DEFAULT 'draft' COMMENT '公開ステータス',
    published_at TIMESTAMP COMMENT '公開日時',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '作成日時',
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新日時',
    KEY idx_posts_user_id (user_id),
    KEY idx_posts_status (status),
    KEY idx_posts_published_at (published_at),
    KEY idx_posts_created_at (created_at)
) COMMENT='投稿情報';
