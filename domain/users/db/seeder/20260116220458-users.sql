
-- +migrate Up
INSERT INTO users (
    id,
    name,
    email,
    password,
    created_at,
    updated_at
) VALUES (
    'bab3aa3f-a474-4fcf-b0e6-9e90e835839c',
    'Afif Musyayyidin',
    'afif@google.com',
    '$2a$10$aDdmX7QCCkvB9CFJiMYXluq153ZVRTzkodUkmvVIJt/zzSDZ7RU82',
    CURRENT_TIMESTAMP,
    CURRENT_TIMESTAMP
);
