-- Insert a category
INSERT INTO categories (id, name) VALUES ('884e9184-e918-4e91-84e9-184e9184e918', 'Electronics');

-- Insert products with different prices and brands
INSERT INTO products (name, description, price, stock_qty, category_id, brand, attributes) 
VALUES 
('Gaming Mouse', 'High precision wireless mouse', 59.99, 100, '884e9184-e918-4e91-84e9-184e9184e918', 'Logitech', '{"color": "black", "dpi": 16000}'),
('Mechanical Keyboard', 'RGB backlit mechanical keyboard', 129.50, 50, '884e9184-e918-4e91-84e9-184e9184e918', 'Razer', '{"switches": "blue"}'),
('Office Chair', 'Ergonomic office chair', 299.00, 10, NULL, 'IKEA', '{"material": "fabric"}');