INSERT OR IGNORE INTO role (id, name) VALUES (1, 'Cajero jefe');

INSERT OR IGNORE INTO role_permission (role_id, permission_id)
SELECT 1, id FROM permission;

INSERT OR IGNORE INTO user (id, role_id, document_number, full_name, pin_hash) VALUES
    (1, 1, '1000000001', 'Juan Pérez Gómez', '$2a$10$26DKBO0HDuGDX9.miahlTeb5.7EfU8mVpsC9Dkj7SlUBQcS5KTaAy');
