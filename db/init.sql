CREATE TABLE IF NOT EXISTS positions (
    PositionID INT PRIMARY KEY,
    Position VARCHAR(50) NOT NULL
);

CREATE TABLE IF NOT EXISTS office (
    OfficeID INT PRIMARY KEY,
    Country VARCHAR(50) NOT NULL
);

CREATE TABLE IF NOT EXISTS employees (
    EmployeeID INT PRIMARY KEY,
    OfficeID INT REFERENCES Office(OfficeID),
    PositionID INT REFERENCES Positions(PositionID), 
    FirstName VARCHAR(50) NOT NULL,
    LastName VARCHAR(50) NOT NULL,
    HireDate DATE
);

CREATE TABLE IF NOT EXISTS salary (
    EmployeeID INT PRIMARY KEY REFERENCES employees(EmployeeID),
    Salary INT NOT NULL
);

INSERT INTO positions (PositionID, Position) VALUES 
    (1, 'Director'),
    (2, 'Worker');

INSERT INTO office (OfficeID, Country) VALUES 
    (1, 'Belgrade'),  
    (2, 'Moscow');

INSERT INTO employees (EmployeeID, OfficeID, PositionID, FirstName, LastName, HireDate) VALUES 
    (1, 1, 2, 'Rabotyaga', 'Rabotyaga', '2002-08-25'),
    (2, 2, 1, 'Nerabotyaga', 'Rabotyaga', '1998-08-25');

INSERT INTO salary (EmployeeID, Salary) VALUES 
    (1, 99999),
    (2, 9);

CREATE USER viewer WITH PASSWORD 'your_password';

GRANT CONNECT ON DATABASE docker TO viewer;
GRANT USAGE ON SCHEMA public TO viewer;
GRANT SELECT ON ALL TABLES IN SCHEMA public TO viewer;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT SELECT ON TABLES TO viewer;

