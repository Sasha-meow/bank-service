CREATE EXTENSION IF NOT EXISTS pgcrypto;

-- Таблица пользователей
CREATE TABLE IF NOT EXISTS users
(
    id            BIGSERIAL PRIMARY KEY,
    email         VARCHAR(255) NOT NULL UNIQUE,
    username      VARCHAR(100) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    role          VARCHAR(20) DEFAULT 'USER',
    created_at    TIMESTAMP   DEFAULT CURRENT_TIMESTAMP
);


-- Таблица счетов
CREATE TABLE IF NOT EXISTS accounts
(
    id             BIGSERIAL PRIMARY KEY,
    user_id        BIGINT      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    account_number VARCHAR(20) NOT NULL UNIQUE,
    balance        DECIMAL(15, 2) DEFAULT 0.00,
    currency       VARCHAR(3)     DEFAULT 'RUB',
    created_at     TIMESTAMP      DEFAULT CURRENT_TIMESTAMP
);

-- Таблица карт
CREATE TABLE IF NOT EXISTS cards
(
    id                    BIGSERIAL PRIMARY KEY,
    account_id            BIGINT       NOT NULL REFERENCES accounts (id) ON DELETE CASCADE,
    card_last4            VARCHAR(4)   NOT NULL,
    -- PGP шифрование
    card_number_encrypted TEXT         NOT NULL,
    card_expiry_encrypted TEXT         NOT NULL,
    -- HMAC для целостности
    card_number_hmac      VARCHAR(64)  NOT NULL,
    card_expiry_hmac      VARCHAR(64)  NOT NULL,
    -- bcrypt для CVV
    cvv_hash              VARCHAR(255) NOT NULL,
    is_active             BOOLEAN   DEFAULT TRUE,
    created_at            TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Таблица транзакций
CREATE TABLE IF NOT EXISTS transactions
(
    id              BIGSERIAL PRIMARY KEY,
    from_account_id BIGINT REFERENCES accounts (id),
    to_account_id   BIGINT REFERENCES accounts (id),
    amount          DECIMAL(15, 2) NOT NULL CHECK (amount > 0),
    type            VARCHAR(50)    NOT NULL,
    status          VARCHAR(50) DEFAULT 'completed',
    description     TEXT,
    created_at      TIMESTAMP   DEFAULT CURRENT_TIMESTAMP
);

-- Кредиты
CREATE TABLE IF NOT EXISTS credits
(
    id              BIGSERIAL PRIMARY KEY,
    account_id      BIGINT         NOT NULL REFERENCES accounts (id) ON DELETE CASCADE,
    amount          DECIMAL(15, 2) NOT NULL CHECK (amount > 0),
    remaining       DECIMAL(15, 2) NOT NULL CHECK (remaining >= 0),
    rate            DECIMAL(5, 2)  NOT NULL,
    term_months     INT            NOT NULL CHECK (term_months > 0),
    monthly_payment DECIMAL(15, 2) NOT NULL,
    status          VARCHAR(50) DEFAULT 'active',
    issued_at       TIMESTAMP   DEFAULT CURRENT_TIMESTAMP
);

-- График платежей
CREATE TABLE IF NOT EXISTS payment_schedules
(
    id          BIGSERIAL PRIMARY KEY,
    credit_id   BIGINT         NOT NULL REFERENCES credits (id) ON DELETE CASCADE,
    due_date    DATE           NOT NULL,
    amount      DECIMAL(15, 2) NOT NULL CHECK (amount > 0),
    paid_amount DECIMAL(15, 2) DEFAULT 0.00 CHECK (paid_amount >= 0),
    status      VARCHAR(50)    DEFAULT 'pending',
    paid_at     TIMESTAMP,
    created_at  TIMESTAMP      DEFAULT CURRENT_TIMESTAMP
);
