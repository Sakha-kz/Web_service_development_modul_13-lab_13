BEGIN;
CREATE TABLE employees (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    department VARCHAR(100) NOT NULL,
    position VARCHAR(100) NOT NULL,
    salary NUMERIC(12,2) NOT NULL CHECK (salary >= 0),
    is_active BOOLEAN NOT NULL DEFAULT TRUE
);
INSERT INTO employees(name,department,position,salary) VALUES
 ('Иван Петров','IT','Developer',450000),
 ('Анна Сидорова','HR','HR Manager',350000),
 ('Алексей Иванов','IT','Team Lead',650000),
 ('Мария Смирнова','Finance','Accountant',400000),
 ('Дмитрий Ким','IT','QA Engineer',380000);
COMMIT;
