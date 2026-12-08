INSERT INTO category (id, name, sort_order) VALUES
    (1, 'Salsas', 1),
    (2, 'Empaques', 2),
    (3, 'Hielo', 3),
    (4, 'Abarrotes', 4);

INSERT INTO product (id, category_id, barcode, name, short_name, price, icon, tone) VALUES
    (1, 1, '7701001', 'Salsa BBQ 1000g', 'Salsa BBQ', 12000, 'bottle', 'amber'),
    (2, 1, '7701002', 'Salsa de tomate 1000g', 'Salsa tomate', 10500, 'bottle', 'rose'),
    (3, 1, '7701003', 'Mayonesa 1000g', 'Mayonesa', 13500, 'bottle', 'yellow'),
    (4, 2, '7702001', 'Envase desechable x50', 'Envase x50', 18000, 'box', 'sky'),
    (5, 2, '7702002', 'Tapas x50', 'Tapas x50', 4500, 'lid', 'sky'),
    (6, 2, '7702003', 'Bolsa camiseta x100', 'Bolsas x100', 9500, 'bag', 'slate'),
    (7, 2, '7702004', 'Vasos 7 oz x50', 'Vasos x50', 6000, 'cup', 'teal'),
    (8, 2, '7702005', 'Guantes x100', 'Guantes', 8500, 'glove', 'violet'),
    (9, 3, '7703001', 'Hielo en cubos 3kg', 'Hielo 3kg', 4000, 'snow', 'cyan'),
    (10, 4, '7704001', 'Aceite vegetal 3L', 'Aceite 3L', 32000, 'drop', 'amber'),
    (11, 4, '7704002', 'Sal refinada 1kg', 'Sal 1kg', 2500, 'shaker', 'stone'),
    (12, 4, '7704003', 'Azúcar 2.5kg', 'Azúcar', 9800, 'shaker', 'lime');

INSERT INTO product_suggestion (product_id, suggested_product_id, sort_order) VALUES
    (1, 5, 0), (1, 4, 1), (1, 8, 2),
    (2, 5, 0), (2, 4, 1),
    (3, 5, 0), (3, 4, 1),
    (4, 5, 0), (4, 8, 1),
    (5, 4, 0),
    (6, 9, 0),
    (7, 9, 0), (7, 6, 1),
    (9, 6, 0), (9, 7, 1),
    (10, 11, 0), (10, 12, 1),
    (11, 12, 0),
    (12, 11, 0);

INSERT INTO register (id, name) VALUES
    (1, 'Caja 01'),
    (2, 'Caja 02');

INSERT INTO cashier (id, name, initials) VALUES
    (1, 'Juan P.', 'JP');

INSERT INTO cash_movement_category (id, type, name) VALUES
    (1, 'in', 'Ajuste de sencillo'),
    (2, 'in', 'Abono de cliente'),
    (3, 'in', 'Reintegro'),
    (4, 'in', 'Otro ingreso'),
    (5, 'out', 'Pago a proveedor'),
    (6, 'out', 'Gastos de aseo'),
    (7, 'out', 'Transporte'),
    (8, 'out', 'Retiro parcial'),
    (9, 'out', 'Otro egreso');
