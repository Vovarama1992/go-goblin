CREATE TYPE offer_type AS ENUM ('BUY', 'SELL');
CREATE TYPE offer_status AS ENUM ('ACTIVE', 'CANCELLED');
CREATE TYPE deal_status AS ENUM ('CREATED', 'PAID', 'CONFIRMED', 'CANCELLED', 'DISPUTE');
CREATE TYPE transaction_type AS ENUM ('INTERNAL', 'EXTERNAL_OUTGOING', 'EXTERNAL_INCOMING');
CREATE TYPE transaction_status AS ENUM ('PENDING', 'COMPLETED', 'FAILED');

CREATE TABLE "User" (
    id SERIAL PRIMARY KEY,
    email TEXT UNIQUE NOT NULL,
    password TEXT NOT NULL,
    name TEXT DEFAULT 'User',
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE "Wallet" (
    id SERIAL PRIMARY KEY,
    user_id INT REFERENCES "User"(id) ON DELETE CASCADE,
    address TEXT NOT NULL,
    private_key TEXT,
    blockchain TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP
);

CREATE TABLE "WalletBalance" (
    id SERIAL PRIMARY KEY,
    wallet_id INT NOT NULL REFERENCES "Wallet"(id) ON DELETE CASCADE,
    currency TEXT NOT NULL,
    balance DOUBLE PRECISION NOT NULL,
    frozen DOUBLE PRECISION DEFAULT 0,
    updated_at TIMESTAMP
);

CREATE TABLE "Transaction" (
    id SERIAL PRIMARY KEY,
    type transaction_type NOT NULL,
    currency TEXT NOT NULL,
    amount DOUBLE PRECISION NOT NULL,
    from_wallet_id INT REFERENCES "Wallet"(id) ON DELETE CASCADE,
    to_wallet_id INT REFERENCES "Wallet"(id) ON DELETE CASCADE,
    external_address TEXT,
    status transaction_status DEFAULT 'PENDING',
    created_at TIMESTAMP DEFAULT NOW(),
    tx_hash TEXT,
    updated_at TIMESTAMP
);

CREATE INDEX idx_transaction_from_wallet_id ON "Transaction"(from_wallet_id);
CREATE INDEX idx_transaction_to_wallet_id ON "Transaction"(to_wallet_id);
CREATE INDEX idx_transaction_currency ON "Transaction"(currency);

CREATE TABLE "Offer" (
    id SERIAL PRIMARY KEY,
    user_id INT NOT NULL REFERENCES "User"(id) ON DELETE CASCADE,
    type offer_type NOT NULL,
    amount DOUBLE PRECISION NOT NULL,
    price DOUBLE PRECISION NOT NULL,
    currency TEXT NOT NULL,
    status offer_status DEFAULT 'ACTIVE',
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE "PaymentMethod" (
    id SERIAL PRIMARY KEY,
    name TEXT UNIQUE NOT NULL
);

CREATE TABLE "OfferPayment" (
    id SERIAL PRIMARY KEY,
    offer_id INT NOT NULL REFERENCES "Offer"(id) ON DELETE CASCADE,
    payment_method_id INT NOT NULL REFERENCES "PaymentMethod"(id) ON DELETE CASCADE,
    UNIQUE(offer_id, payment_method_id)
);

CREATE TABLE "Deal" (
    id SERIAL PRIMARY KEY,
    offer_id INT UNIQUE NOT NULL REFERENCES "Offer"(id) ON DELETE CASCADE,
    responder_id INT NOT NULL REFERENCES "User"(id) ON DELETE CASCADE,
    status deal_status DEFAULT 'CREATED',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP
);