INSERT INTO mahasiswa_users (
    id,
    nim,
    name,
    email,
    angkatan,
    prodi,
    whatsapp,
    "lineId",
    created_at,
    updated_at
) VALUES (
    gen_random_uuid(),
    '13522001',
    'Akira Manchester',
    'akira.manchester@example.com',
    2022,
    'Informatika',
    '081234567890',
    'akira_line',
    NOW(),
    NOW()
);


INSERT INTO mahasiswa_users (
    id,
    nim,
    name,
    email,
    angkatan,
    prodi,
    whatsapp,
    "lineId",
    created_at,
    updated_at,
    deleted_at
)
VALUES (
    '550e8400-e29b-41d4-a716-446655440000',
    '00000012345',
    'John Doe',
    'dymsrendy@gmail.com',
    2023,
    'Computer Science',
    '+6281234567890',
    'johndoe_line',
    NOW(),
    NOW(),
    NULL
);