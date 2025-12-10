-- Seed users (using Unix timestamps in milliseconds)
INSERT INTO users (id, name, email, created_at, updated_at) VALUES
('harshit-1', 'Harshit', 'harshit@settlex.com', UNIX_TIMESTAMP() * 1000, UNIX_TIMESTAMP() * 1000),
('rupansh-1', 'Rupansh', 'rupansh@settlex.com', UNIX_TIMESTAMP() * 1000, UNIX_TIMESTAMP() * 1000),
('prashant-1', 'Prashant', 'prashant@settlex.com', UNIX_TIMESTAMP() * 1000, UNIX_TIMESTAMP() * 1000),
('arundhati-1', 'Arundhati', 'arundhati@settlex.com', UNIX_TIMESTAMP() * 1000, UNIX_TIMESTAMP() * 1000),
('vishal-1', 'Vishal', 'vishal@settlex.com', UNIX_TIMESTAMP() * 1000, UNIX_TIMESTAMP() * 1000),
('nanob-1', 'NanoB', 'nanob@settlex.com', UNIX_TIMESTAMP() * 1000, UNIX_TIMESTAMP() * 1000),
('suman-1', 'Suman', 'suman@settlex.com', UNIX_TIMESTAMP() * 1000, UNIX_TIMESTAMP() * 1000)
ON DUPLICATE KEY UPDATE id=id;

-- Seed groups
INSERT INTO `groups` (id, name, description, created_by, created_at, updated_at) VALUES
('9c216fb2-0dd2-4133-b2ec-f960aed465d1', 'Office Team', 'Work colleagues expense group', 'harshit-1', UNIX_TIMESTAMP() * 1000, UNIX_TIMESTAMP() * 1000),
('7f8e5d4c-3b2a-4e1f-9c8b-7a6d5e4f3c2b', 'Friends Circle', 'Weekend hangout group', 'rupansh-1', UNIX_TIMESTAMP() * 1000, UNIX_TIMESTAMP() * 1000),
('a1b2c3d4-e5f6-4a7b-8c9d-0e1f2a3b4c5d', 'Roommates', 'Apartment 5B roommates', 'prashant-1', UNIX_TIMESTAMP() * 1000, UNIX_TIMESTAMP() * 1000)
ON DUPLICATE KEY UPDATE id=id;

-- Seed group members
INSERT INTO group_members (id, group_id, user_id, role, created_at, updated_at) VALUES
('f1e2d3c4-b5a6-4978-8c9d-0e1f2a3b4c5d', '9c216fb2-0dd2-4133-b2ec-f960aed465d1', 'harshit-1', 'admin', UNIX_TIMESTAMP() * 1000, UNIX_TIMESTAMP() * 1000),
('a2b3c4d5-e6f7-4089-9a1b-2c3d4e5f6a7b', '9c216fb2-0dd2-4133-b2ec-f960aed465d1', 'rupansh-1', 'member', UNIX_TIMESTAMP() * 1000, UNIX_TIMESTAMP() * 1000),
('b3c4d5e6-f7a8-4190-ab2c-3d4e5f6a7b8c', '9c216fb2-0dd2-4133-b2ec-f960aed465d1', 'arundhati-1', 'member', UNIX_TIMESTAMP() * 1000, UNIX_TIMESTAMP() * 1000),
('c4d5e6f7-a8b9-42a1-bc3d-4e5f6a7b8c9d', '9c216fb2-0dd2-4133-b2ec-f960aed465d1', 'nanob-1', 'member', UNIX_TIMESTAMP() * 1000, UNIX_TIMESTAMP() * 1000),
('d5e6f7a8-b9c0-43b2-cd4e-5f6a7b8c9d0e', '7f8e5d4c-3b2a-4e1f-9c8b-7a6d5e4f3c2b', 'rupansh-1', 'admin', UNIX_TIMESTAMP() * 1000, UNIX_TIMESTAMP() * 1000),
('e6f7a8b9-c0d1-44c3-de5f-6a7b8c9d0e1f', '7f8e5d4c-3b2a-4e1f-9c8b-7a6d5e4f3c2b', 'prashant-1', 'member', UNIX_TIMESTAMP() * 1000, UNIX_TIMESTAMP() * 1000),
('f7a8b9c0-d1e2-45d4-ef6a-7b8c9d0e1f2a', '7f8e5d4c-3b2a-4e1f-9c8b-7a6d5e4f3c2b', 'vishal-1', 'member', UNIX_TIMESTAMP() * 1000, UNIX_TIMESTAMP() * 1000),
('a8b9c0d1-e2f3-46e5-fa7b-8c9d0e1f2a3b', '7f8e5d4c-3b2a-4e1f-9c8b-7a6d5e4f3c2b', 'nanob-1', 'member', UNIX_TIMESTAMP() * 1000, UNIX_TIMESTAMP() * 1000),
('b9c0d1e2-f3a4-47f6-ab8c-9d0e1f2a3b4c', 'a1b2c3d4-e5f6-4a7b-8c9d-0e1f2a3b4c5d', 'prashant-1', 'admin', UNIX_TIMESTAMP() * 1000, UNIX_TIMESTAMP() * 1000),
('c0d1e2f3-a4b5-48a7-bc9d-0e1f2a3b4c5d', 'a1b2c3d4-e5f6-4a7b-8c9d-0e1f2a3b4c5d', 'arundhati-1', 'member', UNIX_TIMESTAMP() * 1000, UNIX_TIMESTAMP() * 1000),
('d1e2f3a4-b5c6-49b8-cd0e-1f2a3b4c5d6e', 'a1b2c3d4-e5f6-4a7b-8c9d-0e1f2a3b4c5d', 'suman-1', 'member', UNIX_TIMESTAMP() * 1000, UNIX_TIMESTAMP() * 1000)
ON DUPLICATE KEY UPDATE id=id;

-- Seed expenses (using timestamps 5 days ago, 4 days ago, etc.)
SET @now = UNIX_TIMESTAMP() * 1000;
SET @5_days_ago = (@now - (5 * 24 * 60 * 60 * 1000));
SET @4_days_ago = (@now - (4 * 24 * 60 * 60 * 1000));
SET @3_days_ago = (@now - (3 * 24 * 60 * 60 * 1000));
SET @2_days_ago = (@now - (2 * 24 * 60 * 60 * 1000));
SET @1_day_ago = (@now - (1 * 24 * 60 * 60 * 1000));
SET @12_hours_ago = (@now - (12 * 60 * 60 * 1000));
SET @6_hours_ago = (@now - (6 * 60 * 60 * 1000));

-- Expense 1: Equal split - Dinner paid by Harshit (Office group, INR)
INSERT INTO expenses (id, group_id, amount, currency, split_type, description, created_at, updated_at) VALUES
('05c49379-4b01-4cdb-92b7-74ad38fea8c9', '9c216fb2-0dd2-4133-b2ec-f960aed465d1', 1200.00, 'INR', 'EQUAL', 'Team dinner at Italian restaurant', @5_days_ago, @5_days_ago)
ON DUPLICATE KEY UPDATE id=id;

INSERT INTO expense_payments (id, expense_id, user_id, amount, created_at, updated_at) VALUES
('2c5c14a8-f4f3-4a61-a739-a72d729d4244', '05c49379-4b01-4cdb-92b7-74ad38fea8c9', 'harshit-1', 1200.00, @5_days_ago, @5_days_ago)
ON DUPLICATE KEY UPDATE id=id;

INSERT INTO expense_splits (id, expense_id, user_id, amount, percentage, created_at, updated_at) VALUES
('e051e72a-1713-4868-a007-a28162fad24f', '05c49379-4b01-4cdb-92b7-74ad38fea8c9', 'harshit-1', 400.00, NULL, @5_days_ago, @5_days_ago),
('03bde628-689c-4485-9927-b3837ed6b6a8', '05c49379-4b01-4cdb-92b7-74ad38fea8c9', 'rupansh-1', 400.00, NULL, @5_days_ago, @5_days_ago),
('89133ceb-4563-4e82-862d-517b5f122110', '05c49379-4b01-4cdb-92b7-74ad38fea8c9', 'nanob-1', 400.00, NULL, @5_days_ago, @5_days_ago)
ON DUPLICATE KEY UPDATE id=id;

-- Expense 2: Percentage split - Movie tickets paid by Rupansh (Friends group, INR)
INSERT INTO expenses (id, group_id, amount, currency, split_type, description, created_at, updated_at) VALUES
('3e90dca3-52b4-404c-ad4d-3a5f2f66c677', '9c216fb2-0dd2-4133-b2ec-f960aed465d1', 800.00, 'INR', 'PERCENTAGE', 'Movie tickets for weekend', @4_days_ago, @4_days_ago)
ON DUPLICATE KEY UPDATE id=id;

INSERT INTO expense_payments (id, expense_id, user_id, amount, created_at, updated_at) VALUES
('ccdbda46-21cc-436b-a25d-819881257646', '3e90dca3-52b4-404c-ad4d-3a5f2f66c677', 'rupansh-1', 800.00, @4_days_ago, @4_days_ago)
ON DUPLICATE KEY UPDATE id=id;

INSERT INTO expense_splits (id, expense_id, user_id, amount, percentage, created_at, updated_at) VALUES
('a8a2f45b-e47a-433e-935c-1fcc5a9016dc', '3e90dca3-52b4-404c-ad4d-3a5f2f66c677', 'harshit-1', 400.00, 50.00, @4_days_ago, @4_days_ago),
('5024ba3f-3460-4983-9175-f70747c5f581', '3e90dca3-52b4-404c-ad4d-3a5f2f66c677', 'rupansh-1', 200.00, 25.00, @4_days_ago, @4_days_ago),
('3562bece-55bd-48ff-bfb4-68ca1b80e120', '3e90dca3-52b4-404c-ad4d-3a5f2f66c677', 'nanob-1', 200.00, 25.00, @4_days_ago, @4_days_ago)
ON DUPLICATE KEY UPDATE id=id;

-- Expense 3: Manual split - Groceries MULTI-PAYER (Office group, INR)
-- Harshit paid 1000, NanoB paid 500 for total 1500
INSERT INTO expenses (id, group_id, amount, currency, split_type, description, created_at, updated_at) VALUES
('0a3bd519-abc3-4aee-8434-e2520b000173', '9c216fb2-0dd2-4133-b2ec-f960aed465d1', 1500.00, 'INR', 'MANUAL', 'Monthly groceries - multi-payer', @3_days_ago, @3_days_ago)
ON DUPLICATE KEY UPDATE id=id;

INSERT INTO expense_payments (id, expense_id, user_id, amount, created_at, updated_at) VALUES
('6633d2e0-81cf-41da-8382-79350ea7600c', '0a3bd519-abc3-4aee-8434-e2520b000173', 'harshit-1', 1000.00, @3_days_ago, @3_days_ago),
('8803fc90-4750-4d46-8a83-b346e253ba5b', '0a3bd519-abc3-4aee-8434-e2520b000173', 'nanob-1', 500.00, @3_days_ago, @3_days_ago)
ON DUPLICATE KEY UPDATE id=id;

INSERT INTO expense_splits (id, expense_id, user_id, amount, percentage, created_at, updated_at) VALUES
('4ce8905a-bb06-4c38-8933-444d0a4fe77c', '0a3bd519-abc3-4aee-8434-e2520b000173', 'harshit-1', 600.00, NULL, @3_days_ago, @3_days_ago),
('4fb34037-5fba-42d0-9232-bd917f181dff', '0a3bd519-abc3-4aee-8434-e2520b000173', 'rupansh-1', 500.00, NULL, @3_days_ago, @3_days_ago),
('bb068b6f-b625-44cf-927a-ba7095574b39', '0a3bd519-abc3-4aee-8434-e2520b000173', 'nanob-1', 400.00, NULL, @3_days_ago, @3_days_ago)
ON DUPLICATE KEY UPDATE id=id;

-- Expense 4: Equal split - Dinner at Restaurant (No group, INR)
INSERT INTO expenses (id, group_id, amount, currency, split_type, description, created_at, updated_at) VALUES
('accbc09d-f9b2-4554-98cc-1fa2aa035a52', NULL, 1200.00, 'INR', 'EQUAL', 'Dinner at Restaurant', @2_days_ago, @2_days_ago)
ON DUPLICATE KEY UPDATE id=id;

INSERT INTO expense_payments (id, expense_id, user_id, amount, created_at, updated_at) VALUES
('b3999e84-64b8-4899-be0b-f8da9c326bd0', 'accbc09d-f9b2-4554-98cc-1fa2aa035a52', 'harshit-1', 1200.00, @2_days_ago, @2_days_ago)
ON DUPLICATE KEY UPDATE id=id;

INSERT INTO expense_splits (id, expense_id, user_id, amount, percentage, created_at, updated_at) VALUES
('675a2177-c219-4c97-a62d-8c9c3d665196', 'accbc09d-f9b2-4554-98cc-1fa2aa035a52', 'harshit-1', 300.00, NULL, @2_days_ago, @2_days_ago),
('dd51dae8-6990-47fe-b79e-18bf0f03f9bf', 'accbc09d-f9b2-4554-98cc-1fa2aa035a52', 'rupansh-1', 300.00, NULL, @2_days_ago, @2_days_ago),
('a533c845-de1b-460b-ba4a-80c4cbaf1d7d', 'accbc09d-f9b2-4554-98cc-1fa2aa035a52', 'nanob-1', 300.00, NULL, @2_days_ago, @2_days_ago),
('3f3dc453-7231-453e-8159-7c82394dbc76', 'accbc09d-f9b2-4554-98cc-1fa2aa035a52', 'arundhati-1', 300.00, NULL, @2_days_ago, @2_days_ago)
ON DUPLICATE KEY UPDATE id=id;

-- Expense 5: Percentage split - Office Supplies (No group, INR)
INSERT INTO expenses (id, group_id, amount, currency, split_type, description, created_at, updated_at) VALUES
('65943d79-85e7-4ceb-8a3d-c6f56a352c6d', NULL, 5000.00, 'INR', 'PERCENTAGE', 'Office Supplies - Team Contribution', @1_day_ago, @1_day_ago)
ON DUPLICATE KEY UPDATE id=id;

INSERT INTO expense_payments (id, expense_id, user_id, amount, created_at, updated_at) VALUES
('c366b3b4-6939-40cb-9be1-d52e129b5a35', '65943d79-85e7-4ceb-8a3d-c6f56a352c6d', 'rupansh-1', 5000.00, @1_day_ago, @1_day_ago)
ON DUPLICATE KEY UPDATE id=id;

INSERT INTO expense_splits (id, expense_id, user_id, amount, percentage, created_at, updated_at) VALUES
('2afe365e-c5d4-4477-b0fd-a43dbf2fb1d2', '65943d79-85e7-4ceb-8a3d-c6f56a352c6d', 'harshit-1', 2000.00, 40.00, @1_day_ago, @1_day_ago),
('1ce1eb2e-5aba-4214-a178-535c082caf6c', '65943d79-85e7-4ceb-8a3d-c6f56a352c6d', 'rupansh-1', 1500.00, 30.00, @1_day_ago, @1_day_ago),
('582fc9e1-613f-427c-ad3a-0735343a5127', '65943d79-85e7-4ceb-8a3d-c6f56a352c6d', 'arundhati-1', 1000.00, 20.00, @1_day_ago, @1_day_ago),
('888de2e0-059e-4aa6-ba20-f2a31dfd385c', '65943d79-85e7-4ceb-8a3d-c6f56a352c6d', 'nanob-1', 500.00, 10.00, @1_day_ago, @1_day_ago)
ON DUPLICATE KEY UPDATE id=id;

-- Expense 6: Manual split - Shopping MULTI-PAYER (No group, INR)
-- NanoB paid 1500, Arundhati paid 2000 for total 3500
INSERT INTO expenses (id, group_id, amount, currency, split_type, description, created_at, updated_at) VALUES
('5d2d813a-bbe8-4c2c-8330-0b032d5bc9f7', NULL, 3500.00, 'INR', 'MANUAL', 'Shopping - Custom Split', @12_hours_ago, @12_hours_ago)
ON DUPLICATE KEY UPDATE id=id;

INSERT INTO expense_payments (id, expense_id, user_id, amount, created_at, updated_at) VALUES
('4e526860-6e6c-4e06-a5b5-49345e4c63af', '5d2d813a-bbe8-4c2c-8330-0b032d5bc9f7', 'nanob-1', 1500.00, @12_hours_ago, @12_hours_ago),
('b85ad7c7-afb2-4e32-8981-dcb0f20179b6', '5d2d813a-bbe8-4c2c-8330-0b032d5bc9f7', 'arundhati-1', 2000.00, @12_hours_ago, @12_hours_ago)
ON DUPLICATE KEY UPDATE id=id;

INSERT INTO expense_splits (id, expense_id, user_id, amount, percentage, created_at, updated_at) VALUES
('aa1c9ae1-604e-41d3-a84d-7191078a3902', '5d2d813a-bbe8-4c2c-8330-0b032d5bc9f7', 'harshit-1', 1000.00, NULL, @12_hours_ago, @12_hours_ago),
('b8b467c8-ae21-44fc-8857-f25c3e0cfa95', '5d2d813a-bbe8-4c2c-8330-0b032d5bc9f7', 'rupansh-1', 800.00, NULL, @12_hours_ago, @12_hours_ago),
('c94ccd72-16d0-412a-a5ae-11cb4100a43b', '5d2d813a-bbe8-4c2c-8330-0b032d5bc9f7', 'arundhati-1', 1200.00, NULL, @12_hours_ago, @12_hours_ago),
('d0540e1b-cbc6-45b0-9d67-693ce9d02619', '5d2d813a-bbe8-4c2c-8330-0b032d5bc9f7', 'nanob-1', 500.00, NULL, @12_hours_ago, @12_hours_ago)
ON DUPLICATE KEY UPDATE id=id;

-- Expense 7: Equal split MULTI-PAYER - Utilities (Roommates group, EUR)
-- Suman paid 80, Prashant paid 40 for total 120
INSERT INTO expenses (id, group_id, amount, currency, split_type, description, created_at, updated_at) VALUES
('e2f3a4b5-c6d7-4a89-bc0d-1e2f3a4b5c6d', 'a1b2c3d4-e5f6-4a7b-8c9d-0e1f2a3b4c5d', 120.00, 'EUR', 'EQUAL', 'Monthly electricity and water bill - multi-payer', @6_hours_ago, @6_hours_ago)
ON DUPLICATE KEY UPDATE id=id;

INSERT INTO expense_payments (id, expense_id, user_id, amount, created_at, updated_at) VALUES
('f3a4b5c6-d7e8-4b90-cd1e-2f3a4b5c6d7e', 'e2f3a4b5-c6d7-4a89-bc0d-1e2f3a4b5c6d', 'suman-1', 80.00, @6_hours_ago, @6_hours_ago),
('a4b5c6d7-e8f9-4c01-de2f-3a4b5c6d7e8f', 'e2f3a4b5-c6d7-4a89-bc0d-1e2f3a4b5c6d', 'prashant-1', 40.00, @6_hours_ago, @6_hours_ago)
ON DUPLICATE KEY UPDATE id=id;

INSERT INTO expense_splits (id, expense_id, user_id, amount, percentage, created_at, updated_at) VALUES
('b5c6d7e8-f9a0-4d12-ef3a-4b5c6d7e8f9a', 'e2f3a4b5-c6d7-4a89-bc0d-1e2f3a4b5c6d', 'prashant-1', 40.00, NULL, @6_hours_ago, @6_hours_ago),
('c6d7e8f9-a0b1-4e23-fa4b-5c6d7e8f9a0b', 'e2f3a4b5-c6d7-4a89-bc0d-1e2f3a4b5c6d', 'arundhati-1', 40.00, NULL, @6_hours_ago, @6_hours_ago),
('d7e8f9a0-b1c2-4f34-ab5c-6d7e8f9a0b1c', 'e2f3a4b5-c6d7-4a89-bc0d-1e2f3a4b5c6d', 'suman-1', 40.00, NULL, @6_hours_ago, @6_hours_ago)
ON DUPLICATE KEY UPDATE id=id;
