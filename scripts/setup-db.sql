-- Script tạo database và user cho dự án trading-backend
-- Chạy file này bằng MySQL client (mysql -u root -p) hoặc MySQL Workbench

-- Tạo database
CREATE DATABASE IF NOT EXISTS trading CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

-- Tạo user (nếu chưa có)
CREATE USER IF NOT EXISTS 'trading'@'localhost' IDENTIFIED BY 'trading';

-- Cấp quyền cho user
GRANT ALL PRIVILEGES ON trading.* TO 'trading'@'localhost';

-- Áp dụng quyền
FLUSH PRIVILEGES;

-- Sử dụng database trading
USE trading;
