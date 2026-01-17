
-- +migrate Up
INSERT INTO gifts (
    id,
    name,
    image_url,
    description,
    price,
    rating,
    created_at,
    updated_at
) VALUES
(
    'c3b9b0c6-8d64-4c5e-9c35-1b29c3a8c1a1',
    'Coffee Voucher',
    'https://example.com/images/coffee.png',
    'Voucher coffee shop senilai 50k',
    50000,
    0,
    CURRENT_TIMESTAMP,
    CURRENT_TIMESTAMP
),
(
    'f2d1cbb2-2e6f-4c74-9e72-0a0f64a4b8c2',
    'Movie Ticket',
    'https://example.com/images/movie.png',
    'Tiket bioskop semua film',
    75000,
    0,
    CURRENT_TIMESTAMP,
    CURRENT_TIMESTAMP
),
(
    '9a4f6b3e-4b91-4e6c-9e2a-6d9b0f4c7a31',
    'E-Wallet Balance',
    'https://example.com/images/ewallet.png',
    'Saldo e-wallet 100k',
    100000,
    0,
    CURRENT_TIMESTAMP,
    CURRENT_TIMESTAMP
),
(
    '3d7c9e2a-1b64-4a93-8c4d-6e5b2a1f9d87',
    'Shopping Voucher',
    'https://example.com/images/shopping.png',
    'Voucher belanja online',
    150000,
    0,
    CURRENT_TIMESTAMP,
    CURRENT_TIMESTAMP
),
(
    '6a2f8b1e-0d5c-4a67-9e34-8b9d6c3f1e52',
    'Game Top Up',
    'https://example.com/images/game.png',
    'Top up game 200 diamonds',
    60000,
    0,
    CURRENT_TIMESTAMP,
    CURRENT_TIMESTAMP
),
(
    'b1f6c9e4-3a52-4d7b-8e91-2c4f0a6d9b83',
    'Music Subscription',
    'https://example.com/images/music.png',
    'Langganan musik 1 bulan',
    49000,
    0,
    CURRENT_TIMESTAMP,
    CURRENT_TIMESTAMP
),
(
    'e5a2c1f7-9d3b-4a68-8f91-6c0e2b4a9d15',
    'Food Delivery Voucher',
    'https://example.com/images/food.png',
    'Voucher pesan makanan',
    80000,
    0,
    CURRENT_TIMESTAMP,
    CURRENT_TIMESTAMP
),
(
    '8c9d7a1f-6b2e-4c3a-9f15-0e4b8a6d2c91',
    'Online Course',
    'https://example.com/images/course.png',
    'Akses course online premium',
    200000,
    0,
    CURRENT_TIMESTAMP,
    CURRENT_TIMESTAMP
),
(
    '4b8c1a9e-7d2f-4c6a-9e35-0b5f6d3a2c17',
    'Streaming Subscription',
    'https://example.com/images/streaming.png',
    'Langganan streaming 1 bulan',
    59000,
    0,
    CURRENT_TIMESTAMP,
    CURRENT_TIMESTAMP
),
(
    '0a9c6d2f-4b7e-4c31-8e95-1b3f2a6d9c48',
    'Fitness Membership',
    'https://example.com/images/fitness.png',
    'Keanggotaan gym 1 bulan',
    250000,
    0,
    CURRENT_TIMESTAMP,
    CURRENT_TIMESTAMP
);

